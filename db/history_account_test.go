package db

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestHistoryAccountExportAndRestore(t *testing.T) {
	source := newBackupTestStore(t)
	backupTestExec(t, source, `INSERT INTO user (id, uid, game_server, game_data_dir, last_bbs_token) VALUES
		(1, 123, 'us', 'source-game-path', 'source-token'), (2, 123, 'jp', '', ''), (3, 456, 'us', '', '')`)
	backupTestExec(t, source, `INSERT INTO record VALUES (10, 1, 6, 201, 301, 100), (10, 2, 6, 201, 302, 200), (10, 3, 6, 201, 303, 300)`)
	for key, value := range map[string]string{
		"accountNickname:1": "Source account", "accountNickname:2": "Other server", "accountNickname:3": "Other UID",
		"historyCheck:1":        `{"checkedAt":123,"addedCount":1,"extra":"source-receipt-secret"}`,
		"historyCheck:2":        `{"checkedAt":456,"addedCount":2}`,
		"selector.outcome/1/10": "win", "selector.outcome/2/10": "loss", "selector.outcome/3/10": "unknown",
		"bannerTarget:1:201:100": "301", "bannerTarget:2:201:100": "302", "bannerTarget:3:201:100": "303",
		"pullTarget:1:10": "305", "pullTarget:2:10": "0", "pullTarget:3:10": "-1", "pullTarget:1:99": "306",
		"bannerTargetRecords:1": `["10"]`, "bannerTargetRecords:2": `[]`,
		"lastUserId": "2", "privateSetting": "source-private-value",
	} {
		backupTestSetting(t, source, key, value)
	}

	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "account.json")
	if err := source.ExportAccount(ctx, path, 1); err != nil {
		t.Fatal(err)
	}
	assertHistoryBackupExcludes(t, path, "source-game-path", "source-token", "source-receipt-secret", "source-private-value", "lastUserId")
	backup := backupTestRead(t, path)
	want := &HistoryBackup{
		Format: historyFormat, Version: historyVersion, Scope: "account",
		Accounts:            []HistoryAccount{{ID: 1, UID: 123, Server: "us", Nickname: "Source account", Receipt: &HistoryReceipt{123, 1}}},
		Pulls:               []HistoryPull{{ID: 10, UserID: 1, PoolType: 6, PoolID: 201, ItemID: 301, Timestamp: 100}},
		Outcomes:            []HistoryOutcome{{UserID: 1, RecordID: 10, Outcome: "win"}},
		Targets:             []HistoryTarget{{UserID: 1, BannerID: 201, Effective: 100, ItemID: 301}},
		PullTargets:         []HistoryPullTarget{{UserID: 1, RecordID: 10, ItemID: 305}},
		LegacyTargetRecords: []HistoryLegacyTargetRecords{{UserID: 1, RecordIDs: []string{"10"}}},
	}
	if !backup.IsAccountBackup() || !reflect.DeepEqual(backup, want) {
		t.Fatalf("account export = %+v, want %+v", backup, want)
	}

	for _, tc := range []struct {
		name     string
		matching bool
		localID  int64
	}{{"existing identity", true, 12}, {"new identity skips orphaned account ID", false, 4}} {
		t.Run(tc.name, func(t *testing.T) {
			target := newBackupTestStore(t)
			backupTestExec(t, target, `INSERT INTO user (id, uid, game_server, game_data_dir, last_bbs_token) VALUES
				(1, 123, 'jp', 'other-game-path', 'other-token'), (2, 456, 'us', '', '')`)
			backupTestExec(t, target, `INSERT INTO record VALUES (10, 1, 6, 201, 501, 100), (10, 2, 6, 201, 502, 100)`)
			for key, value := range map[string]string{
				"accountNickname:1": "Local JP", "accountNickname:2": "Local US",
				"selector.outcome/1/10": "loss", "selector.outcome/2/10": "unknown",
				"bannerTarget:1:201:100": "501", "bannerTarget:2:201:100": "502",
				"pullTarget:1:10": "0", "pullTarget:2:10": "-1",
				"bannerTargetRecords:2": `[]`, "bannerTargetRecords:3": `[]`,
				"lastUserId": "1", "privateSetting": "local-private-value",
			} {
				backupTestSetting(t, target, key, value)
			}
			if tc.matching {
				backupTestExec(t, target, `INSERT INTO user (id, uid, game_server, game_data_dir, last_bbs_token)
					VALUES (12, 123, 'us', 'local-game-path', 'local-token')`)
				backupTestExec(t, target, `INSERT INTO record VALUES (9, 12, 6, 201, 512, 90)`)
				backupTestSetting(t, target, "accountNickname:12", "Old name")
				backupTestSetting(t, target, "historyCheck:12", `{"checkedAt":90,"addedCount":2}`)
				backupTestSetting(t, target, "selector.outcome/12/9", "loss")
				backupTestSetting(t, target, "bannerTarget:12:201:90", "512")
				backupTestSetting(t, target, "pullTarget:12:9", "512")
				backupTestSetting(t, target, "bannerTargetRecords:12", `["9"]`)
			}
			before, reviewed := backupTestSnapshot(t, target)
			safety, err := target.Restore(t.Context(), reviewed, backup)
			if err != nil {
				t.Fatal(err)
			}
			if got := backupTestRead(t, safety); !reflect.DeepEqual(got, before) {
				t.Fatalf("safety backup = %+v, want full pre-restore history %+v", got, before)
			}
			assertHistoryBackupExcludes(t, safety, "other-game-path", "other-token", "local-game-path", "local-token", "local-private-value", "lastUserId")

			account, pull, outcome, label := want.Accounts[0], want.Pulls[0], want.Outcomes[0], want.Targets[0]
			review := want.PullTargets[0]
			archive := want.LegacyTargetRecords[0]
			archive.UserID = tc.localID
			account.ID, pull.UserID, outcome.UserID, label.UserID, review.UserID = tc.localID, tc.localID, tc.localID, tc.localID, tc.localID
			// The first two entries belong to the two unrelated accounts in both cases.
			wantRestored := &HistoryBackup{
				Format: historyFormat, Version: historyVersion,
				Accounts:            append(before.Accounts[:2:2], account),
				Pulls:               append(before.Pulls[:2:2], pull),
				Outcomes:            append(before.Outcomes[:2:2], outcome),
				Targets:             append(before.Targets[:2:2], label),
				PullTargets:         append(before.PullTargets[:2:2], review),
				LegacyTargetRecords: append(before.LegacyTargetRecords[:1:1], archive),
			}
			after, restoredDigest := backupTestSnapshot(t, target)
			if !reflect.DeepEqual(after, wantRestored) {
				t.Fatalf("restored history = %+v, want %+v", after, wantRestored)
			}
			var reviewSettings int
			if err := target.Engine.DB().DB.QueryRow(`SELECT count(*) FROM setting WHERE key GLOB ?`, PullTargetSettingsPrefix(tc.localID)+"*").Scan(&reviewSettings); err != nil || reviewSettings != 1 {
				t.Fatalf("restored account review settings = %d, %v", reviewSettings, err)
			}
			for _, connection := range []struct {
				id         int64
				dir, token string
			}{{1, "other-game-path", "other-token"}, {2, "", ""}, {tc.localID, "", ""}} {
				if tc.matching && connection.id == tc.localID {
					connection.dir, connection.token = "local-game-path", "local-token"
				}
				var dir, token string
				err := target.Engine.DB().DB.QueryRow(`SELECT game_data_dir, last_bbs_token FROM user WHERE id = ?`, connection.id).Scan(&dir, &token)
				if err != nil || dir != connection.dir || token != connection.token {
					t.Fatalf("unexpected saved connection for account %d: %v", connection.id, err)
				}
			}
			for key, want := range map[string]string{"lastUserId": "1", "privateSetting": "local-private-value"} {
				var got string
				err := target.Engine.DB().DB.QueryRow(`SELECT value FROM setting WHERE key = ?`, key).Scan(&got)
				if err != nil || got != want {
					t.Fatalf("%s = %q, %v, want %q", key, got, err, want)
				}
			}

			// Deleting history must clear orphaned settings as well as backed-up reviews.
			backupTestSetting(t, target, PullTargetSettingsPrefix(tc.localID)+"99", "306")
			deletionBackup, err := target.Remove(t.Context(), restoredDigest, tc.localID)
			if err != nil {
				t.Fatal(err)
			}
			if got := backupTestRead(t, deletionBackup); !reflect.DeepEqual(got, after) {
				t.Fatalf("deletion safety backup = %+v, want %+v", got, after)
			}
			if err := target.Engine.DB().DB.QueryRow(`SELECT count(*) FROM setting WHERE key GLOB ?`, PullTargetSettingsPrefix(tc.localID)+"*").Scan(&reviewSettings); err != nil || reviewSettings != 0 {
				t.Fatalf("deleted account review settings = %d, %v", reviewSettings, err)
			}
			// Reuse the deleted local account ID and pull IDs with different data.
			backupTestExec(t, target, `INSERT INTO user (id, uid, game_server) VALUES (?, 789, 'us')`, tc.localID)
			backupTestExec(t, target, `INSERT INTO record VALUES (10, ?, 6, 201, 601, 100), (99, ?, 6, 201, 602, 100)`, tc.localID, tc.localID)
			reimported, _ := backupTestSnapshot(t, target)
			if !reflect.DeepEqual(reimported.PullTargets, []HistoryPullTarget{{1, 10, 0}, {2, 10, -1}}) ||
				!reflect.DeepEqual(reimported.LegacyTargetRecords, before.LegacyTargetRecords[:1]) {
				t.Fatalf("reviews or archives after deletion and reimport = %+v", reimported)
			}
		})
	}
}

