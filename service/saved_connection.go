package service

import (
	"errors"
	"os"
	"path/filepath"
)

const forgottenConnectionMarker = ".elmo-beacon-connection-forgotten"

var ErrSavedConnectionBusy = errors.New("capture is running")

func savedConnectionPath() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(executable), CONFIG_FILE_NAME), nil
}

func logConnectionAllowed(configPath string) bool {
	// Fail closed if the marker cannot be inspected.
	_, err := os.Lstat(filepath.Join(filepath.Dir(configPath), forgottenConnectionMarker))
	return os.IsNotExist(err)
}

// HasSavedConnection only reports availability, without exposing connection data.
func HasSavedConnection() (bool, error) {
	path, err := savedConnectionPath()
	if err != nil {
		return false, err
	}
	sessionMutex.Lock()
	defer sessionMutex.Unlock()
	if activeConnectionComplete() {
		return true, nil
	}
	if info, err := os.Lstat(path); err == nil {
		return !info.IsDir(), nil
	} else if !os.IsNotExist(err) {
		return false, err
	}
	if !logConnectionAllowed(path) {
		return false, nil
	}
	info, err := gameLogConnection()
	return err == nil && info != nil && info.Uid != 0, nil
}

// ForgetSavedConnection removes the executable's sidecar and clears the RAM
// capture. The marker prevents automatic reuse of credentials from the game log.
func ForgetSavedConnection() error {
	path, err := savedConnectionPath()
	if err != nil {
		return err
	}
	return forgetSavedConnection(path)
}

func forgetSavedConnection(path string) error {
	captureMutex.Lock()
	defer captureMutex.Unlock()
	if tcpListener != nil || mitmServer != nil || systemProxyActive {
		return ErrSavedConnectionBusy
	}

	sessionMutex.Lock()
	defer sessionMutex.Unlock()
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0 {
			return errors.New("invalid saved connection file")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	marker := filepath.Join(filepath.Dir(path), forgottenConnectionMarker)
	file, err := os.OpenFile(marker, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err == nil {
		if err := file.Close(); err != nil {
			return err
		}
	} else if !os.IsExist(err) {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	captureGeneration++
	ActiveSession = SessionConfig{}
	return nil
}

// activeConnectionComplete must be called under sessionMutex.
func activeConnectionComplete() bool {
	return ActiveSession.FullGachaRecordUrl != "" && ActiveSession.AccessToken != "" && ActiveSession.UidString != ""
}
