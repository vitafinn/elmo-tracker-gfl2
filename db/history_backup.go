package db

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	historyFormat   = "elmo-tracker-history"
	historyVersion  = 1
	maxBackupBytes  = 256 << 20
	maxLocalID      = 1<<53 - 1 // Local account IDs also cross the Wails number boundary.
	maxPullTime     = (math.MaxInt64 - 999) / 1000
	maxReceiptTime  = 8_640_000_000_000
	maxReceiptPulls = 100000
)

var ErrInvalidBackup = errors.New("invalid history backup")

type HistoryBackup struct {
	Format               string                       `json:"format"`
	Version              int                          `json:"version"`
	Accounts             []HistoryAccount             `json:"accounts"`
	Pulls                []HistoryPull                `json:"pulls"`
	Outcomes             []HistoryOutcome             `json:"selectorOutcomes"`
	Targets              []HistoryTarget              `json:"bannerTargets,omitempty"`
	PullTargets          []HistoryPullTarget          `json:"pullTargets,omitempty"`
	StandardNoGuarantees []HistoryStandardNoGuarantee `json:"standardNoGuarantees,omitempty"`
	LegacyTargetRecords  []HistoryLegacyTargetRecords `json:"legacyTargetRecords,omitempty"`
	Scope                string                       `json:"scope,omitempty"`
}

const accountBackupScope = "account"

type HistoryTarget struct {
	UserID    int64 `json:"accountId,string"`
	BannerID  int64 `json:"bannerId,string"`
	Effective int64 `json:"effective"`
	ItemID    int64 `json:"itemId,string"`
}

type targetKey struct {
	userID, bannerID, effective int64
}

const targetPrefix = "bannerTarget:"

func targetSetting(target HistoryTarget) string {
	return fmt.Sprintf("%s%d:%d:%d", targetPrefix, target.UserID, target.BannerID, target.Effective)
}

func validTarget(target HistoryTarget) bool {
	return target.BannerID > 0 && target.Effective > 0 && target.ItemID >= -1
}

func parseTarget(key, value string) (HistoryTarget, bool) {
	parts := strings.Split(strings.TrimPrefix(key, targetPrefix), ":")
	if !strings.HasPrefix(key, targetPrefix) || len(parts) != 3 {
		return HistoryTarget{}, false
	}
	userID, userErr := strconv.ParseInt(parts[0], 10, 64)
	bannerID, bannerErr := strconv.ParseInt(parts[1], 10, 64)
	effective, timeErr := strconv.ParseInt(parts[2], 10, 64)
	itemID, itemErr := strconv.ParseInt(value, 10, 64)
	if itemErr != nil || itemID < -1 || strconv.FormatInt(itemID, 10) != value {
		itemID = -1
	}
	target := HistoryTarget{userID, bannerID, effective, itemID}
	return target, userErr == nil && bannerErr == nil && timeErr == nil &&
		userID > 0 && key == targetSetting(target) && validTarget(target)
}

type HistoryAccount struct {
	ID       int64           `json:"localId,string"`
	UID      uint64          `json:"uid,string"`
	Server   string          `json:"server"`
	Nickname string          `json:"nickname,omitempty"`
	Receipt  *HistoryReceipt `json:"historyCheck,omitempty"`
}

type HistoryReceipt struct {
	CheckedAt  int64 `json:"checkedAt"`
	AddedCount int   `json:"addedCount"`
}

type HistoryPull struct {
	ID        uint64 `json:"id,string"`
	UserID    int64  `json:"accountId,string"`
	PoolType  int64  `json:"poolType"`
	PoolID    int64  `json:"poolId,string"`
	ItemID    int64  `json:"itemId,string"`
	Timestamp int64  `json:"timestamp"`
}

type HistoryOutcome struct {
	UserID   int64  `json:"accountId,string"`
	RecordID uint64 `json:"recordId,string"`
	Outcome  string `json:"outcome"`
}

type outcomeKey struct {
	userID   int64
	recordID uint64
}

