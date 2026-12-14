package db

import (
	"ElmoBeacon/model"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"strconv"
	"strings"
	"time"

	"xorm.io/xorm"
)

const (
	pullTargetPrefix        = "pullTarget:"
	legacyTargetRecordsKey  = "bannerTargetRecords:"
	StandardSelectorUSStart = 1738627200 // 2025-02-04 00:00 UTC
)

var errLegacyTargetRecords = errors.New("invalid archived banner target record IDs")

// An archive with no IDs still disables dated fallback for future pulls.
type HistoryLegacyTargetRecords struct {
	UserID    int64    `json:"accountId,string"`
	RecordIDs []string `json:"recordIds"`
}

// ArchiveLegacyBannerTargets runs just before the first new pull is written in
// the import transaction. Pull IDs derive from pull time, so a timestamp or ID
// watermark would also admit later backfills.
func ArchiveLegacyBannerTargets(tx *xorm.Session, userID int64) error {
	key := accountSetting(legacyTargetRecordsKey, userID)
	pending, err := tx.Where("key GLOB ? AND NOT EXISTS (SELECT 1 FROM setting WHERE key = ?)", accountSetting(targetPrefix, userID)+":*", key).Exist(new(model.Setting))
	if err != nil || !pending {
		return err
	}
	var pulls []model.Record
	if err := tx.Where("user_id = ? AND pool_type IN (1, 6, 7)", userID).Distinct("id").Asc("id").Find(&pulls); err != nil {
		return err
	}
	ids := make([]string, 0, len(pulls))
	for _, pull := range pulls {
		ids = append(ids, strconv.FormatUint(pull.Id, 10))
	}
	value, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	_, err = tx.Insert(&model.Setting{Key: key, Value: string(value)})
	return err
}

// ReadLegacyBannerTargetRecords returns nil for history that has not yet had
// its first new import. An empty set allows no dated fallback.
func ReadLegacyBannerTargetRecords(tx *xorm.Session, userID int64) (map[uint64]bool, error) {
	var settings []model.Setting
	if err := tx.Where("key = ?", accountSetting(legacyTargetRecordsKey, userID)).Find(&settings); err != nil {
		return nil, err
	}
	if len(settings) == 0 {
		return nil, nil
	}
	if len(settings) != 1 {
		return nil, errLegacyTargetRecords
	}
	ids, err := decodeLegacyTargetRecords(settings[0].Value)
	if err != nil {
		return nil, err
	}
	return legacyTargetRecordSet(ids)
}

func decodeLegacyTargetRecords(value string) ([]string, error) {
	var ids []string
	if err := json.Unmarshal([]byte(value), &ids); err != nil || ids == nil {
		return nil, errLegacyTargetRecords
	}
	return ids, nil
}

func legacyTargetRecordSet(ids []string) (map[uint64]bool, error) {
	result := make(map[uint64]bool, len(ids))
	for _, text := range ids {
		// Legacy rows can have a zero ID and still carry dated evidence.
		id, valid := ParsePullTargetRecordID(text)
		if (!valid && text != "0") || result[id] {
			return nil, errLegacyTargetRecords
		}
		result[id] = true
	}
	return result, nil
}

func validateLegacyTargetRecords(archives []HistoryLegacyTargetRecords, accounts map[int64]bool, pulls []HistoryPull) error {
	if len(archives) == 0 {
		return nil
	}
	remaining := make(map[int64]map[uint64]bool, len(archives))
	for _, archive := range archives {
		if !accounts[archive.UserID] || archive.RecordIDs == nil || remaining[archive.UserID] != nil {
			return ErrInvalidBackup
		}
		ids, err := legacyTargetRecordSet(archive.RecordIDs)
		if err != nil {
			return ErrInvalidBackup
		}
		remaining[archive.UserID] = ids
	}
	for _, pull := range pulls {
		if pull.PoolType == 1 || pull.PoolType == 6 || pull.PoolType == 7 {
			delete(remaining[pull.UserID], pull.ID)
		}
	}
	for _, ids := range remaining {
		if len(ids) != 0 {
			return ErrInvalidBackup
		}
	}
	return nil
}

