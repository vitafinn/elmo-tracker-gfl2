package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/service"
)

func (a *App) GetHistoryCheck(userID int64) (*service.HistoryCheck, error) {
	return service.GetHistoryCheck(db.Engine, userID)
}
