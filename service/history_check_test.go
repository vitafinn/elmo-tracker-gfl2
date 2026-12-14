package service

import (
	"ElmoBeacon/model"
	"ElmoBeacon/request"
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"xorm.io/xorm"
	"xorm.io/xorm/names"
)

func TestSuccessfulHistoryCheckSurvivesLegacyDatabaseReopen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	open := func() *xorm.Engine {
		t.Helper()
		engine, err := xorm.NewEngine("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		engine.SetMapper(names.GonicMapper{})
		t.Cleanup(func() { engine.Close() })
		return engine
	}
	engine := open()
	if err := engine.Sync(new(model.User), new(model.Record), new(model.Setting)); err != nil {
		t.Fatal(err)
	}
	first := model.User{Uid: 123, GameServer: "us"}
	second := model.User{Uid: 123, GameServer: "jp"}
	if _, err := engine.Insert(&first, &second, &model.Setting{Key: "lastUserId", Value: "1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Insert(&model.Record{Id: 100000, UserId: first.Id, PoolType: 3, PoolId: 5, ItemId: 11, Timestamp: 100}); err != nil {
		t.Fatal(err)
	}
	reopen := func() {
		t.Helper()
		if err := engine.Close(); err != nil {
			t.Fatal(err)
		}
		engine = open()
	}
	read := func(account model.User) *HistoryCheck {
		t.Helper()
		check, err := GetHistoryCheck(engine, account.Id)
		if err != nil {
			t.Fatal(err)
		}
		return check
	}
	reopen()
	if read(first) != nil || read(second) != nil {
		t.Fatal("legacy pulls or settings yielded a successful check without an import")
	}

	page := request.GachaRecordListData{RecordList: []request.GachaRecord{
		{GachaTimestamp: 101, PoolId: 5, ItemId: 12},
		{GachaTimestamp: 100, PoolId: 5, ItemId: 11},
	}}
	fetch := func(context.Context, string, int64) (request.GachaRecordListData, error) { return page, nil }
	run := func(account model.User, want int) HistoryCheck {
		t.Helper()
		before := time.Now().Unix()
		result, err := syncAccountHistory(t.Context(), engine, account, &account.Id, []int64{3}, nil, fetch)
		if err != nil {
			t.Fatal(err)
		}
		added := 0
		for _, diff := range result.DiffList {
			added += diff.Count
		}
		var newPulls int
		for _, pool := range result.CommittedPulls() {
			for _, pull := range pool {
				if pull.UserId != account.Id || (want == 1 && pull.ItemId != 12) {
					t.Fatalf("result included a pre-existing pull or another account's pull: %+v", pull)
				}
				newPulls++
			}
		}
		if newPulls != want {
			t.Fatalf("result has %d committed pulls, want %d", newPulls, want)
		}
		check := read(account)
		if added != want || check == nil || check.AddedCount != want || check.CheckedAt < before || check.CheckedAt > time.Now().Unix() {
			t.Fatalf("account %d: result added %d, saved check = %+v, want %d with a current timestamp", account.Id, added, check, want)
		}
		return *check
	}
	firstCheck := run(first, 1)
	if read(second) != nil {
		t.Fatal("first account populated the second account's check")
	}
	secondCheck := run(second, 2)
	if got := read(first); got == nil || *got != firstCheck {
		t.Fatalf("second account changed the first account's check: %+v", got)
	}
	// Age the first check explicitly so the zero-change timestamp assertion never depends on sleeping.
	if _, err := engine.Exec("UPDATE setting SET value = ? WHERE key = ?", `{"checkedAt":1000,"addedCount":1}`, historyCheckKey(first.Id)); err != nil {
		t.Fatal(err)
	}
	firstCheck = run(first, 0)
	reopen()
	for account, want := range map[model.User]HistoryCheck{first: firstCheck, second: secondCheck} {
		if got := read(account); got == nil || *got != want {
			t.Fatalf("account %d after reopen: got %+v, want %+v", account.Id, got, want)
		}
	}
}

func TestUnsuccessfulHistoryCheckPreservesPreviousCheck(t *testing.T) {
	for _, scenario := range []string{"fetch failed", "timestamp update failed", "canceled before commit"} {
		t.Run(scenario, func(t *testing.T) {
			engine := importTestDB(t)
			account := model.User{Uid: 123, GameServer: "us"}
			if _, err := engine.Insert(&account, &model.Setting{Key: "unrelated", Value: "setting"}); err != nil {
				t.Fatal(err)
			}
			if _, err := engine.Insert(&model.Setting{Key: historyCheckKey(account.Id), Value: `{"checkedAt":1000,"addedCount":4}`}); err != nil {
				t.Fatal(err)
			}
			if scenario == "timestamp update failed" {
				if _, err := engine.Exec(`CREATE TRIGGER reject_check BEFORE UPDATE ON setting BEGIN SELECT RAISE(ABORT, 'test write failure'); END`); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			fetchErr := errors.New("synthetic fetch failure")
			fetch := func(context.Context, string, int64) (request.GachaRecordListData, error) {
				if scenario == "fetch failed" {
					return request.GachaRecordListData{}, fetchErr
				}
				return request.GachaRecordListData{RecordList: []request.GachaRecord{{GachaTimestamp: 101, PoolId: 5, ItemId: 12}}}, nil
			}
			result, err := syncAccountHistory(ctx, engine, account, &account.Id, []int64{3}, nil, fetch, func(progress ImportProgress) {
				if scenario == "canceled before commit" && progress.Stage == "pageFetched" {
					cancel()
				}
				if progress.Stage == "syncDone" {
					t.Error("unsuccessful check emitted completion")
				}
			})
			if result != nil || err == nil || scenario == "fetch failed" && !errors.Is(err, fetchErr) || scenario == "canceled before commit" && !errors.Is(err, context.Canceled) {
				t.Fatalf("unsuccessful import returned %+v, %v", result, err)
			}
			want := HistoryCheck{CheckedAt: 1000, AddedCount: 4}
			if got, err := GetHistoryCheck(engine, account.Id); err != nil || got == nil || *got != want {
				t.Fatalf("previous check = %+v, %v, want %+v", got, err, want)
			}
			if count, err := engine.Count(&model.Record{}); err != nil || count != 0 {
				t.Fatalf("unsuccessful check persisted %d records: %v", count, err)
			}
		})
	}
}