func readLegacyTargetRecords(accounts []HistoryAccount, settings map[string]string) ([]HistoryLegacyTargetRecords, error) {
	var archives []HistoryLegacyTargetRecords
	for _, account := range accounts {
		value, exists := settings[accountSetting(legacyTargetRecordsKey, account.ID)]
		if !exists {
			continue
		}
		ids, err := decodeLegacyTargetRecords(value)
		if err != nil {
			return nil, err
		}
		archives = append(archives, HistoryLegacyTargetRecords{UserID: account.ID, RecordIDs: ids})
	}
	return archives, nil
}

type HistoryPullTarget struct {
	UserID   int64  `json:"accountId,string"`
	RecordID uint64 `json:"recordId,string"`
	ItemID   int64  `json:"itemId,string"`
}

func ValidHistoryIdentity(uid uint64, server string) bool {
	return uid > 0 && uid <= math.MaxInt64 && validServer(server)
}

func PullTargetSettingsPrefix(userID int64) string {
	return accountSetting(pullTargetPrefix, userID) + ":"
}

func ParsePullTargetRecordID(text string) (uint64, bool) {
	id, err := strconv.ParseUint(text, 10, 64)
	return id, err == nil && id > 0 && id <= math.MaxInt64 && strconv.FormatUint(id, 10) == text
}

func pullTargetSetting(target HistoryPullTarget) string {
	return PullTargetSettingsPrefix(target.UserID) + strconv.FormatUint(target.RecordID, 10)
}

// Backups carry no client metadata. Validate the reference and known temporal
// constraints here and recheck rarity and the roster when reading the overlay.
func reviewableBackupPull(pull HistoryPull, server string, now int64) bool {
	return pull.ID > 0 && pull.PoolID > 0 && pull.ItemID > 0 && pull.Timestamp > 0 && pull.Timestamp <= now &&
		(pull.PoolType == 6 || pull.PoolType == 7 || pull.PoolType == 1 &&
			(server != "us" || pull.Timestamp >= StandardSelectorUSStart))
}

func uniqueReviewableBackupPulls(pulls []HistoryPull, accounts []HistoryAccount) map[outcomeKey]bool {
	servers := make(map[int64]string, len(accounts))
	for _, account := range accounts {
		servers[account.ID] = account.Server
	}
	now := time.Now().Unix()
	keys := make(map[outcomeKey]bool, len(pulls))
	for _, pull := range pulls {
		key := outcomeKey{pull.UserID, pull.ID}
		_, seen := keys[key]
		keys[key] = !seen && reviewableBackupPull(pull, servers[pull.UserID], now)
	}
	maps.DeleteFunc(keys, func(_ outcomeKey, eligible bool) bool { return !eligible })
	return keys
}

func readPullTargets(pulls []HistoryPull, accounts []HistoryAccount, settings map[string]string) []HistoryPullTarget {
	var targets []HistoryPullTarget
	var keys map[outcomeKey]bool
	for key := range settings {
		if strings.HasPrefix(key, pullTargetPrefix) {
			keys = uniqueReviewableBackupPulls(pulls, accounts)
			break
		}
	}
	if len(keys) == 0 {
		return nil
	}
	// Follow pull order to keep fingerprints stable.
	for _, pull := range pulls {
		if !keys[outcomeKey{pull.UserID, pull.ID}] {
			continue
		}
		target := HistoryPullTarget{UserID: pull.UserID, RecordID: pull.ID}
		value, exists := settings[pullTargetSetting(target)]
		if !exists {
			continue
		}
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id < -1 || strconv.FormatInt(id, 10) != value {
			id = -1
		}
		target.ItemID = id
		targets = append(targets, target)
	}
	return targets
}
