package db

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const historyTestRecordID uint64 = 9007199254740993

func newBackupTestStore(t *testing.T) HistoryStore {
	t.Helper()
	path := filepath.Join(t.TempDir(), "history # sample.db")
	engine, err := openDatabase(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { engine.Close() })
	return HistoryStore{Engine: engine, Path: path}
}

func backupTestExec(t *testing.T, store HistoryStore, query string, args ...any) {
	t.Helper()
	if _, err := store.Engine.DB().DB.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func backupTestSnapshot(t *testing.T, store HistoryStore) (*HistoryBackup, [32]byte) {
	t.Helper()
	snapshot, err := store.Snapshot(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	digest, err := snapshot.Fingerprint()
	if err != nil {
		t.Fatal(err)
	}
	return snapshot, digest
}

func backupTestSetting(t *testing.T, store HistoryStore, key, value string) {
	t.Helper()
	backupTestExec(t, store, `INSERT INTO setting (key, value) VALUES (?, ?)`, key, value)
}

func backupTestRead(t *testing.T, path string) *HistoryBackup {
	t.Helper()
	backup, err := ReadHistoryBackup(path)
	if err != nil {
		t.Fatal(err)
	}
	return backup
}

func TestHistoryBackupRoundTrip(t *testing.T) {
	source := newBackupTestStore(t)
	backupTestExec(t, source, `INSERT INTO user (id, uid, game_server, game_data_dir, last_bbs_token)
		VALUES (1, 123, 'us', 'fixture-game-path', 'fixture-bbs-token'), (2, 123, 'jp', '', '')`)
	backupTestExec(t, source, `INSERT INTO record (id, user_id, pool_type, pool_id, item_id, timestamp)
		VALUES (?, 1, 6, 201, 301, 0), (?, 1, 6, 201, 302, 1700000000), (?, 2, 7, 202, 303, 1700000000)`,
		historyTestRecordID, historyTestRecordID, historyTestRecordID)
	backupTestExec(t, source, `INSERT INTO record (id, user_id, pool_type, pool_id, item_id, timestamp)
		VALUES (31, 1, 5, 4001, 1021, 1700000001), (32, 1, 5, 4101, 1021, 1700000002)`)
	backupTestSetting(t, source, "pullTarget:1:9007199254740993", "301") // Ambiguous record ID.
	backupTestSetting(t, source, "pullTarget:2:9007199254740993", "-1")
	backupTestSetting(t, source, "accountNickname:1", "Sample account")
	backupTestSetting(t, source, "historyCheck:1", `{"checkedAt":1700000123,"addedCount":0,"ignored":"fixture-receipt-secret"}`)
	backupTestSetting(t, source, "selector.outcome/1/9007199254740993", "win")
	backupTestSetting(t, source, "selector.outcome/2/9007199254740993", "loss")
	backupTestSetting(t, source, "selector.outcome/2/99", "unknown")
	backupTestSetting(t, source, "fixture-certificate-setting", "fixture-certificate-value")
	backupTestSetting(t, source, "lastUserId", "1")

	path := filepath.Join(t.TempDir(), "history.json")
	if err := source.Export(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(encoded, []byte(`"id":"9007199254740993"`)) || !bytes.Contains(encoded, []byte(`"recordId":"9007199254740993","itemId":"-1"`)) {
		t.Fatal("large record IDs were not encoded as decimal strings in pulls and reviews")
	}
	for _, excluded := range []string{"fixture-", "lastUserId", "gameDataDir", "lastBBSToken"} {
		if bytes.Contains(encoded, []byte(excluded)) {
			t.Fatalf("backup contains excluded field or value %q", excluded)
		}
	}
	backup := backupTestRead(t, path)
	want := &HistoryBackup{
		Format: historyFormat, Version: historyVersion,
		Accounts: []HistoryAccount{
			{ID: 1, UID: 123, Server: "us", Nickname: "Sample account", Receipt: &HistoryReceipt{CheckedAt: 1700000123}},
			{ID: 2, UID: 123, Server: "jp"},
		},
		Pulls: []HistoryPull{
			{ID: historyTestRecordID, UserID: 1, PoolType: 6, PoolID: 201, ItemID: 301},
			{ID: historyTestRecordID, UserID: 1, PoolType: 6, PoolID: 201, ItemID: 302, Timestamp: 1700000000},
			{ID: historyTestRecordID, UserID: 2, PoolType: 7, PoolID: 202, ItemID: 303, Timestamp: 1700000000},
			{ID: 31, UserID: 1, PoolType: 5, PoolID: 4001, ItemID: 1021, Timestamp: 1700000001},
			{ID: 32, UserID: 1, PoolType: 5, PoolID: 4101, ItemID: 1021, Timestamp: 1700000002},
		},
		Outcomes:    []HistoryOutcome{{UserID: 1, RecordID: historyTestRecordID, Outcome: "win"}, {UserID: 2, RecordID: historyTestRecordID, Outcome: "loss"}},
		PullTargets: []HistoryPullTarget{{UserID: 2, RecordID: historyTestRecordID, ItemID: -1}},
	}
	if !reflect.DeepEqual(backup, want) {
		t.Fatalf("exported backup = %+v, want %+v", backup, want)
	}

	target := newBackupTestStore(t)
	backupTestExec(t, target, `INSERT INTO user (id, uid, game_server, game_data_dir, last_bbs_token)
		VALUES (8, 123, 'us', 'local-path', 'local-token')`)
	backupTestSetting(t, target, "lastUserId", "8")
	backupTestSetting(t, target, "theme", "dark")
	backupTestSetting(t, target, "pullTarget:2:99", "306")
	before, reviewed := backupTestSnapshot(t, target)
	safety, err := target.Restore(t.Context(), reviewed, backup)
	if err != nil {
		t.Fatal(err)
	}
	if got := backupTestRead(t, safety); !reflect.DeepEqual(got, before) {
		t.Fatalf("safety backup = %+v, want pre-restore state %+v", got, before)
	}
	got, _ := backupTestSnapshot(t, target)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("restored history = %+v, want %+v", got, want)
	}
	backupTestExec(t, target, `INSERT INTO record VALUES (99, 2, 7, 202, 303, 1700000000)`)
	if after, _ := backupTestSnapshot(t, target); !reflect.DeepEqual(after.PullTargets, want.PullTargets) {
		t.Fatalf("post-restore import inherited a review: %+v", after.PullTargets)
	}
	for _, account := range []struct {
		id         int64
		dir, token string
	}{{1, "local-path", "local-token"}, {2, "", ""}} {
		var dir, token string
		err := target.Engine.DB().DB.QueryRow(`SELECT game_data_dir, last_bbs_token FROM user WHERE id = ?`, account.id).Scan(&dir, &token)
		if err != nil || dir != account.dir || token != account.token {
			t.Fatalf("unexpected saved connection on account %d: %v", account.id, err)
		}
	}
	for key, want := range map[string]string{"lastUserId": "1", "theme": "dark"} {
		var value string
		err := target.Engine.DB().DB.QueryRow(`SELECT value FROM setting WHERE key = ?`, key).Scan(&value)
		if err != nil || value != want {
			t.Fatalf("%s = %q, %v, want %q", key, value, err, want)
		}
	}
}

func TestHistoryDestructiveRollback(t *testing.T) {
	for _, operation := range []string{"restore", "remove"} {
		t.Run(operation, func(t *testing.T) {
			store := newBackupTestStore(t)
			backupTestExec(t, store, `INSERT INTO user (id, uid, game_server) VALUES (1, 123, 'us')`)
			backupTestExec(t, store, `INSERT INTO record VALUES (1, 1, 6, 2, 3, 0)`)
			backupTestSetting(t, store, "accountNickname:1", "Before")
			backupTestSetting(t, store, "selector.outcome/1/1", "loss")
			before, reviewed := backupTestSnapshot(t, store)
			var safety string
			var err error
			if operation == "restore" {
				backupTestExec(t, store, `CREATE TRIGGER fail_restore BEFORE INSERT ON record BEGIN SELECT RAISE(ABORT, 'fixture failure'); END`)
				safety, err = store.Restore(t.Context(), reviewed, before)
			} else {
				backupTestExec(t, store, `CREATE TRIGGER fail_remove BEFORE DELETE ON setting BEGIN SELECT RAISE(ABORT, 'fixture failure'); END`)
				safety, err = store.Remove(t.Context(), reviewed, 1)
			}
			if err == nil || !bytes.Contains([]byte(err.Error()), []byte("fixture failure")) || safety == "" {
				t.Fatalf("%s = %q, %v, want safety backup and injected failure", operation, safety, err)
			}
			after, _ := backupTestSnapshot(t, store)
			if !reflect.DeepEqual(after, before) || !reflect.DeepEqual(backupTestRead(t, safety), before) {
				t.Fatal("failed operation changed live history or its safety backup")
			}
		})
	}
}

func TestHistoryRemovalRequiresSafetyBackup(t *testing.T) {
	store := newBackupTestStore(t)
	backupTestExec(t, store, `INSERT INTO user (id, uid, game_server) VALUES (1, 123, 'us')`)
	before, reviewed := backupTestSnapshot(t, store)
	if err := os.WriteFile(store.safetyDirectory(), []byte("fixture obstruction"), 0600); err != nil {
		t.Fatal(err)
	}
	if path, err := store.Remove(t.Context(), reviewed, 1); path != "" || !errors.Is(err, ErrInvalidBackup) {
		t.Fatalf("removal without a safety backup = %q, %v", path, err)
	}
	after, _ := backupTestSnapshot(t, store)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("removal changed history before a safety backup could be written")
	}
}

func TestHistoryAutomaticBackupRotation(t *testing.T) {
	store := newBackupTestStore(t)
	dir := store.safetyDirectory()
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	snapshot, reviewed := backupTestSnapshot(t, store)
	// Existing backups are future-dated to exercise retaining the just-written
	// backup even when the system clock has moved backwards.
	for i := 1; i <= 7; i++ {
		name := fmt.Sprintf("elmo-auto-209901%02dT000000000000000Z-%032x.json", i, i)
		if err := writeHistoryBackupFile(filepath.Join(dir, name), historyBackupFile{HistoryBackup: snapshot, AutomaticName: name}); err != nil {
			t.Fatal(err)
		}
	}
	legacyName := "elmo-auto-20000104T000000000000000Z-00000000000000000000000000000000.json"
	if err := writeBackup(filepath.Join(dir, legacyName), snapshot); err != nil {
		t.Fatal(err)
	}
	manual := filepath.Join(dir, "elmo-auto-not-managed.json")
	if err := os.WriteFile(manual, []byte("manual backup"), 0600); err != nil {
		t.Fatal(err)
	}
	unmanagedDir := filepath.Join(dir, "elmo-auto-20000101T000000000000000Z-00000000000000000000000000000000.json")
	if err := os.Mkdir(unmanagedDir, 0700); err != nil {
		t.Fatal(err)
	}
	backupTestSymlink(t, manual, filepath.Join(dir, "elmo-auto-20000102T000000000000000Z-00000000000000000000000000000000.json"))
	latest, err := store.Restore(t.Context(), reviewed, snapshot)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := make(map[string]bool)
	for _, entry := range entries {
		if entry.Type().IsRegular() && entry.Name() != filepath.Base(manual) {
			got[entry.Name()] = true
		}
	}
	want := map[string]bool{filepath.Base(latest): true, legacyName: true}
	for i := 4; i <= 7; i++ {
		want[fmt.Sprintf("elmo-auto-209901%02dT000000000000000Z-%032x.json", i, i)] = true
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("retained automatic backups = %v, want %v", got, want)
	}
	if data, err := os.ReadFile(manual); err != nil || string(data) != "manual backup" {
		t.Fatalf("manual backup changed: %v", err)
	}
	if info, err := os.Stat(unmanagedDir); err != nil || !info.IsDir() {
		t.Fatalf("directory changed: %v", err)
	}
}

func backupTestSymlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Logf("symlink unavailable: %v", err)
		return
	}
	t.Cleanup(func() {
		if got, err := os.Readlink(link); err != nil || got != target {
			t.Errorf("rotation changed symlink: %q, %v", got, err)
		}
	})
}

func TestHistoryDestructiveOperationHonorsLock(t *testing.T) {
	store := newBackupTestStore(t)
	snapshot, reviewed := backupTestSnapshot(t, store)
	release, err := lockHistory(store.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if path, err := store.Restore(t.Context(), reviewed, snapshot); path != "" || !errors.Is(err, ErrHistoryBusy) {
		t.Fatalf("restore while locked = %q, %v", path, err)
	}
	if _, err := os.Stat(store.safetyDirectory()); !os.IsNotExist(err) {
		t.Fatalf("locked restore created a safety backup directory: %v", err)
	}
	release()
	if _, err := store.Restore(t.Context(), reviewed, snapshot); err != nil {
		t.Fatalf("restore after releasing lock: %v", err)
	}
}
