package db

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"xorm.io/xorm"
)

var (
	ErrHistoryChanged = errors.New("history changed after review")
	ErrAccountMissing = errors.New("account not found")
)

const automaticDirectory = "elmo-history-safety"
const automaticKeep = 5
const maxAutomaticKeep = 100
const automaticKeepKey = "historySafetyRetention"

var automaticName = regexp.MustCompile(`^elmo-auto-\d{8}T\d{15}Z-[0-9a-f]{32}\.json$`)

type HistoryStore struct {
	Engine *xorm.Engine
	Path   string
}

func (store HistoryStore) transact(ctx context.Context, write bool, run func(*sql.Tx) error) error {
	tx, err := store.Engine.DB().DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if write {
		// Acquire SQLite's writer lock before reading the state the user reviewed.
		if _, err := tx.Exec(`UPDATE setting SET value = value WHERE 0`); err != nil {
			return err
		}
	}
	if err := run(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (store HistoryStore) Snapshot(ctx context.Context) (*HistoryBackup, error) {
	return store.snapshot(ctx, 0)
}

func (store HistoryStore) snapshot(ctx context.Context, accountID int64) (snapshot *HistoryBackup, err error) {
	err = store.transact(ctx, false, func(tx *sql.Tx) error {
		snapshot, err = readHistoryScope(tx, accountID)
		return err
	})
	return
}

// AccountSummary is the public UI representation. Keep the backup encoding
// independent so string-encoded identifiers cross the bridge predictably.
type AccountSummary struct {
	LocalID    int64  `json:"localId"`
	UID        string `json:"uid"`
	Server     string `json:"server"`
	Nickname   string `json:"nickname"`
	CheckedAt  int64  `json:"checkedAt"`
	AddedCount int    `json:"addedCount"`
	PullCount  int    `json:"pullCount"`
	FirstPull  int64  `json:"firstPull"`
	LastPull   int64  `json:"lastPull"`
}

func (store HistoryStore) Accounts(ctx context.Context) (summaries []AccountSummary, err error) {
	err = store.transact(ctx, false, func(tx *sql.Tx) error {
		accounts, err := historyAccounts(tx, 0)
		if err != nil {
			return err
		}
		settings, err := readHistorySettings(tx, false, 0)
		if err != nil {
			return err
		}
		applyAccountSettings(accounts, settings)
		rows, err := tx.Query(`SELECT user_id, count(*),
			coalesce(min(timestamp) FILTER (WHERE timestamp BETWEEN 1 AND 8640000000000), 0),
			coalesce(max(timestamp) FILTER (WHERE timestamp BETWEEN 1 AND 8640000000000), 0)
			FROM record GROUP BY user_id`)
		if err != nil {
			return err
		}
		defer rows.Close()
		stats := make(map[int64]AccountSummary, len(accounts))
		for rows.Next() {
			var entry AccountSummary
			if err := rows.Scan(&entry.LocalID, &entry.PullCount, &entry.FirstPull, &entry.LastPull); err != nil {
				return err
			}
			stats[entry.LocalID] = entry
		}
		summaries = make([]AccountSummary, 0, len(accounts))
		for _, account := range accounts {
			entry := stats[account.ID]
			entry.LocalID, entry.UID = account.ID, strconv.FormatUint(account.UID, 10)
			entry.Server, entry.Nickname = account.Server, account.Nickname
			if account.Receipt != nil {
				entry.CheckedAt, entry.AddedCount = account.Receipt.CheckedAt, account.Receipt.AddedCount
			}
			summaries = append(summaries, entry)
		}
		return rows.Err()
	})
	return
}

func (store HistoryStore) Rename(ctx context.Context, id int64, nickname string) error {
	if !ValidNickname(nickname) {
		return ErrInvalidBackup
	}
	return store.transact(ctx, true, func(tx *sql.Tx) error {
		var found int
		if err := tx.QueryRow(`SELECT 1 FROM user WHERE id = ?`, id).Scan(&found); errors.Is(err, sql.ErrNoRows) {
			return ErrAccountMissing
		} else if err != nil {
			return err
		}
		return replaceSetting(tx, accountSetting(nicknamePrefix, id), nickname)
	})
}

func replaceSetting(tx *sql.Tx, key, value string) error {
	if _, err := tx.Exec(`DELETE FROM setting WHERE key = ?`, key); err != nil {
		return err
	}
	if value != "" {
		_, err := tx.Exec(`INSERT INTO setting (key, value) VALUES (?, ?)`, key, value)
		return err
	}
	return nil
}

func readRetention(tx *sql.Tx) (int, error) {
	var raw string
	err := tx.QueryRow(`SELECT coalesce(value, '') FROM setting WHERE key = ? ORDER BY rowid LIMIT 1`, automaticKeepKey).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	keep, err := strconv.Atoi(raw)
	if err != nil || keep < 1 || keep > maxAutomaticKeep {
		return automaticKeep, nil
	}
	return keep, nil
}

func (store HistoryStore) Retention(ctx context.Context) (keep int, err error) {
	err = store.transact(ctx, false, func(tx *sql.Tx) error {
		keep, err = readRetention(tx)
		return err
	})
	return
}

func (store HistoryStore) SetRetention(ctx context.Context, keep int) error {
	if keep < 1 || keep > maxAutomaticKeep {
		return ErrInvalidBackup
	}
	return store.transact(ctx, true, func(tx *sql.Tx) error {
		return replaceSetting(tx, automaticKeepKey, strconv.Itoa(keep))
	})
}

func (store HistoryStore) Export(ctx context.Context, path string) error {
	return store.export(ctx, path, 0)
}

func (store HistoryStore) ExportAccount(ctx context.Context, path string, accountID int64) error {
	if accountID <= 0 {
		return ErrAccountMissing
	}
	return store.export(ctx, path, accountID)
}

func (store HistoryStore) export(ctx context.Context, path string, accountID int64) error {
	path, err := resolvedDestination(path)
	if err != nil {
		return err
	}
	if !strings.EqualFold(filepath.Ext(path), ".json") {
		return ErrInvalidBackup
	}
	for _, database := range []string{store.Path, Location.LegacyPath} {
		if database == "" {
			continue
		}
		for _, suffix := range []string{"", "-wal", "-shm", "-journal", ".history-lock"} {
			protected, err := resolvedDestination(database + suffix)
			if err != nil || strings.EqualFold(path, protected) || sameExistingFile(path, protected) {
				return ErrInvalidBackup
			}
		}
	}
	if dir, err := filepath.EvalSymlinks(store.safetyDirectory()); err == nil && strings.EqualFold(filepath.Dir(path), dir) {
		return ErrInvalidBackup
	}
	snapshot, err := store.snapshot(ctx, accountID)
	if err != nil {
		return err
	}
	return writeBackup(path, snapshot)
}

func sameExistingFile(first, second string) bool {
	a, err := os.Stat(first)
	if err != nil {
		return false
	}
	b, err := os.Stat(second)
	return err == nil && os.SameFile(a, b)
}

func resolvedDestination(path string) (string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return "", err
	}
	resolved := filepath.Join(dir, filepath.Base(path))
	if info, err := os.Lstat(resolved); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return filepath.EvalSymlinks(resolved)
	}
	return resolved, nil
}

