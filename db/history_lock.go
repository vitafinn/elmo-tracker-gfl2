package db

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
)

var ErrHistoryBusy = errors.New("history is in use by another operation")

// LockHistory guards a confirmed game import against other processes using the same database.
func LockHistory() (release func(), err error) {
	return lockHistory(Location.Path)
}

func lockHistory(databasePath string) (func(), error) {
	path, err := filepath.EvalSymlinks(databasePath)
	if err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path+".history-lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := tryHistoryLock(file); err != nil {
		file.Close()
		return nil, err
	}
	// Closing the handle releases the OS lock. Keep the empty file so all
	// processes always open the same file, including after a crash.
	return sync.OnceFunc(func() { _ = file.Close() }), nil
}