func TestHistoryAccountExportIgnoresUnreadableUnrelatedRows(t *testing.T) {
	store := newBackupTestStore(t)
	// A legacy database can contain a signed value that cannot scan into a UID.
	backupTestExec(t, store, `INSERT INTO user (id, uid, game_server) VALUES (1, 123, 'us'), (2, -1, 'jp')`)
	backupTestExec(t, store, `INSERT INTO record VALUES (10, 1, 6, 201, 301, 100), (-1, 2, 6, 201, 302, 200)`)
	path := filepath.Join(t.TempDir(), "account.json")
	if err := store.ExportAccount(t.Context(), path, 1); err != nil {
		t.Fatal(err)
	}
	got := backupTestRead(t, path)
	if !got.IsAccountBackup() || len(got.Accounts) != 1 || got.Accounts[0].UID != 123 || len(got.Pulls) != 1 || got.Pulls[0].ID != 10 {
		t.Fatalf("account export = %+v", got)
	}
	if err := store.ExportAccount(t.Context(), path, 3); !errors.Is(err, ErrAccountMissing) {
		t.Fatalf("missing account export = %v, want account missing", err)
	}
	if after := backupTestRead(t, path); !reflect.DeepEqual(after, got) {
		t.Fatal("missing account export changed the existing backup")
	}
}

