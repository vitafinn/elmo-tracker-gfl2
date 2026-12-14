package db

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestHistoryDatabaseLocation(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		preferred, legacy, sameDir bool
		mode                       string
	}{
		{name: "new installation"},
		{name: "same directory", preferred: true, legacy: true, sameDir: true},
		{name: "preferred only", preferred: true},
		{name: "legacy in place", legacy: true, mode: "active"},
		{name: "separate databases", preferred: true, legacy: true, mode: "separate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			bin := filepath.Join(root, "installed #100% 雪")
			cwd := filepath.Join(root, "working directory")
			if tc.sameDir {
				cwd = bin
			}
			for _, dir := range []string{bin, cwd} {
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
			}
			preferred, legacy := filepath.Join(bin, databaseName), filepath.Join(cwd, databaseName)
			for _, fixture := range []struct {
				path   string
				exists bool
			}{{preferred, tc.preferred}, {legacy, tc.legacy}} {
				if fixture.exists {
					if err := os.WriteFile(fixture.path, []byte("fixture"), 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			got, err := databaseLocation(
				func() (string, error) { return filepath.Join(bin, "tracker.exe"), nil },
				func() (string, error) { return cwd, nil },
			)
			want := DatabaseLocation{Path: preferred, LegacyMode: tc.mode}
			if tc.mode != "" {
				want.LegacyPath = legacy
			}
			if tc.mode == "active" {
				want.Path = legacy
			}
			if err != nil || got != want {
				t.Fatalf("location = %+v, %v, want %+v", got, err, want)
			}
			if !tc.preferred {
				if _, err := os.Stat(preferred); !os.IsNotExist(err) {
					t.Fatalf("location discovery created a preferred database: %v", err)
				}
			}
			if tc.legacy {
				if data, err := os.ReadFile(legacy); err != nil || string(data) != "fixture" {
					t.Fatalf("location discovery changed the legacy database: %v", err)
				}
			}
		})
	}
}

func TestHistoryOpenDatabaseAtNativePath(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Elmo #100% 雪")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, databaseName)
	engine, err := openDatabase(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { engine.Close() })
	// On Windows the temp directory supplies a real drive-qualified path.
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	magic := make([]byte, 16)
	if _, err := file.Read(magic); err != nil || string(magic) != "SQLite format 3\x00" {
		t.Fatalf("SQLite header at the selected native path = %q, %v", magic, err)
	}
}

func TestHistoryExportProtectsDatabasePaths(t *testing.T) {
	store := newBackupTestStore(t)
	previous := Location
	Location.LegacyPath = filepath.Join(t.TempDir(), "legacy.json")
	t.Cleanup(func() { Location = previous })
	if err := os.WriteFile(Location.LegacyPath, []byte("legacy fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(store.safetyDirectory(), 0700); err != nil {
		t.Fatal(err)
	}
	paths := []string{Location.LegacyPath, filepath.Join(store.safetyDirectory(), "manual.json")}
	alias := filepath.Join(filepath.Dir(store.Path), "database-alias.json")
	if err := os.Link(store.Path, alias); err != nil {
		t.Logf("hard link unavailable: %v", err)
	} else {
		paths = append(paths, alias)
	}
	for _, path := range paths {
		if err := store.Export(t.Context(), path); !errors.Is(err, ErrInvalidBackup) {
			t.Errorf("export to %s = %v, want invalid backup", filepath.Base(path), err)
		}
	}
	if data, err := os.ReadFile(Location.LegacyPath); err != nil || string(data) != "legacy fixture" {
		t.Fatalf("export changed the legacy database: %v", err)
	}
}
