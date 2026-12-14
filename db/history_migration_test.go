package db

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestMigrationBackupOnceAndFailureBeforeChange(t *testing.T) {
	for _, blocked := range []bool{false, true} {
		t.Run(map[bool]string{false: "recoverable", true: "folder blocked"}[blocked], func(t *testing.T) {
			root := t.TempDir()
			path := filepath.Join(root, "old.db")
			safety := filepath.Join(root, automaticDirectory)
			old, err := sql.Open("sqlite", path)
			if err != nil {
				t.Fatal(err)
			}
			defer old.Close()
			_, err = old.Exec(`CREATE TABLE user(id INTEGER PRIMARY KEY, uid INTEGER, game_server TEXT, game_data_dir TEXT);
				INSERT INTO user VALUES (5, 987, 'us', 'private-fixture-path');
				CREATE TABLE record(id INTEGER, user_id INTEGER, pool_type INTEGER, pool_id INTEGER, item_id INTEGER, timestamp INTEGER);
				INSERT INTO record VALUES (10, 5, 1, 1001, 1015, 321);`)
			if err != nil {
				t.Fatal(err)
			}
			if blocked {
				if err := os.WriteFile(safety, []byte("blocked"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			engine, err := openDatabase(path)
			if blocked {
				if err == nil {
					engine.Close()
					t.Fatal("database was changed despite unavailable backup")
				}
				var count int
				if err := old.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name='setting'`).Scan(&count); err != nil || count != 0 {
					t.Fatalf("failed migration wrote schema: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			engine.Close()
			engine, err = openDatabase(path)
			if err != nil {
				t.Fatal(err)
			}
			defer engine.Close()
			files, err := os.ReadDir(safety)
			if err != nil || len(files) != 1 {
				t.Fatalf("expected exactly one backup, got %d: %v", len(files), err)
			}
			file := filepath.Join(safety, files[0].Name())
			data, err := os.ReadFile(file)
			if err != nil || bytes.Contains(data, []byte("private-fixture-path")) {
				t.Fatal("unsafe migration backup")
			}
			saved, err := ReadHistoryBackup(file)
			if err != nil || len(saved.Accounts) != 1 || len(saved.Pulls) != 1 || saved.Pulls[0].ItemID != 1015 {
				t.Fatalf("history missing: %v", err)
			}
		})
	}
}
