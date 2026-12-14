package service

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/request"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"xorm.io/xorm"
)

type SyncDiff struct {
	PoolType int64
	Count    int
}

type SyncResult struct {
	Server    string
	Uid       uint64
	DiffList  []SyncDiff
	committed [][]model.Record
}

// CommittedPulls returns the inserted rows from a reviewed import, grouped by
// the remote pools fetched. Each row uses its display category.
func (r *SyncResult) CommittedPulls() [][]model.Record {
	return r.committed
}

type ImportProgress struct {
	Stage    string
	PoolType int64
	Page     int
	Count    int
}

const (
	maxImportDuration     = 5 * time.Minute
	maxImportPagesPerPool = 1000
	maxStagedPulls        = 100000
	pullIDsPerSecond      = 1000
	insertBatchSize       = 100
)

// All imports share this guard, including calls from different App instances.
// Only the transaction holds it, so fetching cannot block another writer.
var importWriter = make(chan struct{}, 1)

var ErrImportAccountChanged = errors.New("reviewed import account changed")

type fetchImportPage func(ctx context.Context, next string, poolType int64) (request.GachaRecordListData, error)

type stagedPool struct {
	poolType int64
	pages    int
	records  []model.Record
}

func SyncRecords(gameUserInfo *GameUserInfo, callbacks ...func(ImportProgress)) (*SyncResult, error) {
	return SyncRecordsContext(context.Background(), gameUserInfo, callbacks...)
}

func SyncRecordsContext(ctx context.Context, gameUserInfo *GameUserInfo, callbacks ...func(ImportProgress)) (*SyncResult, error) {
	return syncRecordsContext(ctx, gameUserInfo, nil, callbacks...)
}

// SyncReviewedRecordsContext expects an existing local account ID, or zero to create a new one.
func SyncReviewedRecordsContext(ctx context.Context, gameUserInfo *GameUserInfo, expectedID int64, callbacks ...func(ImportProgress)) (*SyncResult, error) {
	return syncRecordsContext(ctx, gameUserInfo, &expectedID, callbacks...)
}

func syncRecordsContext(ctx context.Context, gameUserInfo *GameUserInfo, expectedID *int64, callbacks ...func(ImportProgress)) (*SyncResult, error) {
	if gameUserInfo.GameServer == GameServerCN {
		return nil, errors.New("the China client is not supported by Elmo Tracker")
	}
	ctx, cancel := context.WithTimeout(ctx, maxImportDuration)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dataDir := gameUserInfo.GameDataDir
	if dataDir == "" && expectedID != nil && *expectedID > 0 {
		var existing model.User
		found, err := db.Engine.Context(ctx).ID(*expectedID).Get(&existing)
		if err != nil {
			return nil, err
		}
		if !found || existing.Uid != gameUserInfo.Uid || existing.GameServer != string(gameUserInfo.GameServer) {
			return nil, ErrImportAccountChanged
		}
		dataDir = existing.GameDataDir
	}
	poolTypes, err := GetGachaPoolTypeList(dataDir, string(gameUserInfo.GameServer))
	if err != nil {
		return nil, errors.New("failed to get gacha pool types")
	}
	poolMap, _, _ := GetGachaPoolMap(dataDir, string(gameUserInfo.GameServer))
	client, err := request.NewHttpClient()
	if err != nil {
		return nil, errors.New("failed to initialize the history client")
	}
	defer client.CloseIdleConnections()
	fetch := func(ctx context.Context, next string, poolType int64) (request.GachaRecordListData, error) {
		return request.FetchGachaRecordList(ctx, client, gameUserInfo.GachaRecordUrl, gameUserInfo.GameAccessToken, next, poolType)
	}
	user := model.User{GameServer: string(gameUserInfo.GameServer), Uid: gameUserInfo.Uid, GameDataDir: gameUserInfo.GameDataDir}
	return syncAccountHistory(ctx, db.Engine, user, expectedID, poolTypes, poolMap, fetch, callbacks...)
}

func syncHistory(ctx context.Context, engine *xorm.Engine, user model.User, poolTypes []int64, poolMap map[int64]GachaPoolInfo, fetch fetchImportPage, callbacks ...func(ImportProgress)) (*SyncResult, error) {
	return syncAccountHistory(ctx, engine, user, nil, poolTypes, poolMap, fetch, callbacks...)
}

