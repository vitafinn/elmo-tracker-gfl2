package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"errors"
	"strconv"

	"xorm.io/xorm"
)

// The generic preference bridge is only for navigation and language. Account
// labels, target changes and import receipts have dedicated validation paths.
func (a *App) SetSetting(key, value string) error {
	switch key {
	case "lang":
		switch value {
		case "en", "zh-CN", "zh-TW", "ja", "kr":
		default:
			return errors.New("unknown language")
		}
	case "lastUserId":
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id <= 0 || strconv.FormatInt(id, 10) != value {
			return errors.New("invalid local account")
		}
	default:
		return errors.New("unknown preference")
	}
	return writeSetting(key, value)
}

func writeSetting(key, value string) error {
	_, err := db.Engine.Transaction(func(tx *xorm.Session) (any, error) {
		setting := model.Setting{Key: key, Value: value}
		updated, err := tx.Where("key = ?", key).Cols("value").Update(&setting)
		if err != nil || updated != 0 {
			return nil, err
		}
		_, err = tx.Insert(&setting)
		return nil, err
	})
	if err != nil {
		return errors.New("could not save preference")
	}
	return nil
}

func (a *App) GetSetting(key string) (string, error) {
	if key != "lang" && key != "lastUserId" {
		return "", errors.New("unknown preference")
	}
	setting := model.Setting{Key: key}
	if _, err := db.Engine.Get(&setting); err != nil {
		return "", errors.New("could not read preference")
	}
	return setting.Value, nil
}