func TestHistoryAccountBackupRejectsInvalidScope(t *testing.T) {
	store := newBackupTestStore(t)
	backupTestExec(t, store, `INSERT INTO user (id, uid, game_server) VALUES (1, 123, 'us')`)
	_, reviewed := backupTestSnapshot(t, store)
	for _, tc := range []struct {
		name   string
		change func(*HistoryBackup)
	}{
		{"unknown scope", func(b *HistoryBackup) { b.Scope = "other" }},
		{"empty account scope", func(b *HistoryBackup) { b.Accounts = []HistoryAccount{} }},
		{"multiple accounts", func(b *HistoryBackup) { b.Accounts = append(b.Accounts, HistoryAccount{ID: 2, UID: 123, Server: "jp"}) }},
		{"foreign pull", func(b *HistoryBackup) { b.Pulls = append(b.Pulls, HistoryPull{ID: 10, UserID: 2, PoolType: 6}) }},
		{"foreign outcome", func(b *HistoryBackup) { b.Outcomes = append(b.Outcomes, HistoryOutcome{2, 10, "win"}) }},
		{"foreign target label", func(b *HistoryBackup) { b.Targets = append(b.Targets, HistoryTarget{2, 201, 100, 301}) }},
		{"foreign pull review", func(b *HistoryBackup) { b.PullTargets = []HistoryPullTarget{{2, 10, 301}} }},
		{"missing reviewed pull", func(b *HistoryBackup) { b.PullTargets = []HistoryPullTarget{{1, 99, 301}} }},
		{"duplicate review", func(b *HistoryBackup) { b.PullTargets = []HistoryPullTarget{{1, 10, 301}, {1, 10, 0}} }},
		{"invalid reviewed target", func(b *HistoryBackup) { b.PullTargets = []HistoryPullTarget{{1, 10, -2}} }},
		{"pre-selector review", func(b *HistoryBackup) {
			b.Pulls[0].PoolType = 1
			b.Pulls[0].Timestamp = StandardSelectorUSStart - 1
			b.PullTargets = []HistoryPullTarget{{1, 10, 301}}
		}},
		{"ambiguous reviewed pull", func(b *HistoryBackup) {
			duplicate := b.Pulls[0]
			duplicate.ItemID = 302
			b.Pulls = append(b.Pulls, duplicate)
			b.PullTargets = []HistoryPullTarget{{1, 10, 301}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backup, err := store.snapshot(t.Context(), 1)
			if err != nil {
				t.Fatal(err)
			}
			backup.Pulls = append(backup.Pulls, HistoryPull{ID: 10, UserID: 1, PoolType: 6, PoolID: 201, ItemID: 301, Timestamp: 100})
			tc.change(backup)
			if path, err := store.Restore(t.Context(), reviewed, backup); path != "" || !errors.Is(err, ErrInvalidBackup) {
				t.Fatalf("restore = %q, %v, want invalid backup", path, err)
			}
			if _, err := os.Stat(store.safetyDirectory()); !os.IsNotExist(err) {
				t.Fatalf("rejected restore created a safety backup directory: %v", err)
			}
			if _, digest := backupTestSnapshot(t, store); digest != reviewed {
				t.Fatal("rejected restore changed history")
			}
		})
	}
}

func TestHistoryAccountRestoreStaleReviewAndRotation(t *testing.T) {
	store := newBackupTestStore(t)
	backupTestExec(t, store, `INSERT INTO user (id, uid, game_server) VALUES (1, 123, 'us'), (2, 123, 'jp')`)
	backupTestSetting(t, store, "bannerTarget:1:201:100", "301")
	before, stale := backupTestSnapshot(t, store)
	account, err := store.snapshot(t.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetRetention(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	dir := store.safetyDirectory()
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	oldName := "elmo-auto-20990101T000000000000000Z-00000000000000000000000000000001.json"
	oldPath := filepath.Join(dir, oldName)
	if err := writeHistoryBackupFile(oldPath, historyBackupFile{HistoryBackup: before, AutomaticName: oldName}); err != nil {
		t.Fatal(err)
	}
	manual := filepath.Join(dir, "elmo-auto-20990102T000000000000000Z-00000000000000000000000000000002.json")
	if err := writeBackup(manual, account); err != nil {
		t.Fatal(err)
	}
	backupTestExec(t, store, `UPDATE setting SET value = '302' WHERE key = 'bannerTarget:1:201:100'`)
	current, reviewed := backupTestSnapshot(t, store)
	if path, err := store.Restore(t.Context(), stale, account); path != "" || !errors.Is(err, ErrHistoryChanged) {
		t.Fatalf("stale restore = %q, %v, want history changed", path, err)
	}
	assertAccountSafetyFiles(t, dir, oldPath, manual)
	if _, digest := backupTestSnapshot(t, store); digest != reviewed {
		t.Fatal("stale restore changed live history")
	}

	latest, err := store.Restore(t.Context(), reviewed, account)
	if err != nil {
		t.Fatal(err)
	}
	assertAccountSafetyFiles(t, dir, latest, manual)
	if got := backupTestRead(t, latest); !reflect.DeepEqual(got, current) {
		t.Fatalf("latest safety backup = %+v, want %+v", got, current)
	}
	if got := backupTestRead(t, manual); !reflect.DeepEqual(got, account) {
		t.Fatalf("manual account backup changed: %+v", got)
	}
	if _, digest := backupTestSnapshot(t, store); digest != stale {
		t.Fatal("fresh restore did not restore the reviewed account backup")
	}
}

func assertAccountSafetyFiles(t *testing.T, dir string, paths ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, want := make(map[string]bool), make(map[string]bool)
	for _, entry := range entries {
		got[entry.Name()] = true
	}
	for _, path := range paths {
		want[filepath.Base(path)] = true
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("safety directory = %v, want %v", got, want)
	}
}

func assertHistoryBackupExcludes(t *testing.T, path string, excluded ...string) {
	t.Helper()
	encoded, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range excluded {
		if bytes.Contains(encoded, []byte(value)) {
			t.Fatalf("backup contains excluded field or fixture value %q", value)
		}
	}
}
