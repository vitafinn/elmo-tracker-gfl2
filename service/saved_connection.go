package service

import (
	"errors"
	"os"
	"path/filepath"
)

const CONFIG_FILE_NAME = "gacha_session_info.json"

var ErrSavedConnectionBusy = errors.New("capture is running")

func savedConnectionPath() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(executable), CONFIG_FILE_NAME), nil
}

// HasSavedConnection backs the legacy cleanup dialog. It checks file metadata only.
func HasSavedConnection() (bool, error) {
	path, err := savedConnectionPath()
	if err != nil {
		return false, err
	}
	return legacyConnectionExists(path)
}

func legacyConnectionExists(path string) (bool, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0 {
		return false, errors.New("invalid legacy connection file")
	}
	return true, nil
}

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
	if mitmServer != nil || systemProxyActive {
		return ErrSavedConnectionBusy
	}
	if exists, err := legacyConnectionExists(path); err != nil || !exists {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