type boundedBackupWriter struct {
	io.Writer
	remaining int
}

func (writer *boundedBackupWriter) Write(data []byte) (int, error) {
	if len(data) > writer.remaining {
		return 0, ErrInvalidBackup
	}
	n, err := writer.Writer.Write(data)
	writer.remaining -= n
	return n, err
}

func writeBackup(path string, snapshot *HistoryBackup) error {
	return writeHistoryBackupFile(path, historyBackupFile{HistoryBackup: snapshot})
}

func writeHistoryBackupFile(path string, backup historyBackupFile) error {
	if err := backup.validate(); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".elmo-history-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	writer := boundedBackupWriter{Writer: file, remaining: maxBackupBytes}
	if err := json.NewEncoder(&writer).Encode(backup); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func (store HistoryStore) safetyDirectory() string {
	return filepath.Join(filepath.Dir(store.Path), automaticDirectory)
}

func (store HistoryStore) safetyBackup(snapshot *HistoryBackup) (string, error) {
	dir := store.safetyDirectory()
	if err := os.Mkdir(dir, 0700); err != nil && !os.IsExist(err) {
		return "", err
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", ErrInvalidBackup
	}
	var suffix [16]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		return "", err
	}
	stamp := strings.ReplaceAll(time.Now().UTC().Format("20060102T150405.000000000Z"), ".", "")
	filename := "elmo-auto-" + stamp + "-" + hex.EncodeToString(suffix[:]) + ".json"
	path := filepath.Join(dir, filename)
	if err := writeHistoryBackupFile(path, historyBackupFile{HistoryBackup: snapshot, AutomaticName: filename}); err != nil {
		return "", err
	}
	return path, nil
}