func ValidNickname(value string) bool {
	return value == strings.TrimSpace(value) && utf8.RuneCountInString(value) <= 64 &&
		utf8.ValidString(value) && !strings.ContainsFunc(value, unicode.IsControl)
}

func validReceipt(receipt HistoryReceipt) bool {
	return receipt.CheckedAt > 0 && receipt.CheckedAt <= maxReceiptTime && receipt.AddedCount >= 0 && receipt.AddedCount <= maxReceiptPulls
}

func validOutcome(value string) bool {
	switch value {
	case "auto", "unknown", "initial", "guaranteed", "win", "loss":
		return true
	}
	return false
}

func validServer(value string) bool {
	switch value {
	case "us", "intl", "jp", "kr", "tw", "cn":
		return true
	}
	return false
}

func (backup *HistoryBackup) validate() error {
	if backup.Format != historyFormat || backup.Version != historyVersion || backup.Accounts == nil || backup.Pulls == nil || backup.Outcomes == nil {
		return ErrInvalidBackup
	}
	if backup.Scope != "" && (backup.Scope != accountBackupScope || len(backup.Accounts) != 1) {
		return ErrInvalidBackup
	}
	accounts := make(map[int64]bool, len(backup.Accounts))
	for _, account := range backup.Accounts {
		if account.ID <= 0 || account.ID > maxLocalID || accounts[account.ID] || !ValidHistoryIdentity(account.UID, account.Server) || !ValidNickname(account.Nickname) || account.Receipt != nil && !validReceipt(*account.Receipt) {
			return ErrInvalidBackup
		}
		accounts[account.ID] = true
	}
	selectors := make(map[outcomeKey]bool)
	for _, pull := range backup.Pulls {
		if !accounts[pull.UserID] || pull.ID > math.MaxInt64 || pull.PoolType <= 0 || pull.PoolID < 0 || pull.ItemID < 0 || pull.Timestamp < 0 || pull.Timestamp > maxPullTime {
			return ErrInvalidBackup
		}
		if pull.PoolType == 6 || pull.PoolType == 7 {
			selectors[outcomeKey{pull.UserID, pull.ID}] = true
		}
	}
	for _, outcome := range backup.Outcomes {
		key := outcomeKey{outcome.UserID, outcome.RecordID}
		if !selectors[key] || !validOutcome(outcome.Outcome) {
			return ErrInvalidBackup
		}
		delete(selectors, key)
	}
	targets := make(map[targetKey]bool, len(backup.Targets))
	for _, target := range backup.Targets {
		key := targetKey{target.UserID, target.BannerID, target.Effective}
		if !accounts[target.UserID] || !validTarget(target) || targets[key] {
			return ErrInvalidBackup
		}
		targets[key] = true
	}
	if len(backup.PullTargets) != 0 {
		eligible := uniqueReviewableBackupPulls(backup.Pulls, backup.Accounts)
		for _, target := range backup.PullTargets {
			key := outcomeKey{target.UserID, target.RecordID}
			if !eligible[key] || target.ItemID < -1 {
				return ErrInvalidBackup
			}
			delete(eligible, key)
		}
	}
	if err := validateStandardNoGuarantees(backup.StandardNoGuarantees, backup.Pulls, backup.PullTargets); err != nil {
		return err
	}
	return validateLegacyTargetRecords(backup.LegacyTargetRecords, accounts, backup.Pulls)
}

type historyBackupFile struct {
	*HistoryBackup
	AutomaticName string `json:"automaticName,omitempty"`
}

func ReadHistoryBackup(path string) (*HistoryBackup, error) {
	file, err := readHistoryBackupFile(path)
	return file.HistoryBackup, err
}

