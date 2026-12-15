package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/service"
	"cmp"
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"github.com/pkg/errors"
	"xorm.io/builder"
	"xorm.io/xorm"
)

const recordedPullPageSize = 50

type RecordedPull struct {
	ID         string `json:"id"`
	ItemID     int64  `json:"itemId"`
	Name       string `json:"name"`
	Rank       int    `json:"rank"`
	DropTier   int    `json:"dropTier,omitempty"`
	BannerID   int64  `json:"bannerId"`
	BannerName string `json:"bannerName"`
	Timestamp  int64  `json:"timestamp"`
}

type RecordedPullPage struct {
	Records  []RecordedPull `json:"records"`
	Total    int            `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
}

// GetRecordedPulls searches one display category and returns a newest-first page.
func (a *App) GetRecordedPulls(userID, poolType int64, query string, page int) (RecordedPullPage, error) {
	if poolType == 9 || poolType == 10 {
		return RecordedPullPage{}, errors.New("outfit categories use outfit history")
	}
	return a.getRecordedPulls(userID, poolType, false, 0, 0, query, page, nil)
}

// GetBannerRecordedPulls searches one Custom, Reunion, or starter banner.
func (a *App) GetBannerRecordedPulls(userID, poolType, bannerID int64, query string, page int) (RecordedPullPage, error) {
	if bannerID <= 0 {
		return RecordedPullPage{}, errors.New("banner ID must be positive")
	}
	switch poolType {
	case 5, 6, 7, service.Exclusive, service.ReunionDolls, service.ReunionWeapons:
		return a.getRecordedPulls(userID, poolType, false, 0, 0, query, page, builder.Eq{"pool_id": bannerID})
	default:
		return RecordedPullPage{}, errors.New("banner pull history requires a Custom, Reunion, or starter category")
	}
}

// GetMysteryBoxPulls searches saved Mystery Box pulls with optional reward filters.
func (a *App) GetMysteryBoxPulls(userID int64, dollsOnly bool, itemID int64, boxTier int, query string, page int) (RecordedPullPage, error) {
	if boxTier != 0 && boxTier != 5 {
		return RecordedPullPage{}, errors.New("Mystery Box tier must be 0 or 5")
	}
	return a.getRecordedPulls(userID, mysteryBoxPoolType, dollsOnly, itemID, boxTier, query, page, nil)
}

// GetMysteryBoxPullsInRange searches only dated pulls within the selected period.
func (a *App) GetMysteryBoxPullsInRange(userID, itemID int64, boxTier int, startInclusive, endExclusive int64, query string, page int) (RecordedPullPage, error) {
	dateFilter, err := mysteryBoxDateFilter(startInclusive, endExclusive)
	if err != nil {
		return RecordedPullPage{}, err
	}
	if boxTier != 0 && boxTier != 5 {
		return RecordedPullPage{}, errors.New("Mystery Box tier must be 0 or 5")
	}
	return a.getRecordedPulls(userID, mysteryBoxPoolType, false, itemID, boxTier, query, page, dateFilter)
}

func (a *App) getRecordedPulls(userID, poolType int64, dollsOnly bool, itemID int64, boxTier int, query string, page int, extraFilter builder.Cond) (RecordedPullPage, error) {
	_, metadata, err := a.loadPullMetadata(userID)
	if err != nil {
		return RecordedPullPage{}, err
	}
	tx := db.Engine.NewSession()
	defer tx.Close()
	if err := tx.Begin(); err != nil {
		return RecordedPullPage{}, errors.Wrap(err, "open recorded pulls snapshot")
	}
	defer tx.Rollback()

	filter, err := recordedPullFilter(tx, userID, poolType, dollsOnly, itemID, boxTier, normalizePullQuery(query), metadata, extraFilter)
	if err != nil {
		return RecordedPullPage{}, err
	}
	records, total, page, err := recordedPullBatch(tx, filter, page, recordedPullPageSize)
	if err != nil {
		return RecordedPullPage{}, err
	}
	if err := tx.Commit(); err != nil {
		return RecordedPullPage{}, errors.Wrap(err, "close recorded pulls snapshot")
	}

	result := RecordedPullPage{Records: make([]RecordedPull, 0, len(records)), Total: total, Page: page, PageSize: recordedPullPageSize}
	for _, record := range records {
		names := itemSearchNames(record.ItemId, metadata.items, metadata.languages)
		result.Records = append(result.Records, metadata.recordedPull(record, names))
	}
	return result, nil
}

func recordedPullBatch(tx *xorm.Session, filter builder.Cond, requestedPage, pageSize int) ([]model.Record, int, int, error) {
	count, err := tx.Where(filter).Count(new(model.Record))
	if err != nil {
		return nil, 0, 0, errors.Wrap(err, "count recorded pulls")
	}
	total := int(count)
	page := historyPageNumber(total, requestedPage, pageSize)
	var records []model.Record
	if err := tx.Where(filter).Desc("timestamp", "id", "rowid").Limit(pageSize, (page-1)*pageSize).Find(&records); err != nil {
		return nil, 0, 0, errors.Wrap(err, "load recorded pull page")
	}
	return records, total, page, nil
}

func (metadata pullMetadata) recordedPull(record model.Record, names []string) RecordedPull {
	banner := metadata.recordedBanner(record)
	row := RecordedPull{
		ID: strconv.FormatUint(record.Id, 10), ItemID: record.ItemId,
		Name: pullRewardName(record.ItemId, names), BannerID: record.PoolId,
		BannerName: metadata.bannerName(banner), Timestamp: record.Timestamp,
	}
	row.Rank = metadata.recordedRank(record)
	if record.PoolType == mysteryBoxPoolType {
		row.DropTier = banner.BoxTiers[record.ItemId]
	}
	return row
}

func (metadata pullMetadata) recordedRank(record model.Record) int {
	item := metadata.items[record.ItemId]
	switch record.PoolType {
	case mysteryBoxPoolType:
		return itemGrade(item)
	case 9, 10:
		// Outfit access categories are independent of regular pull rarity.
		return 0
	default:
		return resolvePullRank(record.ItemId, item, metadata.ranks, metadata.recordedBanner(record).UpItem)
	}
}

func recordedPullFilter(tx *xorm.Session, userID, poolType int64, dollsOnly bool, itemID int64, boxTier int, query string, metadata pullMetadata, extraFilter builder.Cond) (builder.Cond, error) {
	apiType := service.APIPoolType(poolType)
	var filter builder.Cond = builder.Eq{"user_id": userID, "pool_type": apiType}
	if extraFilter != nil {
		filter = filter.And(extraFilter)
	}
	switch poolType {
	case service.Exclusive:
		filter = filter.And(builder.Eq{"pool_id": service.ExclusiveBannerID})
	case 5:
		filter = filter.And(builder.Or(builder.Neq{"pool_id": service.ExclusiveBannerID}, builder.IsNull{"pool_id"}))
	case 6, 7, service.ReunionDolls, service.ReunionWeapons:
		var banners []model.Record
		if err := tx.Where(filter).Distinct("pool_id").Find(&banners); err != nil {
			return nil, errors.Wrap(err, "find recorded banners")
		}
		ids := make([]int64, 0, len(banners))
		for _, banner := range banners {
			if service.DisplayPoolType(apiType, banner.PoolId, metadata.pools) == poolType {
				ids = append(ids, banner.PoolId)
			}
		}
		filter = filter.And(pullIDsFilter("pool_id", ids))
	}
	if boxTier != 0 {
		filter = filter.And(recordedBoxTierFilter(boxTier, metadata))
	}
	if itemID > 0 {
		filter = filter.And(builder.Eq{"item_id": itemID})
	}
	return recordedRewardFilter(tx, filter, dollsOnly, query, metadata)
}

func recordedBoxTierFilter(boxTier int, metadata pullMetadata) builder.Cond {
	var pairs [][2]int64
	for bannerID, banner := range metadata.pools {
		if banner.PoolType != mysteryBoxPoolType {
			continue
		}
		for rewardID, tier := range banner.BoxTiers {
			if tier == boxTier {
				pairs = append(pairs, [2]int64{bannerID, rewardID})
			}
		}
	}
	encoded, _ := json.Marshal(pairs)
	return builder.Eq{"pool_type": mysteryBoxPoolType}.And(builder.Expr(`(pool_id, item_id) IN (SELECT json_extract(value, '$[0]'), json_extract(value, '$[1]') FROM json_each(?))`, string(encoded)))
}

func recordedRewardFilter(tx *xorm.Session, filter builder.Cond, dollsOnly bool, query string, metadata pullMetadata) (builder.Cond, error) {
	if query == "" && !dollsOnly {
		return filter, nil
	}

	var items []model.Record
	if err := tx.Where(filter).Distinct("item_id").Find(&items); err != nil {
		return nil, errors.Wrap(err, "find recorded rewards")
	}
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		if dollsOnly && metadata.items[item.ItemId].GetType() != 10 {
			continue
		}
		if query == "" {
			ids = append(ids, item.ItemId)
			continue
		}
		names := itemSearchNames(item.ItemId, metadata.items, metadata.languages)
		if len(names) == 0 {
			names = append(names, pullRewardName(item.ItemId, names))
		}
		if strings.Contains(strconv.FormatInt(item.ItemId, 10), query) || slices.ContainsFunc(names, func(name string) bool {
			return strings.Contains(normalizePullQuery(name), query)
		}) {
			ids = append(ids, item.ItemId)
		}
	}
	return filter.And(pullIDsFilter("item_id", ids)), nil
}

// Pass the IDs as one parameter so broad searches do not depend on SQLite's
// bound-variable limit. The column is one of the fixed column names above.
func pullIDsFilter(column string, ids []int64) builder.Cond {
	if len(ids) == 0 {
		return builder.Expr("1 = 0")
	}
	encoded, _ := json.Marshal(ids)
	return builder.Expr(column+" IN (SELECT value FROM json_each(?))", string(encoded))
}

// GetItemHistory preserves sequence counts and annotations, and links a preceding
// loss with an explicit attribution status. Unfinished pity is excluded.
func (a *App) GetItemHistory(userID, itemID int64) ([]DisplayRecord, error) {
	var stored []model.Record
	if err := db.Engine.Distinct("pool_type").Where("user_id = ? AND item_id = ?", userID, itemID).Find(&stored); err != nil {
		return nil, err
	}
	types, err := a.GetPoolTypes(userID)
	if err != nil {
		return nil, err
	}
	result := []DisplayRecord{}
	for _, category := range types {
		if category == 9 || category == 10 {
			continue
		}
		if !slices.ContainsFunc(stored, func(record model.Record) bool { return record.PoolType == service.APIPoolType(category) }) {
			continue
		}
		info, err := a.GetPoolInfo(userID, category)
		if err != nil {
			return nil, err
		}
		chronological := slices.Clone(info.RecordList)
		slices.SortFunc(chronological, compareHistoryRecords)
		for _, record := range withAcquisitionCosts(chronological) {
			if record.ItemID == itemID {
				result = append(result, record)
			}
		}
	}
	slices.SortFunc(result, compareHistoryRecords)
	return result, nil
}

func compareHistoryRecords(a, b DisplayRecord) int {
	if order := cmp.Compare(a.Timestamp, b.Timestamp); order != 0 {
		return order
	}
	if order := cmp.Compare(len(a.ID), len(b.ID)); order != 0 {
		return order
	}
	return cmp.Compare(a.ID, b.ID)
}