func (store HistoryStore) rotateAutomatic(keepPath string, keep int) {
	dir := store.safetyDirectory()
	if info, err := os.Lstat(dir); err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	kept := 1 // Always retain the backup just written, even after a clock change.
	for i := len(entries) - 1; i >= 0; i-- {
		entry := entries[i]
		if entry.Name() == filepath.Base(keepPath) || !automaticName.MatchString(entry.Name()) || !entry.Type().IsRegular() {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		backup, err := readHistoryBackupFile(path)
		if err != nil || backup.AutomaticName != entry.Name() {
			continue
		}
		if kept < keep {
			kept++
			continue
		}
		_ = os.Remove(path)
	}
}

func (store HistoryStore) destructive(ctx context.Context, reviewed [32]byte, change func(*sql.Tx, *HistoryBackup) error) (string, error) {
	release, err := lockHistory(store.Path)
	if err != nil {
		return "", err
	}
	defer release()
	var path string
	var keep int
	err = store.transact(ctx, true, func(tx *sql.Tx) error {
		var err error
		keep, err = readRetention(tx)
		if err != nil {
			return err
		}
		current, err := readHistory(tx)
		if err != nil {
			return err
		}
		digest, err := current.Fingerprint()
		if err != nil {
			return err
		}
		if digest != reviewed {
			return ErrHistoryChanged
		}
		path, err = store.safetyBackup(current)
		if err != nil {
			return err
		}
		return change(tx, current)
	})
	if path != "" {
		store.rotateAutomatic(path, keep)
	}
	return path, err
}

func (store HistoryStore) Restore(ctx context.Context, reviewed [32]byte, backup *HistoryBackup) (string, error) {
	if err := backup.validate(); err != nil {
		return "", err
	}
	return store.destructive(ctx, reviewed, func(tx *sql.Tx, current *HistoryBackup) error {
		if backup.IsAccountBackup() {
			return restoreAccount(tx, current, backup)
		}
		return restoreHistory(tx, current, backup)
	})
}

func (store HistoryStore) Remove(ctx context.Context, reviewed [32]byte, id int64) (string, error) {
	return store.destructive(ctx, reviewed, func(tx *sql.Tx, _ *HistoryBackup) error {
		result, err := tx.Exec(`DELETE FROM user WHERE id = ?`, id)
		if err != nil {
			return err
		}
		if count, err := result.RowsAffected(); err != nil || count != 1 {
			return ErrAccountMissing
		}
		if err := clearAccountHistory(tx, id); err != nil {
			return err
		}
		_, err = tx.Exec(`DELETE FROM setting WHERE key = 'lastUserId' AND value = ?`, strconv.FormatInt(id, 10))
		return err
	})
}

func clearAccountHistory(tx *sql.Tx, id int64) error {
	if _, err := tx.Exec(`DELETE FROM record WHERE user_id = ?`, id); err != nil {
		return err
	}
	_, err := tx.Exec(`DELETE FROM setting WHERE key = ? OR key = ? OR key GLOB ? OR key GLOB ? OR key GLOB ? OR key GLOB ? OR key = ?`,
		accountSetting(nicknamePrefix, id), accountSetting(receiptPrefix, id), accountSetting(outcomePrefix, id)+"/*", accountSetting(targetPrefix, id)+":*", PullTargetSettingsPrefix(id)+"*", StandardNoGuaranteeSettingsPrefix(id)+"*", accountSetting(legacyTargetRecordsKey, id))
	return err
}

func restoreAccount(tx *sql.Tx, current, backup *HistoryBackup) error {
	incoming := backup.Accounts[0]
	var id int64
	for _, local := range current.Accounts {
		if local.UID != incoming.UID || local.Server != incoming.Server {
			continue
		}
		if id != 0 {
			return ErrHistoryChanged
		}
		id = local.ID
	}
	if id != 0 {
		if err := clearAccountHistory(tx, id); err != nil {
			return err
		}
	} else {
		// Allocate independently of the source installation. Skip orphaned local
		// metadata and records as well, so account IDs never pick up their data.
		if err := tx.QueryRow(`SELECT coalesce(max(id), 0) FROM user`).Scan(&id); err != nil {
			return err
		}
		for {
			if id >= maxLocalID {
				return ErrInvalidBackup
			}
			id++
			var occupied bool
			if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM record WHERE user_id = ?)
				OR EXISTS(SELECT 1 FROM setting WHERE key = ? OR key = ? OR key GLOB ? OR key GLOB ? OR key GLOB ? OR key GLOB ? OR key = ? OR (key = 'lastUserId' AND value = ?))`,
				id, accountSetting(nicknamePrefix, id), accountSetting(receiptPrefix, id), accountSetting(outcomePrefix, id)+"/*",
				accountSetting(targetPrefix, id)+":*", PullTargetSettingsPrefix(id)+"*", StandardNoGuaranteeSettingsPrefix(id)+"*", accountSetting(legacyTargetRecordsKey, id), strconv.FormatInt(id, 10)).Scan(&occupied); err != nil {
				return err
			}
			if !occupied {
				break
			}
		}
		if _, err := tx.Exec(`INSERT INTO user (id, uid, game_server, game_data_dir, last_bbs_token) VALUES (?, ?, ?, '', '')`, id, incoming.UID, incoming.Server); err != nil {
			return err
		}
	}
	if err := restoreAccountSettings(tx, id, incoming); err != nil {
		return err
	}
	return restoreHistoryRows(tx, backup, id)
}

type localAccount struct {
	HistoryAccount
	gameDir string
	token   string
}

type accountIdentity struct {
	uid    uint64
	server string
}

func restoreHistory(tx *sql.Tx, current, backup *HistoryBackup) error {
	local := make(map[int64]localAccount, len(current.Accounts))
	identities := make(map[accountIdentity][]int64, len(current.Accounts))
	for _, account := range current.Accounts {
		entry := localAccount{HistoryAccount: account}
		if err := tx.QueryRow(`SELECT coalesce(game_data_dir, ''), coalesce(last_bbs_token, '') FROM user WHERE id = ?`, account.ID).Scan(&entry.gameDir, &entry.token); err != nil {
			return err
		}
		local[account.ID] = entry
		key := accountIdentity{account.UID, account.Server}
		identities[key] = append(identities[key], account.ID)
	}
	var selected string
	if err := tx.QueryRow(`SELECT coalesce(value, '') FROM setting WHERE key = 'lastUserId' ORDER BY rowid LIMIT 1`).Scan(&selected); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	selectedID, _ := strconv.ParseInt(selected, 10, 64)
	incomingCounts := make(map[accountIdentity]int, len(backup.Accounts))
	for _, account := range backup.Accounts {
		incomingCounts[accountIdentity{account.UID, account.Server}]++
	}
	for _, query := range []string{
		`DELETE FROM record`, `DELETE FROM user`,
		`DELETE FROM setting WHERE key GLOB 'accountNickname:*' OR key GLOB 'historyCheck:*' OR key GLOB 'selector.outcome/*' OR key GLOB 'bannerTarget:*' OR key GLOB 'pullTarget:*' OR key GLOB 'bannerTargetRecords:*' OR key GLOB 'standardNoGuarantee:*' OR key = 'lastUserId'`,
	} {
		if _, err := tx.Exec(query); err != nil {
			return err
		}
	}
	for _, account := range backup.Accounts {
		entry := local[account.ID]
		key := accountIdentity{account.UID, account.Server}
		if entry.UID != key.uid || entry.Server != key.server {
			entry = localAccount{}
			if matches := identities[key]; len(matches) == 1 && incomingCounts[key] == 1 {
				entry = local[matches[0]]
			}
		}
		if _, err := tx.Exec(`INSERT INTO user (id, uid, game_server, game_data_dir, last_bbs_token) VALUES (?, ?, ?, ?, ?)`,
			account.ID, account.UID, account.Server, entry.gameDir, entry.token); err != nil {
			return err
		}
		if account.Nickname == "" {
			account.Nickname = entry.Nickname
		}
		if err := restoreAccountSettings(tx, account.ID, account); err != nil {
			return err
		}
		if selectedID > 0 && selectedID == entry.ID {
			if err := replaceSetting(tx, "lastUserId", strconv.FormatInt(account.ID, 10)); err != nil {
				return err
			}
		}
	}
	return restoreHistoryRows(tx, backup, 0)
}

func restoreAccountSettings(tx *sql.Tx, id int64, account HistoryAccount) error {
	if err := replaceSetting(tx, accountSetting(nicknamePrefix, id), account.Nickname); err != nil {
		return err
	}
	if account.Receipt == nil {
		return nil
	}
	value, err := json.Marshal(account.Receipt)
	if err != nil {
		return err
	}
	return replaceSetting(tx, accountSetting(receiptPrefix, id), string(value))
}

func restoreHistoryRows(tx *sql.Tx, backup *HistoryBackup, accountID int64) error {
	localID := func(sourceID int64) int64 {
		if accountID != 0 {
			return accountID
		}
		return sourceID
	}
	insert, err := tx.Prepare(`INSERT INTO record (id, user_id, pool_type, pool_id, item_id, timestamp) VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer insert.Close()
	for _, pull := range backup.Pulls {
		if _, err := insert.Exec(pull.ID, localID(pull.UserID), pull.PoolType, pull.PoolID, pull.ItemID, pull.Timestamp); err != nil {
			return err
		}
	}
	for _, outcome := range backup.Outcomes {
		if err := replaceSetting(tx, outcomeSetting(localID(outcome.UserID), outcome.RecordID), outcome.Outcome); err != nil {
			return err
		}
	}
	for _, target := range backup.Targets {
		target.UserID = localID(target.UserID)
		if err := replaceSetting(tx, targetSetting(target), strconv.FormatInt(target.ItemID, 10)); err != nil {
			return err
		}
	}
	for _, archive := range backup.LegacyTargetRecords {
		value, err := json.Marshal(archive.RecordIDs)
		if err != nil {
			return err
		}
		if err := replaceSetting(tx, accountSetting(legacyTargetRecordsKey, localID(archive.UserID)), string(value)); err != nil {
			return err
		}
	}
	for _, confirmation := range backup.StandardNoGuarantees {
		confirmation.UserID = localID(confirmation.UserID)
		if err := replaceSetting(tx, confirmation.SettingKey(), confirmation.SettingValue()); err != nil {
			return err
		}
	}
	for _, target := range backup.PullTargets {
		target.UserID = localID(target.UserID)
		if err := replaceSetting(tx, pullTargetSetting(target), strconv.FormatInt(target.ItemID, 10)); err != nil {
			return err
		}
	}
	return nil
}