func readHistoryBackupFile(path string) (historyBackupFile, error) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxBackupBytes {
		return historyBackupFile{}, ErrInvalidBackup
	}
	file, err := os.Open(path)
	if err != nil {
		return historyBackupFile{}, err
	}
	defer file.Close()
	input := &io.LimitedReader{R: file, N: maxBackupBytes + 1}
	decoder := json.NewDecoder(input)
	decoder.DisallowUnknownFields()
	backup := historyBackupFile{HistoryBackup: new(HistoryBackup)}
	if decoder.Decode(&backup) != nil || decoder.Decode(new(json.RawMessage)) != io.EOF || input.N <= 0 ||
		backup.AutomaticName != "" && (backup.IsAccountBackup() || !automaticName.MatchString(backup.AutomaticName)) {
		return historyBackupFile{}, ErrInvalidBackup
	}
	if err := backup.validate(); err != nil {
		return historyBackupFile{}, err
	}
	return backup, nil
}

func (backup *HistoryBackup) Fingerprint() ([32]byte, error) {
	hash := sha256.New()
	var digest [32]byte
	if err := json.NewEncoder(hash).Encode(backup); err != nil {
		return digest, err
	}
	return [32]byte(hash.Sum(nil)), nil
}

func accountSetting(prefix string, id int64) string {
	return prefix + strconv.FormatInt(id, 10)
}

const (
	nicknamePrefix = "accountNickname:"
	receiptPrefix  = "historyCheck:"
	outcomePrefix  = "selector.outcome/"
)

func outcomeSetting(userID int64, recordID uint64) string {
	return fmt.Sprintf("%s%d/%d", outcomePrefix, userID, recordID)
}