func syncAccountHistory(ctx context.Context, engine *xorm.Engine, user model.User, expectedID *int64, poolTypes []int64, poolMap map[int64]GachaPoolInfo, fetch fetchImportPage, callbacks ...func(ImportProgress)) (*SyncResult, error) {
	progress := func(stage string, pool int64, page, count int) {
		for _, callback := range callbacks {
			callback(ImportProgress{stage, pool, page, count})
		}
	}
	progress("syncStarted", 0, 0, 0)

	var savedUser model.User
	hasUser, err := engine.Context(ctx).Where("game_server = ? AND uid = ?", user.GameServer, user.Uid).Asc("id").Get(&savedUser)
	if err != nil {
		return nil, fmt.Errorf("failed to read import account: %w", err)
	}
	if expectedID != nil && *expectedID != savedUser.Id {
		return nil, ErrImportAccountChanged
	}
	staged := make([]stagedPool, 0, len(poolTypes))
	remaining := maxStagedPulls
	for _, poolType := range poolTypes {
		progress("poolStarted", poolType, 0, 0)
		var latest model.Record
		if hasUser {
			_, err = engine.Context(ctx).Where("user_id = ? AND pool_type = ?", savedUser.Id, poolType).Desc("timestamp").Get(&latest)
			if err != nil {
				return nil, fmt.Errorf("failed to read latest pull: %w", err)
			}
		}
		pool, err := stagePool(ctx, poolType, latest.Timestamp, remaining, fetch, progress)
		if err != nil {
			return nil, fmt.Errorf("pool %d: %w", poolType, err)
		}
		remaining -= len(pool.records)
		staged = append(staged, pool)
	}

	committed, err := commitHistory(ctx, engine, user, expectedID, staged)
	if err != nil {
		return nil, err
	}
	result := &SyncResult{Server: user.GameServer, Uid: user.Uid}
	for i, pool := range staged {
		counts := make(map[int64]int)
		for j := range committed[i] {
			record := &committed[i][j]
			category := DisplayPoolType(record.PoolType, record.PoolId, poolMap)
			counts[category]++
			if expectedID != nil {
				record.PoolType = category
			}
		}
		categories := make([]int64, 0, len(counts))
		for category := range counts {
			categories = append(categories, category)
		}
		slices.Sort(categories)
		for _, category := range categories {
			result.DiffList = append(result.DiffList, SyncDiff{PoolType: category, Count: counts[category]})
		}
		progress("poolFetched", pool.poolType, pool.pages, len(committed[i]))
	}
	if expectedID != nil {
		result.committed = committed
	}
	progress("syncDone", 0, 0, 0)
	return result, nil
}

func stagePool(ctx context.Context, poolType, cutoff int64, remaining int, fetch fetchImportPage, progress func(string, int64, int, int)) (stagedPool, error) {
	pool := stagedPool{poolType: poolType}
	seen := make(map[string]struct{})
	var next string
	previousTimestamp := int64(math.MaxInt64)
	for page := 1; page <= maxImportPagesPerPool; page++ {
		if err := ctx.Err(); err != nil {
			return stagedPool{}, err
		}
		data, err := fetch(ctx, next, poolType)
		if err != nil {
			return stagedPool{}, err
		}
		if data.Next != "" {
			if _, repeated := seen[data.Next]; repeated {
				return stagedPool{}, errors.New("history returned a repeated page cursor")
			}
			seen[data.Next] = struct{}{}
		}
		pool.pages = page
		progress("pageFetched", poolType, page, 0)
		for _, remote := range data.RecordList {
			timestamp := remote.GachaTimestamp
			if timestamp <= 0 || timestamp > (math.MaxInt64-(pullIDsPerSecond-1))/pullIDsPerSecond || timestamp > previousTimestamp {
				return stagedPool{}, errors.New("history returned invalid pull timestamps or ordering")
			}
			previousTimestamp = timestamp
			// Every page containing the newest saved second can contain more
			// occurrences of the same pull. Stop at the first strictly older row.
			if timestamp < cutoff {
				return pool, nil
			}
			if len(pool.records) == remaining {
				return stagedPool{}, errors.New("history exceeded the import pull limit")
			}
			pool.records = append(pool.records, model.Record{PoolType: poolType, PoolId: remote.PoolId, ItemId: remote.ItemId, Timestamp: timestamp})
		}
		if data.Next == "" {
			return pool, nil
		}
		next = data.Next
	}
	return stagedPool{}, errors.New("history exceeded the page limit")
}

