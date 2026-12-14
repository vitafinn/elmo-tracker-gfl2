package db

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// Detect additive schema changes from the same mapped models passed to Sync.
// Index maintenance and reopening an up-to-date database need no new backup.
func (store HistoryStore) needsSchemaBackup(models []any) (bool, error) {
	present, missing := false, false
	for _, model := range models {
		table, err := store.Engine.TableInfo(model)
		if err != nil {
			return false, err
		}
		rows, err := store.Engine.DB().DB.Query(`SELECT lower(name) FROM pragma_table_info(?)`, table.Name)
		if err != nil {
			return false, err
		}
		columns, err := collectRows(rows, func(row *sql.Rows, column *string) error { return row.Scan(column) })
		if err != nil {
			return false, err
		}
		found := make(map[string]bool, len(columns))
		for _, column := range columns {
			found[column] = true
		}
		present = present || len(columns) > 0
		for _, column := range table.Columns() {
			missing = missing || !found[strings.ToLower(column.Name)]
		}
	}
	return present && missing, nil
}

// Keep the cross-process history lock until the migration has finished. Use
// the normal, allowlisted JSON format so legacy private fields stay local.
func (store HistoryStore) beforeSchemaChange(models []any) (func(), error) {
	needed, err := store.needsSchemaBackup(models)
	if err != nil || !needed {
		return func() {}, err
	}
	release, err := lockHistory(store.Path)
	if err != nil {
		return nil, err
	}
	path, keep, err := store.saveMigrationHistory()
	if err != nil {
		release()
		return nil, fmt.Errorf("could not preserve history before updating the database: %w", err)
	}
	return func() {
		if path != "" {
			store.rotateAutomatic(path, keep)
		}
		release()
	}, nil
}

func (store HistoryStore) saveMigrationHistory() (string, int, error) {
	tx, err := store.Engine.DB().DB.Begin()
	if err != nil {
		return "", 0, err
	}
	defer tx.Rollback()
	// Some older installations have no setting or record table. Supply empty
	// tables only inside a rolled-back transaction to reuse the backup reader.
	for _, query := range []string{
		`CREATE TABLE IF NOT EXISTS setting (key TEXT, value TEXT)`,
		`CREATE TABLE IF NOT EXISTS record (id INTEGER, user_id INTEGER, pool_type INTEGER, pool_id INTEGER, item_id INTEGER, timestamp INTEGER)`,
		`CREATE TABLE IF NOT EXISTS user (id INTEGER, uid INTEGER, game_server TEXT)`,
	} {
		if _, err = tx.Exec(query); err != nil {
			return "", 0, err
		}
	}
	var nonempty bool
	if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM user) OR EXISTS(SELECT 1 FROM record)`).Scan(&nonempty); err != nil || !nonempty {
		return "", 0, err
	}
	snapshot, err := readHistory(tx)
	if err != nil {
		return "", 0, err
	}
	if snapshot == nil || snapshot.validate() != nil {
		return "", 0, errors.New("the previous history cannot be backed up safely")
	}
	keep, err := readRetention(tx)
	if err != nil {
		return "", 0, err
	}
	path, err := store.safetyBackup(snapshot)
	return path, keep, err
}
