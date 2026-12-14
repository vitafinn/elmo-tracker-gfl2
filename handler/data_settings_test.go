package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"xorm.io/xorm"
	"xorm.io/xorm/names"
)

func dataSettingsFixture(t *testing.T) (*App, *xorm.Engine) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "history.db")
	engine, err := xorm.NewEngine("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	previousEngine, previousLocation := db.Engine, db.Location
	db.Engine, db.Location = engine, db.DatabaseLocation{Path: path}
	t.Cleanup(func() {
		db.Engine, db.Location = previousEngine, previousLocation
		engine.Close()
	})
	engine.SetMapper(names.GonicMapper{})
	if err := engine.Sync(new(model.User), new(model.Record), new(model.Setting)); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Insert(&model.User{Id: 2, Uid: 456, GameServer: "jp"}, &model.User{
		Id: 1, Uid: 123, GameServer: "us", GameDataDir: "fixture-local-path", LastBBSToken: "fixture-token",
	}); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	app.Startup(t.Context())
	return app, engine
}

func TestDataSettingsAccountListFields(t *testing.T) {
	app, engine := dataSettingsFixture(t)
	if _, err := engine.Insert(&model.User{Id: 3, Uid: 9007199254740993, GameServer: "kr"}); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Insert(&model.Record{Id: 42, UserId: 1, PoolType: 6},
		&model.Record{Id: 42, UserId: 1, PoolType: 6, Timestamp: 1700000020},
		&model.Record{Id: 43, UserId: 1, PoolType: 7, Timestamp: 1700000010},
		&model.Record{Id: 42, UserId: 2, PoolType: 7}); err != nil {
		t.Fatal(err)
	}
	if err := app.RenameHistoryAccount(1, "  Sample  "); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Insert(&model.Setting{Key: "historyCheck:1", Value: `{"checkedAt":1700000050,"addedCount":2}`}); err != nil {
		t.Fatal(err)
	}
	settings, err := app.GetDataSettings()
	if err != nil || settings.Location != db.Location {
		t.Fatalf("data settings location = %+v, %v", settings.Location, err)
	}
	// Check the wire fields as well as the date range when unknown dates exist.
	encoded, err := json.Marshal(settings.Accounts)
	if err != nil {
		t.Fatal(err)
	}
	var accounts []map[string]any
	if err := json.Unmarshal(encoded, &accounts); err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{"localId": float64(1), "uid": "123", "server": "us", "nickname": "Sample", "checkedAt": float64(1700000050), "addedCount": float64(2), "pullCount": float64(3), "firstPull": float64(1700000010), "lastPull": float64(1700000020)},
		{"localId": float64(2), "uid": "456", "server": "jp", "nickname": "", "checkedAt": float64(0), "addedCount": float64(0), "pullCount": float64(1), "firstPull": float64(0), "lastPull": float64(0)},
		{"localId": float64(3), "uid": "9007199254740993", "server": "kr", "nickname": "", "checkedAt": float64(0), "addedCount": float64(0), "pullCount": float64(0), "firstPull": float64(0), "lastPull": float64(0)},
	}
	if !reflect.DeepEqual(accounts, want) {
		t.Fatalf("account list = %s", encoded)
	}
	users, err := app.GetUserList()
	if err != nil {
		t.Fatal(err)
	}
	encoded, err = json.Marshal(users)
	if err != nil {
		t.Fatal(err)
	}
	const wantUsers = `[{"id":1,"uid":"123","server":"us","nickname":"Sample"},{"id":2,"uid":"456","server":"jp","nickname":""},{"id":3,"uid":"9007199254740993","server":"kr","nickname":""}]`
	if string(encoded) != wantUsers {
		t.Fatalf("selector account list = %s", encoded)
	}

	// Refreshing the selector after a rename must read settings without querying pulls.
	if _, err := engine.Exec(`DROP TABLE record`); err != nil {
		t.Fatal(err)
	}
	if err := app.RenameHistoryAccount(1, ""); err != nil {
		t.Fatal(err)
	}
	users, err = app.GetUserList()
	if err != nil || len(users) != 3 || users[0].Nickname != "" || users[2].UID != "9007199254740993" {
		t.Fatalf("selector account list after clearing nickname = %+v, %v", users, err)
	}
}

func TestHistoryReviewRejectsStaleTickets(t *testing.T) {
	app, engine := dataSettingsFixture(t)
	prepare := func() string {
		t.Helper()
		review, err := app.PrepareHistoryAccountRemoval(1)
		if err != nil || review.Ticket == "" || review.CurrentAccounts != 2 || review.Accounts != 1 {
			t.Fatalf("removal review = %+v, %v", review, err)
		}
		return review.Ticket
	}
	reject := func(ticket string) {
		t.Helper()
		if err := app.ConfirmHistoryReview(ticket); !errors.Is(err, errDataReview) {
			t.Fatalf("stale review = %v, want %v", err, errDataReview)
		}
	}

	old := prepare()
	ticket := prepare()
	reject(old)
	app.DiscardHistoryReview(old)
	app.importMu.Lock()
	if app.pendingHistory == nil || app.pendingHistory.ticket != ticket {
		app.importMu.Unlock()
		t.Fatal("stale ticket cleared the current review")
	}
	app.pendingHistory.expires = time.Now().Add(-time.Second)
	app.importMu.Unlock()
	reject(ticket)

	ticket = prepare()
	if _, err := engine.Insert(&model.Record{Id: 1, UserId: 1, PoolType: 6}); err != nil {
		t.Fatal(err)
	}
	reject(ticket)
	reject(ticket)
	if _, err := os.Stat(filepath.Join(filepath.Dir(db.Location.Path), "elmo-history-safety")); !os.IsNotExist(err) {
		t.Fatalf("stale confirmation created a safety backup: %v", err)
	}
	users, err := app.GetUserList()
	if err != nil || len(users) != 2 {
		t.Fatalf("stale confirmation changed accounts: %v, %v", users, err)
	}
	review, err := app.PrepareHistoryAccountRemoval(1)
	if err != nil || review.Pulls != 1 || review.CurrentPulls != 1 {
		t.Fatalf("refreshed review = %+v, %v", review, err)
	}
	if err := app.ConfirmHistoryReview(review.Ticket); err != nil {
		t.Fatal(err)
	}
	reject(review.Ticket)
	users, err = app.GetUserList()
	if err != nil || len(users) != 1 || users[0].ID != 2 {
		t.Fatalf("confirmed removal left accounts %v, %v", users, err)
	}
}
