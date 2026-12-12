package service

import (
	"ElmoBeacon/model"
	"encoding/json"
	"fmt"

	"xorm.io/xorm"
)

// HistoryCheck describes the last successful history check for a local account.
type HistoryCheck struct {
	CheckedAt  int64 `json:"checkedAt"`
	AddedCount int   `json:"addedCount"`
}

func historyCheckKey(userID int64) string {
	return fmt.Sprintf("historyCheck:%d", userID)
}

func saveHistoryCheck(tx *xorm.Session, userID int64, check HistoryCheck) error {
	value, err := json.Marshal(check)
	if err != nil {
		return err
	}
	setting := model.Setting{Key: historyCheckKey(userID), Value: string(value)}
	// The legacy settings table has no unique key constraint. UPDATE takes the
	// SQLite writer lock even if no row matches, protecting the following INSERT.
	updated, err := tx.Where("key = ?", setting.Key).Cols("value").Update(&setting)
	if err != nil || updated != 0 {
		return err
	}
	_, err = tx.Insert(&setting)
	return err
}

func GetHistoryCheck(engine *xorm.Engine, userID int64) (*HistoryCheck, error) {
	if userID <= 0 {
		return nil, nil
	}
	setting := model.Setting{Key: historyCheckKey(userID)}
	found, err := engine.Get(&setting)
	if err != nil || !found {
		return nil, err
	}
	// Pointers distinguish a missing count from a successful check with zero pulls.
	var stored struct {
		CheckedAt  *int64 `json:"checkedAt"`
		AddedCount *int   `json:"addedCount"`
	}
	if json.Unmarshal([]byte(setting.Value), &stored) != nil ||
		stored.CheckedAt == nil || *stored.CheckedAt <= 0 || *stored.CheckedAt > 8_640_000_000_000 ||
		stored.AddedCount == nil || *stored.AddedCount < 0 || *stored.AddedCount > maxStagedPulls {
		return nil, nil
	}
	return &HistoryCheck{CheckedAt: *stored.CheckedAt, AddedCount: *stored.AddedCount}, nil
}
