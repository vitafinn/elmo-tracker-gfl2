package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/request"
	"ElmoBeacon/service"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var (
	errImportConnectionUnavailable = errors.New("IMPORT_CONNECTION_UNAVAILABLE")
	errImportCredentialsRejected   = errors.New("IMPORT_CREDENTIALS_REJECTED")
	errImportReviewChanged         = errors.New("IMPORT_REVIEW_CHANGED")
	errSavedConnectionBusy         = errors.New("SAVED_CONNECTION_BUSY")
	errSavedConnectionUnavailable  = errors.New("SAVED_CONNECTION_UNAVAILABLE")
)

type ImportAccount struct {
	LocalID string
	UID     string
	Server  string
}

type ImportPreview struct {
	Ticket           string
	Selected         *ImportAccount
	Connected        *ImportAccount
	IdentitySource   string
	ConnectionSource string
	Status           string
}

type preparedImport struct {
	preview    ImportPreview
	info       service.GameUserInfo
	selectedID int64
	expires    time.Time
}

// PrepareImport reviews an update against the local account shown in the window.
func (a *App) PrepareImport(source string, selectedID int64) (ImportPreview, error) {
	return a.prepareImport(source, selectedID, false)
}

// PrepareNewAccountImport requires a fresh capture started for this purpose.
func (a *App) PrepareNewAccountImport(selectedID int64) (ImportPreview, error) {
	return a.prepareImport("os", selectedID, true)
}

func (a *App) prepareImport(source string, selectedID int64, newAccount bool) (ImportPreview, error) {
	a.importMu.Lock()
	defer a.importMu.Unlock()
	if a.importBusy {
		return ImportPreview{}, fmt.Errorf("import already running")
	}
	a.pendingImport = nil
	if source != "os" {
		return ImportPreview{}, fmt.Errorf("invalid import source")
	}
	var info *service.GameUserInfo
	var err error
	if newAccount {
		info, err = service.CapturedImportAccount()
	} else {
		info, err = service.GetUserInfoOS()
	}
	if err != nil || info == nil || info.Uid == 0 {
		return ImportPreview{}, errImportConnectionUnavailable
	}
	if info.GameServer == service.GameServerCN {
		return ImportPreview{}, fmt.Errorf("the China client is not supported by Elmo Tracker")
	}
	if info.IdentitySource == "webshop" && info.GameServer != service.GameServerUS {
		return ImportPreview{}, fmt.Errorf("Darkwinter webshop cannot identify a Haoplay account; reconnect using its game UID")
	}
	return a.reviewImportAccount(info, selectedID, newAccount)
}

func importAccount(user model.User) *ImportAccount {
	account := &ImportAccount{UID: strconv.FormatUint(user.Uid, 10), Server: user.GameServer}
	if user.Id > 0 {
		account.LocalID = strconv.FormatInt(user.Id, 10)
	}
	return account
}

func (a *App) importAccounts(info *service.GameUserInfo, selectedID int64) (selected, connected *ImportAccount, err error) {
	if selectedID > 0 {
		var user model.User
		found, readErr := db.Engine.ID(selectedID).Get(&user)
		if readErr != nil {
			return nil, nil, fmt.Errorf("could not read the selected account")
		}
		if found {
			selected = importAccount(user)
		}
	}
	user := model.User{Uid: info.Uid, GameServer: string(info.GameServer)}
	if _, err := db.Engine.Where("game_server = ? AND uid = ?", user.GameServer, user.Uid).Asc("id").Get(&user); err != nil {
		return nil, nil, fmt.Errorf("could not read the connected account")
	}
	return selected, importAccount(user), nil
}

func (a *App) reviewImportAccount(info *service.GameUserInfo, selectedID int64, newAccount bool) (ImportPreview, error) {
	selected, connected, err := a.importAccounts(info, selectedID)
	if err != nil {
		return ImportPreview{}, err
	}
	method := info.IdentitySource
	switch method {
	case "manual", "webshop", "hash", "gameLog":
	default:
		method = "saved"
	}
	preview := ImportPreview{
		Selected: selected, Connected: connected, IdentitySource: method, ConnectionSource: info.ConnectionSource,
	}
	switch {
	case newAccount && connected.LocalID != "":
		preview.Status = "alreadyExists"
	case newAccount:
		preview.Status = "newAccount"
	case selected == nil:
		preview.Status = "selectionRequired"
	case *selected != *connected:
		preview.Status = "mismatch"
	default:
		preview.Status = "update"
	}
	if preview.Status == "update" || preview.Status == "newAccount" {
		var token [24]byte
		if _, err := rand.Read(token[:]); err != nil {
			return ImportPreview{}, err
		}
		preview.Ticket = hex.EncodeToString(token[:])
		a.pendingImport = &preparedImport{preview: preview, info: *info, selectedID: selectedID, expires: time.Now().Add(5 * time.Minute)}
	}
	return preview, nil
}

func (a *App) takePreparedImport(ticket, uid string) (*preparedImport, error) {
	a.importMu.Lock()
	defer a.importMu.Unlock()
	pending := a.pendingImport
	if a.importBusy || pending == nil || ticket == "" || pending.preview.Ticket != ticket || pending.preview.Connected == nil || pending.preview.Connected.UID != uid || !time.Now().Before(pending.expires) {
		return nil, errImportReviewChanged
	}
	a.pendingImport = nil
	selected, connected, err := a.importAccounts(&pending.info, pending.selectedID)
	if err != nil {
		return nil, err
	}
	if (selected == nil) != (pending.preview.Selected == nil) || selected != nil && *selected != *pending.preview.Selected || *connected != *pending.preview.Connected {
		return nil, errImportReviewChanged
	}
	a.importBusy = true
	return pending, nil
}

func (a *App) ConfirmImport(ticket, uid string) (*service.SyncResult, error) {
	pending, err := a.takePreparedImport(ticket, uid)
	if err != nil {
		return nil, err
	}
	defer func() { a.importMu.Lock(); a.importBusy = false; a.importMu.Unlock() }()
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	var id int64
	if pending.preview.Connected.LocalID != "" {
		id, err = strconv.ParseInt(pending.preview.Connected.LocalID, 10, 64)
		if err != nil {
			return nil, errImportReviewChanged
		}
	}
	result, err := service.SyncReviewedRecordsContext(ctx, &pending.info, id, func(event service.ImportProgress) {
		if a.ctx != nil {
			runtime.EventsEmit(ctx, "importProgress", event)
		}
	})
	if errors.Is(err, request.ErrHistoryCredentialsRejected) {
		return nil, errImportCredentialsRejected
	}
	if errors.Is(err, service.ErrImportAccountChanged) {
		return nil, errImportReviewChanged
	}
	return result, err
}
