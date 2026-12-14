package handler

import (
	"ElmoBeacon/db"
	"crypto/rand"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var (
	errDataOperation = errors.New("dataOperationFailed")
	errDataReview    = errors.New("dataReviewChanged")
	errDataBusy      = errors.New("dataBusy")
	errDataBackup    = errors.New("dataInvalidBackup")
	errDataNickname  = errors.New("dataInvalidNickname")
)

const historyReviewLifetime = 5 * time.Minute

type DataSettings struct {
	Location        db.DatabaseLocation `json:"location"`
	Accounts        []db.AccountSummary `json:"accounts"`
	SafetyRetention int                 `json:"safetyRetention"`
}

type HistoryReview struct {
	Ticket          string `json:"ticket"`
	CurrentAccounts int    `json:"currentAccounts"`
	CurrentPulls    int    `json:"currentPulls"`
	Accounts        int    `json:"accounts"`
	Pulls           int    `json:"pulls"`
	AccountOnly     bool   `json:"accountOnly"`
}

type preparedHistory struct {
	ticket    string
	expires   time.Time
	digest    [32]byte
	backup    *db.HistoryBackup
	accountID int64
}

func historyStore() db.HistoryStore {
	return db.HistoryStore{Engine: db.Engine, Path: db.Location.Path}
}

func dataError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, db.ErrHistoryChanged), errors.Is(err, db.ErrAccountMissing):
		return errDataReview
	case errors.Is(err, db.ErrHistoryBusy):
		return errDataBusy
	case errors.Is(err, db.ErrInvalidBackup):
		return errDataBackup
	default:
		return errDataOperation
	}
}

func (a *App) GetDataSettings() (DataSettings, error) {
	store := historyStore()
	accounts, err := store.Accounts(a.ctx)
	if err != nil {
		return DataSettings{}, dataError(err)
	}
	keep, err := store.Retention(a.ctx)
	return DataSettings{Location: db.Location, Accounts: accounts, SafetyRetention: keep}, dataError(err)
}

func (a *App) SetHistorySafetyRetention(keep int) error {
	return dataError(historyStore().SetRetention(a.ctx, keep))
}

func (a *App) OpenHistoryDirectory() error {
	dir, err := historyDirectory(db.Location.Path)
	if err != nil {
		return dataError(err)
	}
	var program string
	switch goruntime.GOOS {
	case "windows":
		program = filepath.Join(os.Getenv("SystemRoot"), "explorer.exe")
		if !filepath.IsAbs(program) {
			return errDataOperation
		}
	case "darwin":
		program = "/usr/bin/open"
	default:
		program = "xdg-open"
	}
	cmd := exec.Command(program, dir)
	if err := cmd.Start(); err != nil {
		return dataError(err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func historyDirectory(database string) (string, error) {
	if !filepath.IsAbs(database) {
		return "", errDataOperation
	}
	path, err := filepath.EvalSymlinks(database)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errDataOperation
	}
	return filepath.Dir(path), nil
}

func (a *App) RenameHistoryAccount(accountID int64, nickname string) error {
	nickname = strings.TrimSpace(nickname)
	if !db.ValidNickname(nickname) {
		return errDataNickname
	}
	a.importMu.Lock()
	defer a.importMu.Unlock()
	if a.importBusy || a.pendingImport != nil {
		return errDataBusy
	}
	return dataError(historyStore().Rename(a.ctx, accountID, nickname))
}

func (a *App) ExportHistoryBackup() (bool, error) {
	return a.exportHistoryBackup(0, "elmo-history.json")
}

func (a *App) ExportHistoryAccountBackup(accountID int64) (bool, error) {
	if accountID <= 0 {
		return false, errDataReview
	}
	return a.exportHistoryBackup(accountID, "elmo-account-history.json")
}

func (a *App) exportHistoryBackup(accountID int64, filename string) (bool, error) {
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: filename,
		Filters:         []runtime.FileFilter{{DisplayName: "JSON", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return false, dataError(err)
	}
	if filepath.Ext(path) == "" {
		path += ".json"
	}
	store := historyStore()
	if accountID == 0 {
		err = store.Export(a.ctx, path)
	} else {
		err = store.ExportAccount(a.ctx, path, accountID)
	}
	return err == nil, dataError(err)
}

func (a *App) PrepareHistoryRestore() (*HistoryReview, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Filters: []runtime.FileFilter{{DisplayName: "JSON", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return nil, dataError(err)
	}
	backup, err := db.ReadHistoryBackup(path)
	if err != nil {
		return nil, dataError(err)
	}
	return a.prepareHistory(backup, 0)
}

func (a *App) PrepareHistoryAccountRemoval(accountID int64) (*HistoryReview, error) {
	if accountID <= 0 {
		return nil, errDataReview
	}
	return a.prepareHistory(nil, accountID)
}

func (a *App) prepareHistory(backup *db.HistoryBackup, accountID int64) (*HistoryReview, error) {
	a.importMu.Lock()
	defer a.importMu.Unlock()
	a.pendingHistory = nil
	if a.importBusy || a.pendingImport != nil {
		return nil, errDataBusy
	}
	current, err := historyStore().Snapshot(a.ctx)
	if err != nil {
		return nil, dataError(err)
	}
	review := &HistoryReview{Ticket: rand.Text(), CurrentAccounts: len(current.Accounts), CurrentPulls: len(current.Pulls)}
	if backup != nil {
		review.Accounts, review.Pulls = len(backup.Accounts), len(backup.Pulls)
		review.AccountOnly = backup.IsAccountBackup()
		if review.AccountOnly {
			review.CurrentAccounts, review.CurrentPulls = 0, 0
			incoming := backup.Accounts[0]
			var localID int64
			for _, account := range current.Accounts {
				if account.UID == incoming.UID && account.Server == incoming.Server {
					if localID != 0 {
						return nil, errDataReview
					}
					localID = account.ID
					review.CurrentAccounts++
				}
			}
			for _, pull := range current.Pulls {
				if pull.UserID == localID {
					review.CurrentPulls++
				}
			}
		}
	} else {
		for _, account := range current.Accounts {
			if account.ID == accountID {
				review.Accounts++
			}
		}
		if review.Accounts == 0 {
			return nil, errDataReview
		}
		for _, pull := range current.Pulls {
			if pull.UserID == accountID {
				review.Pulls++
			}
		}
	}
	digest, err := current.Fingerprint()
	if err != nil {
		return nil, dataError(err)
	}
	pending := &preparedHistory{review.Ticket, time.Now().Add(historyReviewLifetime), digest, backup, accountID}
	a.pendingHistory = pending
	time.AfterFunc(historyReviewLifetime, func() { a.DiscardHistoryReview(pending.ticket) })
	return review, nil
}

func (a *App) DiscardHistoryReview(ticket string) {
	a.importMu.Lock()
	defer a.importMu.Unlock()
	if a.pendingHistory != nil && a.pendingHistory.ticket == ticket {
		a.pendingHistory = nil
	}
}

func (a *App) ConfirmHistoryReview(ticket string) error {
	a.importMu.Lock()
	defer a.importMu.Unlock()
	if a.importBusy || a.pendingImport != nil {
		return errDataBusy
	}
	pending := a.pendingHistory
	if pending == nil || pending.ticket != ticket || !time.Now().Before(pending.expires) {
		return errDataReview
	}
	a.pendingHistory = nil
	store := historyStore()
	if pending.backup != nil {
		_, err := store.Restore(a.ctx, pending.digest, pending.backup)
		return dataError(err)
	}
	_, err := store.Remove(a.ctx, pending.digest, pending.accountID)
	return dataError(err)
}
