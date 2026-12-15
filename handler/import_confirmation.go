package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/request"
	"ElmoBeacon/service"
	"ElmoBeacon/util"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

var (
	errImportConnectionUnavailable = errors.New("IMPORT_CONNECTION_UNAVAILABLE")
	errImportCredentialsRejected   = errors.New("IMPORT_CREDENTIALS_REJECTED")
	errImportReviewChanged         = errors.New("IMPORT_REVIEW_CHANGED")
	errImportCancelled             = errors.New("IMPORT_CANCELLED")
	errImportHistoryBusy           = errors.New("IMPORT_HISTORY_BUSY")
	errImportHistoryUnavailable    = errors.New("IMPORT_HISTORY_UNAVAILABLE")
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
	ctx        context.Context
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
	importReceipts.Delete(a)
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
	if errors.Is(err, util.ErrProxyRecovery) {
		return ImportPreview{}, err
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
	if info.ConnectionSource == "verified" {
		selected, connected, err := a.importAccounts(info, selectedID)
		if err != nil {
			return ImportPreview{}, err
		}
		if selected == nil || *selected != *connected {
			return ImportPreview{}, errImportConnectionUnavailable
		}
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
	case "manual", "webshop", "hash":
	default:
		method = "manual"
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
		expires := info.CaptureExpiresAt
		if expires.IsZero() {
			expires = time.Now().Add(5 * time.Minute)
		}
		a.pendingImport = &preparedImport{preview: preview, info: *info, selectedID: selectedID, expires: expires}
		ticket := preview.Ticket
		time.AfterFunc(time.Until(expires), func() {
			a.importMu.Lock()
			defer a.importMu.Unlock()
			if a.pendingImport != nil && a.pendingImport.preview.Ticket == ticket {
				a.pendingImport = nil
			}
		})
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
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	pending.ctx, a.importCancel = context.WithCancel(ctx)
	a.importBusy = true
	return pending, nil
}

func (a *App) ConfirmImport(ticket, uid string) (*ImportSuccessResult, error) {
	pending, err := a.takePreparedImport(ticket, uid)
	if err != nil {
		return nil, err
	}
	defer func() {
		a.importMu.Lock()
		defer a.importMu.Unlock()
		a.importCancel()
		a.importCancel = nil
		a.importBusy = false
	}()
	verified := false
	defer func() { service.FinishImportConnection(pending.info.CaptureExpiresAt, verified) }()
	ctx := pending.ctx
	if err := ctx.Err(); err != nil {
		if errors.Is(err, context.Canceled) && (a.ctx == nil || a.ctx.Err() == nil) {
			return nil, errImportCancelled
		}
		return nil, err
	}
	release, err := db.LockHistory()
	if errors.Is(err, db.ErrHistoryBusy) {
		return nil, errImportHistoryBusy
	}
	if err != nil {
		return nil, errImportHistoryUnavailable
	}
	defer release()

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
	if err != nil && errors.Is(ctx.Err(), context.Canceled) && (a.ctx == nil || a.ctx.Err() == nil) {
		return nil, errImportCancelled
	}
	if errors.Is(err, request.ErrHistoryCredentialsRejected) {
		return nil, errImportCredentialsRejected
	}
	if errors.Is(err, service.ErrImportAccountChanged) {
		return nil, errImportReviewChanged
	}
	if err != nil {
		return nil, err
	}
	verified = true
	return a.receiptForCommittedImport(ticket, result), nil
}

const (
	importReceiptLifetime = 10 * time.Minute
	importPullPageSize    = 25
	importFiveStarPreview = 5
)

var errImportReceiptUnavailable = errors.New("IMPORT_RECEIPT_UNAVAILABLE")

// One short-lived snapshot per App. Its receipt is the already-spent review
// ticket. The snapshot holds display rows only, and is never saved to disk.
var importReceipts sync.Map // *App -> *importReceipt

type ImportSuccessResult struct {
	AddedCount int
	Categories []ImportCategorySummary
	Receipt    string
}

type ImportCategorySummary struct {
	Category      int64
	Count         int
	FourStarCount int
	FiveStarCount int
	FiveStars     []ImportPullReward
}

type ImportPullReward struct {
	ItemID string
	Name   string
}

type ImportPullRow struct {
	Timestamp int64
	Reward    ImportPullReward
	Category  int64
	Rarity    int
}

type ImportPullPage struct {
	Rows    []ImportPullRow
	HasMore bool
}

type importReceipt struct {
	token   string
	expires time.Time
	rows    []ImportPullRow
}

func (a *App) receiptForCommittedImport(ticket string, result *service.SyncResult) *ImportSuccessResult {
	var committed []model.Record
	for _, pool := range result.CommittedPulls() {
		committed = append(committed, pool...)
	}
	if len(committed) == 0 {
		return &ImportSuccessResult{}
	}
	// Optional display metadata must not turn a committed import into a failure.
	_, metadata, _ := a.loadPullMetadata(committed[0].UserId)
	summary, rows := summarizeImportedPulls(committed, metadata)
	summary.Receipt = ticket
	importReceipts.Store(a, &importReceipt{token: ticket, expires: time.Now().Add(importReceiptLifetime), rows: rows})
	time.AfterFunc(importReceiptLifetime, func() { a.DismissImportReceipt(ticket) })
	return &summary
}

func summarizeImportedPulls(committed []model.Record, metadata pullMetadata) (ImportSuccessResult, []ImportPullRow) {
	slices.SortFunc(committed, func(a, b model.Record) int {
		if order := cmp.Compare(b.Timestamp, a.Timestamp); order != 0 {
			return order
		}
		return cmp.Compare(b.Id, a.Id)
	})
	rows := make([]ImportPullRow, 0, len(committed))
	categories := make(map[int64]*ImportCategorySummary)
	for _, record := range committed {
		reward := ImportPullReward{
			ItemID: strconv.FormatInt(record.ItemId, 10),
			Name:   localizedPullName(metadata.items[record.ItemId].GetName().GetId(), metadata.languages),
		}
		category := record.PoolType
		rarity := 0
		switch category {
		case service.ReunionWeapons, service.ReunionDolls, service.Exclusive, 1, 2, 3, 4, 5, 6, 7, 8:
			rarity = metadata.recordedRank(record)
		case 9, 10:
			// Outfit access has no pull rarity.
		default:
			// Group new categories in the overview. Pages carry the exact category.
			category = 0
		}
		rows = append(rows, ImportPullRow{Timestamp: record.Timestamp, Reward: reward, Category: record.PoolType, Rarity: rarity})
		if categories[category] == nil {
			categories[category] = &ImportCategorySummary{Category: category}
		}
		group := categories[category]
		group.Count++
		switch rarity {
		case 4:
			group.FourStarCount++
		case 5:
			group.FiveStarCount++
			if len(group.FiveStars) < importFiveStarPreview {
				group.FiveStars = append(group.FiveStars, reward)
			}
		}
	}
	summary := ImportSuccessResult{AddedCount: len(rows), Categories: make([]ImportCategorySummary, 0, len(categories))}
	for _, group := range categories {
		summary.Categories = append(summary.Categories, *group)
	}
	slices.SortFunc(summary.Categories, func(a, b ImportCategorySummary) int { return cmp.Compare(a.Category, b.Category) })
	return summary, rows
}

// GetImportPullPage returns a zero-based page from the confirmed import only.
func (a *App) GetImportPullPage(ticket string, page int) (ImportPullPage, error) {
	value, found := importReceipts.Load(a)
	if !found {
		return ImportPullPage{}, errImportReceiptUnavailable
	}
	receipt := value.(*importReceipt)
	if receipt.token != ticket || !time.Now().Before(receipt.expires) || page < 0 || page > (len(receipt.rows)-1)/importPullPageSize {
		return ImportPullPage{}, errImportReceiptUnavailable
	}
	start := page * importPullPageSize
	end := min(start+importPullPageSize, len(receipt.rows))
	return ImportPullPage{Rows: slices.Clone(receipt.rows[start:end]), HasMore: end < len(receipt.rows)}, nil
}

func (a *App) DismissImportReceipt(ticket string) {
	if value, found := importReceipts.Load(a); found && value.(*importReceipt).token == ticket {
		importReceipts.CompareAndDelete(a, value)
	}
}
