package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/service"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"xorm.io/xorm"
	"xorm.io/xorm/names"
)

func testImportAccounts(t *testing.T) *xorm.Engine {
	t.Helper()
	engine, err := xorm.NewEngine("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	engine.SetMaxOpenConns(1)
	engine.SetMapper(names.GonicMapper{})
	previous := db.Engine
	db.Engine = engine
	t.Cleanup(func() { db.Engine = previous; engine.Close() })
	if err := engine.Sync(new(model.User)); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Insert(&model.User{Id: 1, Uid: 123, GameServer: "us"}, &model.User{Id: 2, Uid: 456, GameServer: "us"}); err != nil {
		t.Fatal(err)
	}
	return engine
}

func pendingFixture(t *testing.T) (*App, ImportPreview) {
	t.Helper()
	app := NewApp()
	info := service.GameUserInfo{Uid: 123, GameServer: service.GameServerUS, GameAccessToken: "private-test-value", GachaRecordUrl: "private-test-url", IdentitySource: "webshop"}
	preview, err := app.reviewImportAccount(&info, 1, false)
	if err != nil || preview.Status != "update" || preview.Ticket == "" {
		t.Fatalf("matching review failed: %v", err)
	}
	return app, preview
}

func TestImportConfirmation(t *testing.T) {
	testImportAccounts(t)
	app, preview := pendingFixture(t)
	if _, err := app.takePreparedImport("wrong", "123"); !errors.Is(err, errImportReviewChanged) {
		t.Fatal("accepted different ticket")
	}
	if _, err := app.takePreparedImport(preview.Ticket, "456"); !errors.Is(err, errImportReviewChanged) {
		t.Fatal("accepted different UID")
	}
	review, err := app.takePreparedImport(preview.Ticket, "123")
	if err != nil || review.info.Uid != 123 || review.info.GameAccessToken != "private-test-value" {
		t.Fatal("lost confirmed snapshot")
	}
	if _, err = app.takePreparedImport(preview.Ticket, "123"); !errors.Is(err, errImportReviewChanged) {
		t.Fatal("accepted replay")
	}
	app, preview = pendingFixture(t)
	app.pendingImport.expires = time.Now().Add(-time.Second)
	if _, err = app.takePreparedImport(preview.Ticket, "123"); !errors.Is(err, errImportReviewChanged) {
		t.Fatal("accepted expired confirmation")
	}
	app, preview = pendingFixture(t)
	app.importBusy = true
	if _, err = app.takePreparedImport(preview.Ticket, "123"); !errors.Is(err, errImportReviewChanged) {
		t.Fatal("accepted concurrent import")
	}
}

func TestImportReviewChecksLocalAccountAndRegion(t *testing.T) {
	testImportAccounts(t)
	tests := []struct {
		name     string
		uid      uint64
		region   string
		selected int64
		add      bool
		want     string
	}{
		{"mismatched saved account", 456, "us", 1, false, "mismatch"},
		{"same UID in another region", 123, "jp", 1, false, "mismatch"},
		{"unselected account", 456, "us", 0, false, "selectionRequired"},
		{"already saved as a new account", 456, "us", 1, true, "alreadyExists"},
		{"intentional new account", 789, "us", 1, true, "newAccount"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := NewApp()
			info := service.GameUserInfo{Uid: tt.uid}
			if tt.region == "jp" {
				info.GameServer = service.GameServerJP
			} else {
				info.GameServer = service.GameServerUS
			}
			preview, err := app.reviewImportAccount(&info, tt.selected, tt.add)
			if err != nil || preview.Status != tt.want {
				t.Fatalf("review = %s, %v", preview.Status, err)
			}
			if tt.want == "newAccount" {
				if preview.Connected.LocalID != "" || preview.Ticket == "" {
					t.Fatal("new account has no usable separate review")
				}
				return
			}
			if preview.Ticket != "" || app.pendingImport != nil {
				t.Fatal("blocked account received a confirmation")
			}
			if _, err := app.ConfirmImport(preview.Ticket, preview.Connected.UID); !errors.Is(err, errImportReviewChanged) {
				t.Fatal("blocked account reached import")
			}
		})
	}
}

func TestImportReviewCannotReuseChangedAccount(t *testing.T) {
	engine := testImportAccounts(t)
	app, preview := pendingFixture(t)
	if _, err := engine.ID(1).Cols("uid").Update(&model.User{Uid: 789}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.ConfirmImport(preview.Ticket, "123"); !errors.Is(err, errImportReviewChanged) {
		t.Fatalf("changed account import: %v", err)
	}
}

func TestConfirmImportPropagatesStartupCancellation(t *testing.T) {
	testImportAccounts(t)
	app, preview := pendingFixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	app.Startup(ctx)
	cancel()
	if result, err := app.ConfirmImport(preview.Ticket, "123"); result != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled import: %v", err)
	}
	if app.importBusy || app.pendingImport != nil {
		t.Fatal("canceled import left the confirmation busy or reusable")
	}
}

func TestConfirmImportHistoryBusyConsumesReviewAndCleansUp(t *testing.T) {
	testImportAccounts(t)
	path := filepath.Join(t.TempDir(), "history.sqlite")
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	previous := db.Location
	db.Location = db.DatabaseLocation{Path: path}
	t.Cleanup(func() { db.Location = previous })

	release, err := db.LockHistory()
	if err != nil {
		t.Fatal(err)
	}
	defer release()

	app, preview := pendingFixture(t)
	if result, err := app.ConfirmImport(preview.Ticket, "123"); result != nil || !errors.Is(err, errImportHistoryBusy) {
		t.Fatalf("busy history import = %v, %v", result, err)
	}
	if app.importBusy || app.importCancel != nil || app.pendingImport != nil {
		t.Fatal("busy history left an active import or review")
	}
	if _, err := app.ConfirmImport(preview.Ticket, "123"); !errors.Is(err, errImportReviewChanged) {
		t.Fatalf("busy review was reusable: %v", err)
	}
}

func TestImportPreviewContainsNoCredentials(t *testing.T) {
	testImportAccounts(t)
	_, preview := pendingFixture(t)
	bytes, err := json.Marshal(preview)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(bytes), "private-test-") {
		t.Fatal("preview exposed credentials")
	}
}

func TestChinaImportIsNotOffered(t *testing.T) {
	testImportAccounts(t)
	app, _ := pendingFixture(t)
	if _, err := app.PrepareImport("cn", 1); err == nil {
		t.Fatal("China imports must be rejected before reading client data")
	}
	if app.pendingImport != nil {
		t.Fatal("old confirmation remained active")
	}
}

func TestSeparateAccountReviewRequiresFreshCapture(t *testing.T) {
	if _, err := NewApp().PrepareNewAccountImport(1); !errors.Is(err, errImportConnectionUnavailable) {
		t.Fatalf("separate account review without a capture = %v", err)
	}
}