func commitHistory(ctx context.Context, engine *xorm.Engine, user model.User, expectedID *int64, staged []stagedPool) ([][]model.Record, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case importWriter <- struct{}{}:
		defer func() { <-importWriter }()
	}

	tx := engine.NewSession().Context(ctx)
	defer tx.Close()
	if err := tx.Begin(); err != nil {
		return nil, fmt.Errorf("failed to start import transaction: %w", err)
	}
	defer tx.Rollback()

	// Look up the account and the overlap again under the writer guard.
	// Another import may have committed while these pages were fetched.
	var savedUser model.User
	hasUser, err := tx.Where("game_server = ? AND uid = ?", user.GameServer, user.Uid).Asc("id").Get(&savedUser)
	if err != nil {
		return nil, fmt.Errorf("failed to read import account: %w", err)
	}
	if expectedID != nil && *expectedID != savedUser.Id {
		return nil, ErrImportAccountChanged
	}
	if hasUser {
		user.Id = savedUser.Id
		if user.GameDataDir != "" && user.GameDataDir != savedUser.GameDataDir {
			if _, err := tx.ID(user.Id).Cols("game_data_dir").Update(&user); err != nil {
				return nil, fmt.Errorf("failed to update import account: %w", err)
			}
		}
	} else if _, err := tx.Insert(&user); err != nil {
		return nil, fmt.Errorf("failed to save import account: %w", err)
	}

	added := make([][]model.Record, len(staged))
	addedCount := 0
	for i, pool := range staged {
		if len(pool.records) == 0 {
			continue
		}
		added[i], err = insertPoolPulls(tx, user.Id, pool, addedCount == 0)
		if err != nil {
			return nil, fmt.Errorf("pool %d: %w", pool.poolType, err)
		}
		addedCount += len(added[i])
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := saveHistoryCheck(tx, user.Id, HistoryCheck{CheckedAt: time.Now().Unix(), AddedCount: addedCount}); err != nil {
		return nil, fmt.Errorf("failed to save history check: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit import: %w", err)
	}
	return added, nil
}

type pullKey struct {
	timestamp int64
	bannerID  int64
	itemID    int64
}

func keyForPull(record model.Record) pullKey {
	return pullKey{record.Timestamp, record.PoolId, record.ItemId}
}

func insertPoolPulls(tx *xorm.Session, userID int64, pool stagedPool, firstAddition bool) ([]model.Record, error) {
	newest := pool.records[0].Timestamp
	oldest := pool.records[len(pool.records)-1].Timestamp
	var saved []model.Record
	if err := tx.Where("user_id = ? AND pool_type = ? AND timestamp BETWEEN ? AND ?", userID, pool.poolType, oldest, newest).Find(&saved); err != nil {
		return nil, fmt.Errorf("failed to read saved pulls: %w", err)
	}
	occurrences := make(map[pullKey]int)
	lastLocalID := make(map[int64]uint64)
	for _, record := range saved {
		occurrences[keyForPull(record)]++
		base := uint64(record.Timestamp) * pullIDsPerSecond
		if record.Id >= base && record.Id < base+pullIDsPerSecond {
			lastLocalID[record.Timestamp] = max(lastLocalID[record.Timestamp], record.Id)
		}
	}

	var added []model.Record
	// Pages arrive newest first. Read them backwards both to preserve legacy
	// insertion order and to match saved occurrences against the oldest pulls
	// first when the upstream order is stable.
	for i := len(pool.records) - 1; i >= 0; i-- {
		record := pool.records[i]
		key := keyForPull(record)
		if occurrences[key] > 0 {
			occurrences[key]--
			continue
		}
		record.UserId = userID
		added = append(added, record)
	}
	if len(added) == 0 {
		return nil, nil
	}
	firstID := uint64(added[0].Timestamp) * pullIDsPerSecond
	lastID := uint64(added[len(added)-1].Timestamp)*pullIDsPerSecond + pullIDsPerSecond - 1
	var existing []model.Record
	if err := tx.Distinct("id").Where("id BETWEEN ? AND ?", firstID, lastID).Find(&existing); err != nil {
		return nil, fmt.Errorf("failed to read occupied pull IDs: %w", err)
	}
	used := make(map[uint64]struct{}, len(existing))
	for _, record := range existing {
		used[record.Id] = struct{}{}
	}
	for i := range added {
		record := &added[i]
		base := uint64(record.Timestamp) * pullIDsPerSecond
		id := max(base, lastLocalID[record.Timestamp]+1)
		for ; id < base+pullIDsPerSecond; id++ {
			if _, exists := used[id]; !exists {
				break
			}
		}
		if id == base+pullIDsPerSecond {
			return nil, errors.New("history exhausted pull IDs for one second")
		}
		record.Id = id
		lastLocalID[record.Timestamp] = id
	}
	if firstAddition {
		if err := db.ArchiveLegacyBannerTargets(tx, userID); err != nil {
			return nil, fmt.Errorf("failed to archive legacy banner targets: %w", err)
		}
	}
	for batch := range slices.Chunk(added, insertBatchSize) {
		count, err := tx.Insert(&batch)
		if err != nil {
			return nil, fmt.Errorf("failed to save new pulls: %w", err)
		}
		if count != int64(len(batch)) {
			return nil, errors.New("database saved an unexpected number of pulls")
		}
	}
	return added, nil
}
