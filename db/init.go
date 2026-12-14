package db

import (
	"ElmoBeacon/model"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/rs/zerolog/log"
	_ "modernc.org/sqlite"
	"xorm.io/xorm"
	"xorm.io/xorm/names"
)

const databaseName = "ElmoBeacon.db"

var Engine *xorm.Engine
var Location DatabaseLocation

type DatabaseLocation struct {
	Path       string `json:"path"`
	LegacyPath string `json:"legacyPath"`
	LegacyMode string `json:"legacyMode"`
}

func InitDB() {
	location, err := databaseLocation(os.Executable, os.Getwd)
	if err != nil {
		log.Panic().Err(err).Msg("Could not resolve database location")
	}
	engine, err := openDatabase(location.Path)
	if err != nil {
		log.Panic().Err(err).Msg("Could not open history database")
	}
	Engine, Location = engine, location
	if location.LegacyMode != "" {
		log.Warn().Str("path", location.Path).Str("legacyPath", location.LegacyPath).Str("mode", location.LegacyMode).Msg("Found a legacy database")
	}
}

func fileInfo(path string) (os.FileInfo, error) {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		// A dangling symbolic link must not be mistaken for an empty destination.
		if _, err := os.Lstat(path); os.IsNotExist(err) {
			return nil, nil
		}
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("database path is not a regular file: %s", path)
	}
	return info, nil
}

func databaseLocation(executable, workingDirectory func() (string, error)) (DatabaseLocation, error) {
	exe, err := executable()
	if err != nil {
		return DatabaseLocation{}, err
	}
	cwd, err := workingDirectory()
	if err != nil {
		return DatabaseLocation{}, err
	}
	preferred := filepath.Join(filepath.Dir(exe), databaseName)
	legacy := filepath.Join(cwd, databaseName)
	location := DatabaseLocation{Path: preferred}
	preferredInfo, err := fileInfo(preferred)
	if err != nil {
		return DatabaseLocation{}, err
	}
	if preferred == legacy {
		return location, nil
	}
	legacyInfo, err := fileInfo(legacy)
	if err != nil {
		return DatabaseLocation{}, err
	}
	if legacyInfo == nil || preferredInfo != nil && os.SameFile(preferredInfo, legacyInfo) {
		return location, nil
	}
	location.LegacyPath = legacy
	if preferredInfo == nil {
		// Open the legacy database in place, including any SQLite journal/WAL.
		location.Path, location.LegacyMode = legacy, "active"
	} else {
		location.LegacyMode = "separate"
	}
	return location, nil
}

func openDatabase(path string) (*xorm.Engine, error) {
	uriPath := filepath.ToSlash(path)
	// Keep Windows drive paths and UNC paths valid in SQLite file URIs.
	if filepath.VolumeName(path) != "" && !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath
	}
	dsn := url.URL{Scheme: "file", Path: uriPath, OmitHost: true, RawQuery: "_pragma=busy_timeout(2000)"}
	engine, err := xorm.NewEngine("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	engine.SetMapper(names.GonicMapper{})
	models := []any{new(model.User), new(model.Record), new(model.Setting)}
	finish, err := (HistoryStore{Engine: engine, Path: path}).beforeSchemaChange(models)
	if err != nil {
		engine.Close()
		return nil, err
	}
	defer finish()
	// Keep application and legacy indexes when XORM reconciles table columns.
	if _, err := engine.SyncWithOptions(xorm.SyncOptions{IgnoreDropIndices: true, IgnoreConstrains: true}, models...); err != nil {
		engine.Close()
		return nil, err
	}
	if _, err := engine.Exec(`CREATE INDEX IF NOT EXISTS IDX_record_user_pool_time_id ON record(user_id, pool_type, timestamp, id)`); err != nil {
		engine.Close()
		return nil, err
	}
	return engine, nil
}
