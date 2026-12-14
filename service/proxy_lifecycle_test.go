package service

import (
	"testing"
	"time"
)

func TestFinishImportConnection(t *testing.T) {
	connection := SessionConfig{
		UidString: "123", AccessToken: "synthetic-token", FullGachaRecordUrl: "https://gf2-gacha-record-us.sunborngame.com/fixture",
		IdentitySource: "manual", completedAt: time.Now(), newAccount: true,
	}
	previous := ActiveSession
	t.Cleanup(func() { ActiveSession = previous })

	ActiveSession = connection
	expiry := connection.completedAt.Add(captureFreshness)
	FinishImportConnection(expiry, true)
	if !ActiveSession.verified || ActiveSession.newAccount || !activeConnectionComplete() {
		t.Fatal("successful import did not retain an update-only connection")
	}
	if ActiveSession.completedAt != connection.completedAt {
		t.Fatal("successful import extended the connection lifetime")
	}
	if _, err := CapturedImportAccount(); err == nil {
		t.Fatal("verified update connection was accepted for adding an account")
	}

	FinishImportConnection(expiry, false)
	if ActiveSession != (SessionConfig{}) {
		t.Fatal("failed import retained the connection")
	}
	ActiveSession = connection
	ActiveSession.completedAt = connection.completedAt.Add(-captureFreshness)
	FinishImportConnection(ActiveSession.completedAt.Add(captureFreshness), true)
	if ActiveSession != (SessionConfig{}) {
		t.Fatal("successful import revived an expired connection")
	}
	ActiveSession = connection
	ActiveSession.completedAt = connection.completedAt.Add(time.Second)
	FinishImportConnection(expiry, false)
	if ActiveSession.AccessToken != connection.AccessToken || ActiveSession.completedAt == connection.completedAt {
		t.Fatal("cleanup from an older import changed the current connection")
	}
}

// With no capture active, stopping must not alter Windows proxy settings.
func TestStopCaptureWithoutSession(t *testing.T) {
	captureMutex.Lock()
	if mitmServer != nil || systemProxyActive {
		captureMutex.Unlock()
		t.Fatal("unexpected active capture")
	}
	captureMutex.Unlock()
	if err := StopCapture(); err != nil {
		t.Fatal(err)
	}
	if err := StopCapture(); err != nil {
		t.Fatal(err)
	}
}
