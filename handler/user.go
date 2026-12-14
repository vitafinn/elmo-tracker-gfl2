package handler

import (
	"ElmoBeacon/db"
	"errors"
)

// UserListEntry contains only the account selector's display fields.
type UserListEntry struct {
	ID       int64  `json:"id"`
	UID      string `json:"uid"`
	Server   string `json:"server"`
	Nickname string `json:"nickname"`
}

func (a *App) GetUserList() ([]UserListEntry, error) {
	readError := errors.New("could not read account list")
	rows, err := db.Engine.DB().DB.Query(`
		WITH nicknames AS (
			SELECT key, min(rowid) AS first_row FROM setting
			WHERE key GLOB 'accountNickname:*' GROUP BY key
		)
		SELECT u.id, CAST(u.uid AS TEXT), u.game_server, coalesce(s.value, '')
		FROM user AS u
		LEFT JOIN nicknames AS n ON n.key = 'accountNickname:' || u.id
		LEFT JOIN setting AS s ON s.rowid = n.first_row
		ORDER BY u.id`)
	if err != nil {
		return nil, readError
	}
	defer rows.Close()

	users := []UserListEntry{}
	for rows.Next() {
		var user UserListEntry
		if err := rows.Scan(&user.ID, &user.UID, &user.Server, &user.Nickname); err != nil {
			return nil, readError
		}
		if !db.ValidNickname(user.Nickname) {
			user.Nickname = ""
		}
		users = append(users, user)
	}
	if rows.Err() != nil {
		return nil, readError
	}
	return users, nil
}
