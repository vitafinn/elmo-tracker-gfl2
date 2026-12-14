package db

import (
	"strconv"
	"strings"
)

const standardNoGuaranteePrefix = "standardNoGuarantee:"

type HistoryStandardNoGuarantee struct {
	UserID    int64  `json:"accountId,string"`
	RecordID  uint64 `json:"recordId,string"`
	BannerID  int64  `json:"bannerId,string"`
	Timestamp int64  `json:"timestamp"`
	TargetID  int64  `json:"targetId,string"`
}

func StandardNoGuaranteeSettingsPrefix(userID int64) string {
	return accountSetting(standardNoGuaranteePrefix, userID) + ":"
}

func (c HistoryStandardNoGuarantee) SettingKey() string {
	return StandardNoGuaranteeSettingsPrefix(c.UserID) + strconv.FormatUint(c.RecordID, 10)
}

func (c HistoryStandardNoGuarantee) SettingValue() string {
	return strconv.FormatInt(c.BannerID, 10) + ":" + strconv.FormatInt(c.Timestamp, 10) + ":" + strconv.FormatInt(c.TargetID, 10)
}

func ParseStandardNoGuarantee(userID int64, recordID uint64, value string) (HistoryStandardNoGuarantee, bool) {
	parts := strings.Split(value, ":")
	if len(parts) != 3 {
		return HistoryStandardNoGuarantee{}, false
	}
	banner, bannerErr := strconv.ParseInt(parts[0], 10, 64)
	at, timeErr := strconv.ParseInt(parts[1], 10, 64)
	target, targetErr := strconv.ParseInt(parts[2], 10, 64)
	c := HistoryStandardNoGuarantee{UserID: userID, RecordID: recordID, BannerID: banner, Timestamp: at, TargetID: target}
	return c, bannerErr == nil && timeErr == nil && targetErr == nil && banner > 0 && at > 0 && target > 0 && c.SettingValue() == value
}

func (c HistoryStandardNoGuarantee) Matches(bannerID, timestamp, targetID int64) bool {
	return c.TargetID > 0 && c.BannerID == bannerID && c.Timestamp == timestamp && c.TargetID == targetID
}

func validateStandardNoGuarantees(confirmations []HistoryStandardNoGuarantee, pulls []HistoryPull, targets []HistoryPullTarget) error {
	if len(confirmations) == 0 {
		return nil
	}
	// The backup has already checked every target against a unique eligible pull.
	eligible := make(map[outcomeKey]int64, len(targets))
	for _, target := range targets {
		eligible[outcomeKey{target.UserID, target.RecordID}] = target.ItemID
	}
	byPull := make(map[outcomeKey]HistoryStandardNoGuarantee, len(confirmations))
	for _, c := range confirmations {
		key := outcomeKey{c.UserID, c.RecordID}
		if c.TargetID <= 0 || eligible[key] != c.TargetID || byPull[key].RecordID != 0 {
			return ErrInvalidBackup
		}
		byPull[key] = c
	}
	for _, pull := range pulls {
		key := outcomeKey{pull.UserID, pull.ID}
		if c, exists := byPull[key]; exists && pull.PoolType == 1 && c.Matches(pull.PoolID, pull.Timestamp, pull.ItemID) {
			delete(byPull, key)
		}
	}
	if len(byPull) != 0 {
		return ErrInvalidBackup
	}
	return nil
}

func readStandardNoGuarantees(pulls []HistoryPull, accounts []HistoryAccount, settings map[string]string) []HistoryStandardNoGuarantee {
	var eligible map[outcomeKey]bool
	for key := range settings {
		if strings.HasPrefix(key, standardNoGuaranteePrefix) {
			eligible = uniqueReviewableBackupPulls(pulls, accounts)
			break
		}
	}
	if len(eligible) == 0 {
		return nil
	}
	var confirmations []HistoryStandardNoGuarantee
	for _, pull := range pulls {
		if pull.PoolType != 1 || !eligible[outcomeKey{pull.UserID, pull.ID}] {
			continue
		}
		ref := HistoryStandardNoGuarantee{UserID: pull.UserID, RecordID: pull.ID}
		c, ok := ParseStandardNoGuarantee(pull.UserID, pull.ID, settings[ref.SettingKey()])
		target := settings[PullTargetSettingsPrefix(pull.UserID)+strconv.FormatUint(pull.ID, 10)]
		if ok && target == strconv.FormatInt(c.TargetID, 10) && c.Matches(pull.PoolID, pull.Timestamp, pull.ItemID) {
			confirmations = append(confirmations, c)
		}
	}
	return confirmations
}
