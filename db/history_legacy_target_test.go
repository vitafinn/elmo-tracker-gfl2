package db

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestHistoryBackupLegacyTargetArchiveRestore(t *testing.T) {
	store := newBackupTestStore(t)
	path := filepath.Join(t.TempDir(), "history.json")
	// Version 1 predates the archive. Its restored pulls are the legacy baseline.
	const oldBackup = `{"format":"elmo-tracker-history","version":1,
		"accounts":[{"localId":"1","uid":"123","server":"jp"},{"localId":"2","uid":"123","server":"us"}],
		"pulls":[{"id":"9007199254740993","accountId":"1","poolType":1,"poolId":"1001","itemId":"1015","timestamp":1738627200}],
		"selectorOutcomes":[],"bannerTargets":[{"accountId":"1","bannerId":"1001","effective":1738627200,"itemId":"1015"},
		{"accountId":"2","bannerId":"1001","effective":1738627200,"itemId":"1015"}]}`
	if err := os.WriteFile(path, []byte(oldBackup), 0600); err != nil {
		t.Fatal(err)
	}
	old := backupTestRead(t, path)
	_, reviewed := backupTestSnapshot(t, store)
	if _, err := store.Restore(t.Context(), reviewed, old); err != nil {
		t.Fatal(err)
	}
	if got, _ := backupTestSnapshot(t, store); !reflect.DeepEqual(got, old) {
		t.Fatalf("old backup restore = %+v", got)
	}

	tx := store.Engine.NewSession()
	defer tx.Close()
	if err := tx.Begin(); err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for _, account := range old.Accounts {
		if err := ArchiveLegacyBannerTargets(tx, account.ID); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := store.Export(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	archived := backupTestRead(t, path)
	want := []HistoryLegacyTargetRecords{{1, []string{"9007199254740993"}}, {2, []string{}}}
	if !reflect.DeepEqual(archived.LegacyTargetRecords, want) {
		t.Fatalf("exported archive = %+v, want %+v", archived.LegacyTargetRecords, want)
	}
	_, reviewed = backupTestSnapshot(t, store)
	safety, err := store.Restore(t.Context(), reviewed, old)
	if err != nil {
		t.Fatal(err)
	}
	if got := backupTestRead(t, safety); !reflect.DeepEqual(got, archived) {
		t.Fatalf("safety backup lost the archive: %+v", got)
	}
	got, reviewed := backupTestSnapshot(t, store)
	if !reflect.DeepEqual(got, old) {
		t.Fatalf("restoring old backup left archive settings: %+v", got)
	}
	if _, err := store.Restore(t.Context(), reviewed, archived); err != nil {
		t.Fatal(err)
	}
	if got, _ := backupTestSnapshot(t, store); !reflect.DeepEqual(got, archived) {
		t.Fatalf("full restore changed the archive: %+v", got)
	}
}

func TestHistoryBackupRejectsInvalidLegacyTargetArchive(t *testing.T) {
	store := newBackupTestStore(t)
	backupTestExec(t, store, `INSERT INTO user (id, uid, game_server) VALUES (1, 123, 'us'), (2, 123, 'jp')`)
	backupTestExec(t, store, `INSERT INTO record VALUES (1, 1, 1, 1001, 1015, 123), (2, 1, 3, 301, 1015, 123), (3, 2, 1, 1001, 1015, 123)`)
	valid, reviewed := backupTestSnapshot(t, store)
	for _, tc := range []struct {
		name     string
		archives []HistoryLegacyTargetRecords
	}{
		{"unknown account", []HistoryLegacyTargetRecords{{3, []string{}}}},
		{"duplicate account", []HistoryLegacyTargetRecords{{1, []string{"1"}}, {1, []string{}}}},
		{"duplicate record", []HistoryLegacyTargetRecords{{1, []string{"1", "1"}}}},
		{"other account's record", []HistoryLegacyTargetRecords{{1, []string{"3"}}}},
		{"missing record", []HistoryLegacyTargetRecords{{1, []string{"10"}}}},
		{"unrelated pool", []HistoryLegacyTargetRecords{{1, []string{"2"}}}},
		{"noncanonical ID", []HistoryLegacyTargetRecords{{1, []string{"01"}}}},
		{"overflowing ID", []HistoryLegacyTargetRecords{{1, []string{"9223372036854775808"}}}},
		{"null records", []HistoryLegacyTargetRecords{{1, nil}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			invalid := *valid
			invalid.LegacyTargetRecords = tc.archives
			if _, err := store.Restore(t.Context(), reviewed, &invalid); !errors.Is(err, ErrInvalidBackup) {
				t.Fatalf("restore with %+v = %v", tc.archives, err)
			}
		})
	}
}