func collectRows[T any](rows *sql.Rows, scan func(*sql.Rows, *T) error) ([]T, error) {
	defer rows.Close()
	result := []T{}
	for rows.Next() {
		var value T
		if err := scan(rows, &value); err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, rows.Err()
}

func historyAccounts(tx *sql.Tx, accountID int64) ([]HistoryAccount, error) {
	query := `SELECT id, uid, game_server FROM user`
	var args []any
	if accountID != 0 {
		query += ` WHERE id = ?`
		args = append(args, accountID)
	}
	rows, err := tx.Query(query+` ORDER BY id`, args...)
	if err != nil {
		return nil, err
	}
	return collectRows(rows, func(row *sql.Rows, account *HistoryAccount) error {
		return row.Scan(&account.ID, &account.UID, &account.Server)
	})
}

func readHistory(tx *sql.Tx) (*HistoryBackup, error) {
	return readHistoryScope(tx, 0)
}

func readHistoryScope(tx *sql.Tx, accountID int64) (*HistoryBackup, error) {
	accounts, err := historyAccounts(tx, accountID)
	if err != nil {
		return nil, err
	}
	query := `SELECT id, user_id, pool_type, pool_id, item_id, timestamp FROM record`
	var args []any
	var scope string
	if accountID != 0 {
		if len(accounts) == 0 {
			return nil, ErrAccountMissing
		}
		query += ` WHERE user_id = ?`
		args = append(args, accountID)
		scope = accountBackupScope
	}
	rows, err := tx.Query(query+` ORDER BY rowid`, args...)
	if err != nil {
		return nil, err
	}
	pulls, err := collectRows(rows, func(row *sql.Rows, pull *HistoryPull) error {
		return row.Scan(&pull.ID, &pull.UserID, &pull.PoolType, &pull.PoolID, &pull.ItemID, &pull.Timestamp)
	})
	if err != nil {
		return nil, err
	}
	keys := make(map[string]outcomeKey)
	for _, pull := range pulls {
		if pull.PoolType == 6 || pull.PoolType == 7 {
			keys[outcomeSetting(pull.UserID, pull.ID)] = outcomeKey{pull.UserID, pull.ID}
		}
	}
	settings, err := readHistorySettings(tx, true, accountID)
	if err != nil {
		return nil, err
	}
	applyAccountSettings(accounts, settings)
	outcomes := []HistoryOutcome{}
	// Follow pull order to keep the fingerprint independent of map iteration.
	for _, pull := range pulls {
		key := outcomeSetting(pull.UserID, pull.ID)
		if ref, ok := keys[key]; ok && validOutcome(settings[key]) {
			outcomes = append(outcomes, HistoryOutcome{ref.userID, ref.recordID, settings[key]})
			delete(keys, key)
		}
	}
	accountIDs := make(map[int64]bool, len(accounts))
	for _, account := range accounts {
		accountIDs[account.ID] = true
	}
	var targets []HistoryTarget
	for key, value := range settings {
		if target, ok := parseTarget(key, value); ok && accountIDs[target.UserID] {
			targets = append(targets, target)
		}
	}
	sort.Slice(targets, func(i, j int) bool {
		a, b := targets[i], targets[j]
		if a.UserID != b.UserID {
			return a.UserID < b.UserID
		}
		if a.BannerID != b.BannerID {
			return a.BannerID < b.BannerID
		}
		return a.Effective < b.Effective
	})
	archives, err := readLegacyTargetRecords(accounts, settings)
	if err != nil {
		return nil, err
	}
	return &HistoryBackup{
		Format: historyFormat, Version: historyVersion, Scope: scope,
		Accounts: accounts, Pulls: pulls, Outcomes: outcomes, Targets: targets,
		PullTargets: readPullTargets(pulls, accounts, settings), LegacyTargetRecords: archives,
		StandardNoGuarantees: readStandardNoGuarantees(pulls, accounts, settings),
	}, nil
}

func (backup *HistoryBackup) IsAccountBackup() bool {
	return backup.Scope == accountBackupScope
}

func readHistorySettings(tx *sql.Tx, includeOutcomes bool, accountID int64) (map[string]string, error) {
	condition := `key GLOB 'accountNickname:*' OR key GLOB 'historyCheck:*'`
	if includeOutcomes {
		condition += ` OR key GLOB 'selector.outcome/*' OR key GLOB 'bannerTarget:*' OR key GLOB 'pullTarget:*' OR key GLOB 'bannerTargetRecords:*' OR key GLOB 'standardNoGuarantee:*'`
	}
	var args []any
	if accountID != 0 {
		condition = `key = ? OR key = ?`
		args = append(args, accountSetting(nicknamePrefix, accountID), accountSetting(receiptPrefix, accountID))
		if includeOutcomes {
			condition += ` OR key GLOB ? OR key GLOB ? OR key GLOB ? OR key GLOB ? OR key = ?`
			args = append(args, accountSetting(outcomePrefix, accountID)+"/*", accountSetting(targetPrefix, accountID)+":*", PullTargetSettingsPrefix(accountID)+"*", StandardNoGuaranteeSettingsPrefix(accountID)+"*", accountSetting(legacyTargetRecordsKey, accountID))
		}
	}
	rows, err := tx.Query(`SELECT key, value FROM setting WHERE `+condition+` ORDER BY rowid`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	settings := make(map[string]string)
	for rows.Next() {
		var key string
		var value sql.NullString
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		if previous, seen := settings[key]; !seen {
			settings[key] = value.String
		} else if strings.HasPrefix(key, legacyTargetRecordsKey) {
			settings[key] = "" // An ambiguous archive must fail validation for a backed-up account.
		} else if strings.HasPrefix(key, standardNoGuaranteePrefix) {
			settings[key] = ""
		} else if (strings.HasPrefix(key, pullTargetPrefix) || strings.HasPrefix(key, targetPrefix)) && previous != value.String {
			settings[key] = "-1"
		}
	}
	return settings, rows.Err()
}

func applyAccountSettings(accounts []HistoryAccount, settings map[string]string) {
	for i := range accounts {
		account := &accounts[i]
		if value := settings[accountSetting(nicknamePrefix, account.ID)]; ValidNickname(value) {
			account.Nickname = value
		}
		var stored struct {
			CheckedAt  *int64 `json:"checkedAt"`
			AddedCount *int   `json:"addedCount"`
		}
		if json.Unmarshal([]byte(settings[accountSetting(receiptPrefix, account.ID)]), &stored) == nil && stored.CheckedAt != nil && stored.AddedCount != nil {
			receipt := HistoryReceipt{*stored.CheckedAt, *stored.AddedCount}
			if validReceipt(receipt) {
				account.Receipt = &receipt
			}
		}
	}
}
