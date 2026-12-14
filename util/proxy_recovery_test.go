package util

import "testing"

// Exercise the ownership decision without opening the registry or changing Windows.
func TestProxyRecoveryOwnership(t *testing.T) {
	prior := proxySettings{Server: "previous.invalid:8080", ServerExists: true, EnableExists: true}
	record := proxyRecovery{Port: 50215, Original: prior}
	if !record.owns(record.installed()) || record.owns(prior) || record.owns(record.intermediate()) {
		t.Fatal("only the active tracker configuration should be recognized")
	}
	other := record.installed()
	other.Server = "127.0.0.1:50216"
	if record.owns(other) {
		t.Fatal("a different local proxy must be preserved")
	}
	record.Transition = true
	if !record.owns(record.intermediate()) || record.owns(other) || record.owns(prior) {
		t.Fatal("recovery after interruption must still match the recorded endpoint")
	}
	changed := record.intermediate()
	changed.EnableExists = false
	if record.owns(changed) {
		t.Fatal("a subsequently removed flag must be preserved")
	}
}
