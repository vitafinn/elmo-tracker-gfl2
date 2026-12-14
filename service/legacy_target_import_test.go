package service

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/request"
	"context"
	"fmt"
	"maps"
	"strings"
	"testing"
)

func TestImportArchivesOnlyPreexistingLegacyTargetRecords(t *testing.T) {
	engine := importTestDB(t)
	account := model.User{Uid: 123, GameServer: "us"}
	other := model.User{Uid: 123, GameServer: "jp"}
	if _, err := engine.Insert(&account, &other); err != nil {
		t.Fatal(err)
	}
	const second = db.StandardSelectorUSStart + 100
	const oldID = second * pullIDsPerSecond
	rows := []model.Record{
		{Id: oldID, UserId: account.Id, PoolType: 1, PoolId: 1001, ItemId: 1015, Timestamp: second},
		{Id: 0, UserId: account.Id, PoolType: 6, PoolId: 3001, ItemId: 1015, Timestamp: second},
		{Id: 0, UserId: account.Id, PoolType: 6, PoolId: 3001, ItemId: 1015, Timestamp: second},
		{Id: 20, UserId: account.Id, PoolType: 3, PoolId: 301, ItemId: 1015, Timestamp: second},
		{Id: 21, UserId: other.Id, PoolType: 1, PoolId: 1001, ItemId: 1015, Timestamp: second},
	}
	setting := model.Setting{Key: fmt.Sprintf("bannerTarget:%d:1001:%d", account.Id, second-60), Value: "1015"}
	if _, err := engine.Insert(&rows, &setting); err != nil {
		t.Fatal(err)
	}
	readArchive := func(userID int64) map[uint64]bool {
		t.Helper()
		tx := engine.NewSession()
		defer tx.Close()
		ids, err := db.ReadLegacyBannerTargetRecords(tx, userID)
		if err != nil {
			t.Fatal(err)
		}
		return ids
	}
	standard := request.GachaRecord{PoolId: 1001, ItemId: 1015, GachaTimestamp: second}
	fetch := func(_ context.Context, _ string, poolType int64) (request.GachaRecordListData, error) {
		if poolType == 1 {
			return request.GachaRecordListData{RecordList: []request.GachaRecord{standard}}, nil
		}
		return request.GachaRecordListData{}, nil
	}
	if _, err := syncHistory(t.Context(), engine, account, []int64{1}, nil, fetch); err != nil {
		t.Fatal(err)
	}
	if got := readArchive(account.Id); got != nil {
		t.Fatalf("duplicate-only import wrote an archive: %v", got)
	}
	if _, err := engine.Exec(`CREATE TRIGGER fail_backfill BEFORE INSERT ON record WHEN new.pool_type = 7 BEGIN SELECT RAISE(ABORT, 'synthetic backfill failure'); END`); err != nil {
		t.Fatal(err)
	}
	late := standard
	late.GachaTimestamp++
	backfill := request.GachaRecord{PoolId: 3002, ItemId: 11016, GachaTimestamp: second - 30}
	fetch = func(_ context.Context, _ string, poolType int64) (request.GachaRecordListData, error) {
		if poolType == 1 {
			return request.GachaRecordListData{RecordList: []request.GachaRecord{late, standard, standard}}, nil
		}
		return request.GachaRecordListData{RecordList: []request.GachaRecord{backfill}}, nil
	}
	if _, err := syncHistory(t.Context(), engine, account, []int64{1, 7}, nil, fetch); err == nil || !strings.Contains(err.Error(), "synthetic backfill failure") {
		t.Fatalf("expected failure after Standard insert: %v", err)
	}
	if got := readArchive(account.Id); got != nil {
		t.Fatalf("archive survived rollback: %v", got)
	}
	if count, err := engine.Count(new(model.Record)); err != nil || count != int64(len(rows)) {
		t.Fatalf("pulls after rollback = %d, %v", count, err)
	}
	if _, err := engine.Exec(`DROP TRIGGER fail_backfill`); err != nil {
		t.Fatal(err)
	}
	result, err := syncAccountHistory(t.Context(), engine, account, &account.Id, []int64{1, 7}, nil, fetch)
	if err != nil || len(result.CommittedPulls()[0]) != 2 || len(result.CommittedPulls()[1]) != 1 {
		t.Fatalf("retry did not commit same-second, late and backfilled pulls: %+v, %v", result, err)
	}
	want := map[uint64]bool{0: true, oldID: true}
	if got := readArchive(account.Id); !maps.Equal(got, want) {
		t.Fatalf("archive = %v, want %v", got, want)
	}
	for _, pool := range result.CommittedPulls() {
		for _, pull := range pool {
			if want[pull.Id] {
				t.Fatalf("import reused archived ID: %+v", pull)
			}
		}
	}
	late.GachaTimestamp++
	if _, err := syncHistory(t.Context(), engine, account, []int64{1}, nil, fetch); err != nil {
		t.Fatal(err)
	}
	if got := readArchive(account.Id); !maps.Equal(got, want) {
		t.Fatalf("later import expanded archive: %v", got)
	}
	if _, err := syncHistory(t.Context(), engine, other, []int64{1}, nil, fetch); err != nil {
		t.Fatal(err)
	}
	if got := readArchive(other.Id); got != nil {
		t.Fatalf("account without legacy dates got an archive: %v", got)
	}
}
