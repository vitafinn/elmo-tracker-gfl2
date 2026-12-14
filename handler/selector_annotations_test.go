package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"path/filepath"
	"testing"
	"xorm.io/xorm"
	"xorm.io/xorm/names"
)

func TestSelectorAnnotationIsolationAndReset(t *testing.T) {
	previous := db.Location
	db.Location = db.DatabaseLocation{Path: filepath.Join(t.TempDir(), "annotations.db")}
	t.Cleanup(func() { db.Location = previous })
	engine, err := xorm.NewEngine("sqlite", db.Location.Path)
	if err != nil {
		t.Fatal(err)
	}
	engine.SetMaxOpenConns(1)
	engine.SetMapper(names.GonicMapper{})
	old := db.Engine
	db.Engine = engine
	t.Cleanup(func() { db.Engine = old; engine.Close() })
	if err := engine.Sync(new(model.Record), new(model.Setting)); err != nil {
		t.Fatal(err)
	}
	records := []model.Record{{Id: 10, UserId: 1, PoolType: 6, PoolId: 252001, ItemId: 1028}, {Id: 11, UserId: 1, PoolType: 3}}
	if _, err := engine.Insert(&records); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	for _, key := range []string{"selector.outcome/1/10", "bannerTarget:1:1001:1600000000", "historyCheck:1", "accountNickname:2", ""} {
		if app.SetSetting(key, "win") == nil {
			t.Fatalf("unexpected preference write for %q", key)
		}
		if _, err := app.GetSetting(key); err == nil {
			t.Fatalf("unexpected preference read for %q", key)
		}
	}
	for _, p := range [][2]string{{"lang", "kr"}, {"lang", "ja"}, {"lastUserId", "1"}} {
		if err := app.SetSetting(p[0], p[1]); err != nil {
			t.Fatal(err)
		}
		if got, err := app.GetSetting(p[0]); err != nil || got != p[1] {
			t.Fatalf("preference round trip failed for %s", p[0])
		}
	}
	release, err := db.LockHistory()
	if err != nil {
		t.Fatal(err)
	}
	busy := app.SetSelectorOutcome(1, "10", "loss")
	release()
	if busy != db.ErrHistoryBusy {
		t.Fatalf("competing annotation error = %v", busy)
	}
	if err := app.SetSelectorOutcome(1, "10", "loss"); err != nil {
		t.Fatal(err)
	}
	saved, err := app.selectorAnnotations(1)
	if err != nil || saved["10"] != "loss" {
		t.Fatalf("%v %v", saved, err)
	}
	if err := app.SetSelectorOutcome(2, "10", "win"); err == nil {
		t.Fatal("allowed another user")
	}
	if err := app.SetSelectorOutcome(1, "11", "win"); err == nil {
		t.Fatal("allowed non-selector")
	}
	if err := app.SetSelectorOutcome(1, "10", "invalid"); err == nil {
		t.Fatal("allowed invalid outcome")
	}
	if err := app.SetSelectorOutcome(1, "10", "auto"); err != nil {
		t.Fatal(err)
	}
	saved, err = app.selectorAnnotations(1)
	if err != nil || saved["10"] != "auto" {
		t.Fatalf("%v %v", saved, err)
	}
	var record model.Record
	if _, err := engine.Where("id = ?", 10).Get(&record); err != nil {
		t.Fatal(err)
	}
	if record.ItemId != 1028 || record.PoolId != 252001 {
		t.Fatal("annotation changed original history")
	}
}
