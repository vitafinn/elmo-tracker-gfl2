package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGameFolderDiscoveryDoesNotReconnect(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	path := filepath.Join(home, overseasMetadataLog)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	game := filepath.Join(home, "Client Folder", "Game_Data")
	const marker = "[Subsystems] Discovering subsystems at path "
	contents := strings.Repeat("x", 8192) + "\r\n" + marker + "relative/UnitySubsystems\r\n" + marker + filepath.ToSlash(game) + "/UnitySubsystems\r\n"
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	if got := discoverGameDataDir(path); got != filepath.Join(game, "LocalCache", "Data") {
		t.Fatalf("unexpected metadata directory %q", got)
	}
	sessionMutex.Lock()
	before := ActiveSession
	ActiveSession = SessionConfig{}
	sessionMutex.Unlock()
	t.Cleanup(func() {
		sessionMutex.Lock()
		ActiveSession = before
		sessionMutex.Unlock()
	})
	if info, err := GetUserInfoOS(); err == nil || info != nil {
		t.Fatal("a game folder must not authenticate an empty session")
	}
}
