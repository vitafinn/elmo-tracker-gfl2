package service

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestForgetSavedConnection(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, CONFIG_FILE_NAME)
	if err := os.WriteFile(path, []byte("synthetic fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	history := filepath.Join(dir, "history.fixture")
	if err := os.WriteFile(history, []byte("history"), 0600); err != nil {
		t.Fatal(err)
	}
	sessionMutex.Lock()
	previous, generation := ActiveSession, captureGeneration
	ActiveSession = SessionConfig{UidString: "123", AccessToken: "fixture", FullGachaRecordUrl: "https://example.invalid"}
	sessionMutex.Unlock()
	t.Cleanup(func() {
		sessionMutex.Lock()
		ActiveSession, captureGeneration = previous, generation
		sessionMutex.Unlock()
	})

	captureMutex.Lock()
	systemProxyActive = true
	captureMutex.Unlock()
	err := forgetSavedConnection(path)
	captureMutex.Lock()
	systemProxyActive = false
	captureMutex.Unlock()
	if !errors.Is(err, ErrSavedConnectionBusy) {
		t.Fatalf("active capture: got %v", err)
	}
	if _, err := os.Stat(path); err != nil || !logConnectionAllowed(path) {
		t.Fatalf("busy forget modified the connection: %v", err)
	}
	for attempt := 0; attempt < 2; attempt++ {
		if err := forgetSavedConnection(path); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected the sidecar to be removed, got %v", err)
	}
	if logConnectionAllowed(path) {
		t.Fatal("game log fallback is still enabled")
	}
	if data, err := os.ReadFile(history); err != nil || string(data) != "history" {
		t.Fatalf("history fixture changed: %q, %v", data, err)
	}
	sessionMutex.Lock()
	defer sessionMutex.Unlock()
	if ActiveSession != (SessionConfig{}) || captureGeneration == generation {
		t.Fatal("active capture was not cleared and invalidated")
	}
}
