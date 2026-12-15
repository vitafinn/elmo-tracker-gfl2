package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/service"
	"cmp"
	"errors"
	"slices"
	"sort"
	"strconv"
	"time"

	"xorm.io/builder"
	"xorm.io/xorm"
)

type HistoryFilter struct {
	PoolType       int64  `json:"poolType"`
	AcrossPools    bool   `json:"acrossPools"`
	Banner         string `json:"banner"`
	Query          string `json:"query"`
	StartInclusive int64  `json:"startInclusive"`
	EndExclusive   int64  `json:"endExclusive"`
	Rank           int    `json:"rank"` // 0: any, -1: unknown
	Outcome        string `json:"outcome"`
	ItemID         int64  `json:"itemId"`
	BoxTier        int    `json:"boxTier"`
	PageSize       int    `json:"pageSize"`
}

type HistoryPull struct {
	RecordedPull
	PoolType       int64  `json:"poolType"`
	Outcome        string `json:"outcome"`
	TargetName     string `json:"targetName"`
	TargetID       int64  `json:"targetId"`
	OutfitCategory string `json:"outfitCategory,omitempty"`
}

type HistoryBanner struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type HistoryCoverage struct {
	Saved       int   `json:"saved"`
	Undated     int   `json:"undated"`
	UnknownRank int   `json:"unknownRank"`
	First       int64 `json:"first"`
	Last        int64 `json:"last"`
}

type HistoryPage struct {
	Records  []HistoryPull   `json:"records"`
	Banners  []HistoryBanner `json:"banners"`
	Coverage HistoryCoverage `json:"coverage"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
}

type historyMetadata struct {
	pullMetadata
	outfits     map[int64]service.OutfitPoolInfo
	annotations map[string]string
	now         int64
	standard    map[model.Record]pullTargetResult
	changes     map[int64]map[int64][]BannerTargetChange
	overlay     pullTargetOverlay
}

func (a *App) GetFilteredHistory(userID int64, filter HistoryFilter, page int) (HistoryPage, error) {
	return a.filteredHistory(userID, filter, max(page, 1))
}

func historyPageNumber(total, requested, pageSize int) int {
	return min(max(requested, 1), max(1, (total+pageSize-1)/pageSize))
}

func (f HistoryFilter) valid() bool {
	switch f.PageSize {
	case 0, 25, 50, 100, 200:
	default:
		return false
	}
	if f.Banner != "" {
		id, err := strconv.ParseInt(f.Banner, 10, 64)
		if err != nil || strconv.FormatInt(id, 10) != f.Banner {
			return false
		}
	}
	if (f.StartInclusive != 0 && !validPullTimestamp(f.StartInclusive)) ||
		f.EndExclusive < 0 || f.EndExclusive > mysteryBoxTimestampLimit ||
		(f.EndExclusive != 0 && f.EndExclusive <= f.StartInclusive) {
		return false
	}
	switch f.Outcome {
	case "", "featured", "offBanner", "win", "loss", "initial", "guaranteed", "unknown", "unselected", beforeSelectorOutcome:
	default:
		return false
	}
	return (f.Rank == -1 || f.Rank == 0 || f.Rank >= 2 && f.Rank <= 5) &&
		(f.BoxTier == 0 || f.BoxTier == 5) && f.ItemID >= 0
}

// A page of zero is used by export to select the complete matching snapshot.
func (a *App) filteredHistory(userID int64, filter HistoryFilter, page int) (HistoryPage, error) {
	if userID <= 0 || !filter.valid() {
		return HistoryPage{}, errors.New("invalid history filters")
	}
	user, pullMeta, err := a.loadPullMetadata(userID)
	if err != nil {
		return HistoryPage{}, errors.New("could not load account history")
	}
	metadata := historyMetadata{pullMetadata: pullMeta, now: time.Now().Unix()}
	if filter.AcrossPools || filter.PoolType == 9 || filter.PoolType == 10 {
		// A missing optional outfit table leaves the reward categories unknown.
		metadata.outfits, _ = service.GetOutfitPoolMap(user.GameDataDir, user.GameServer)
	}
	apiType := service.APIPoolType(filter.PoolType)
	tx := db.Engine.NewSession()
	defer tx.Close()
	if err := tx.Begin(); err != nil {
		return HistoryPage{}, errors.New("could not open history snapshot")
	}
	defer tx.Rollback()
	if filter.AcrossPools || selectorType(apiType) {
		metadata.annotations, err = readSelectorAnnotations(tx, userID)
		if err != nil {
			return HistoryPage{}, errors.New("could not read selector outcomes")
		}
	}
	result, err := queryHistory(tx, userID, filter, page, metadata)
	if err != nil || tx.Commit() != nil {
		return HistoryPage{}, errors.New("could not read account history")
	}
	return result, nil
}

func queryHistory(tx *xorm.Session, userID int64, filter HistoryFilter, page int, metadata historyMetadata) (HistoryPage, error) {
	pageSize := filter.PageSize
	if pageSize == 0 {
		pageSize = recordedPullPageSize
	}
	result := HistoryPage{Records: []HistoryPull{}, Banners: []HistoryBanner{}, PageSize: pageSize}
	var scope builder.Cond = builder.Eq{"user_id": userID}
	if !filter.AcrossPools {
		var err error
		scope, err = recordedPullFilter(tx, userID, filter.PoolType, false, 0, 0, "", metadata.pullMetadata, nil)
		if err != nil {
			return result, err
		}
	}
	if page != 0 {
		if err := result.loadCoverage(tx, scope, filter.Banner, metadata.pullMetadata); err != nil {
			return result, err
		}
	}
	var selected builder.Cond = scope
	if filter.Banner != "" {
		bannerID, _ := strconv.ParseInt(filter.Banner, 10, 64)
		selected = selected.And(builder.Eq{"pool_id": bannerID})
	}
	matched := selected
	if filter.StartInclusive != 0 || filter.EndExclusive != 0 {
		matched = matched.And(builder.Gte{"timestamp": max(filter.StartInclusive, 1)}, builder.Lt{"timestamp": mysteryBoxTimestampLimit})
		if filter.EndExclusive != 0 {
			matched = matched.And(builder.Lt{"timestamp": filter.EndExclusive})
		}
	}
	if filter.ItemID != 0 {
		matched = matched.And(builder.Eq{"item_id": filter.ItemID})
	}
	if filter.BoxTier != 0 {
		matched = matched.And(recordedBoxTierFilter(filter.BoxTier, metadata.pullMetadata))
	}
	var err error
	matched, err = recordedRewardFilter(tx, matched, false, normalizePullQuery(filter.Query), metadata.pullMetadata)
	if err != nil {
		return result, err
	}
	var outcomes map[model.Record]string
	selectorScope := filter.AcrossPools || selectorType(service.APIPoolType(filter.PoolType))
	loadTargets := func(standard, selector bool) error {
		if !standard && !selector {
			return nil
		}
		metadata.overlay, err = loadPullTargetOverlay(tx, userID, false)
		if err != nil {
			return err
		}
		if standard {
			metadata.standard, err = metadata.loadStandardTargetResults(tx, selected, userID, metadata.now, metadata.overlay)
			if err != nil {
				return err
			}
		}
		if selector {
			metadata.changes = make(map[int64]map[int64][]BannerTargetChange)
			poolTypes := []int64{filter.PoolType}
			if filter.AcrossPools {
				poolTypes = []int64{6, 7, service.ReunionDolls, service.ReunionWeapons}
			}
			for _, poolType := range poolTypes {
				metadata.changes[poolType], err = metadata.bannerTargetChanges(tx, userID, poolType, metadata.now)
				if err != nil {
					return err
				}
			}
		}
		return nil
	}
	if page != 0 && filter.Rank == 0 && filter.Outcome == "" {
		// Common browsing and name/date filters keep the indexed SQL LIMIT/OFFSET path.
		var records []model.Record
		records, result.Total, result.Page, err = recordedPullBatch(tx, matched, page, result.PageSize)
		if err != nil {
			return result, err
		}
		var selectorNeeded []model.Record
		var standardNeeded bool
		for _, record := range records {
			if metadata.recordedRank(record) != 5 {
				continue
			}
			if selectorType(record.PoolType) {
				selectorNeeded = append(selectorNeeded, record)
			}
			standardNeeded = standardNeeded || record.PoolType == 1 && selectableBanner(1, record.PoolId, metadata.pools)
		}
		if len(selectorNeeded) != 0 {
			outcomes, err = metadata.selectorOutcomes(tx, selected, selectorNeeded)
			if err != nil {
				return result, err
			}
		}
		if err := loadTargets(standardNeeded, len(selectorNeeded) != 0); err != nil {
			return result, err
		}
		for _, record := range records {
			result.Records = append(result.Records, metadata.historyPull(record, outcomes))
		}
		return result, nil
	}

	// Read each relevant banner's evidence ahead of date, reward and rank filters.
	if filter.Rank == 0 || filter.Rank == 5 {
		if selectorScope {
			outcomes, err = metadata.selectorOutcomes(tx, selected, nil)
			if err != nil {
				return result, err
			}
		}
		if err := loadTargets(filter.AcrossPools || filter.PoolType == 1, selectorScope); err != nil {
			return result, err
		}
	}
	err = result.scanMatches(tx, matched, filter, page, metadata, outcomes)
	return result, err
}

func selectorType(poolType int64) bool { return poolType == 6 || poolType == 7 }

func (m historyMetadata) selectorOutcomes(tx *xorm.Session, scope builder.Cond, needed []model.Record) (map[model.Record]string, error) {
	outcomes := make(map[model.Record]string)
	state := map[int64]selectorGuarantees{6: {}, 7: {}}
	condition := scope.And(builder.In("pool_type", 6, 7))
	wanted := make(map[model.Record]bool)
	if len(needed) != 0 {
		var banners []int64
		var last int64
		for _, record := range needed {
			wanted[record] = true
			banners = append(banners, record.PoolId)
			last = max(last, record.Timestamp)
		}
		condition = condition.And(pullIDsFilter("pool_id", banners), builder.Lte{"timestamp": last})
	}
	rows, err := tx.Where(condition).Asc("timestamp", "id", "rowid").Rows(new(model.Record))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var record model.Record
		if err := rows.Scan(&record); err != nil {
			return nil, err
		}
		switch m.recordedRank(record) {
		case 5:
			outcome, _ := state[record.PoolType].observe(record.PoolId, annotationForPull(m.annotations, record.Id))
			if len(wanted) == 0 || wanted[record] {
				outcomes[record] = outcome
			}
		case 0:
			state[record.PoolType][record.PoolId] = "unknown"
		}
	}
	return outcomes, rows.Err()
}

func (m historyMetadata) outcome(record model.Record, rank int, outcomes map[model.Record]string) string {
	if rank != 5 {
		return ""
	}
	if beforeStandardSelector(m.gameServer, record.PoolType, record.Timestamp) {
		return beforeSelectorOutcome
	}
	if record.PoolType == 1 {
		// Keep missing Standard banner metadata visible in the Unknown filter,
		// matching the overview without inventing a target or a chance result.
		if outcome := m.standard[record].outcome; outcome != "" {
			return outcome
		}
		return "unknown"
	}
	if selectorType(record.PoolType) {
		return outcomes[record]
	}
	if record.PoolType != 3 && record.PoolType != 4 {
		return ""
	}
	return limitedOutcome(record, m.bannerForPull(record), m.now)
}

func (m historyMetadata) historyPull(record model.Record, outcomes map[model.Record]string) HistoryPull {
	names := itemSearchNames(record.ItemId, m.items, m.languages)
	pull := m.recordedPull(record, names)
	row := HistoryPull{
		RecordedPull: pull, PoolType: service.DisplayPoolType(record.PoolType, record.PoolId, m.pools),
		Outcome: m.outcome(record, pull.Rank, outcomes), TargetID: unknownBannerTarget,
	}
	if pull.Rank == 5 {
		if result, found := m.standard[record]; found {
			row.TargetID = result.targetID
		} else if selectorType(record.PoolType) {
			changes := m.changes[row.PoolType][record.PoolId]
			datedTarget := int64(unknownBannerTarget)
			next := sort.Search(len(changes), func(i int) bool { return changes[i].Effective > record.Timestamp })
			if next > 0 {
				datedTarget = changes[next-1].TargetID
			}
			row.TargetID = m.targetForPull(record, m.now, datedTarget, m.overlay).targetID
		}
		if row.TargetID > 0 {
			row.TargetName = m.targetRewardName(row.TargetID)
		}
	}
	if record.PoolType == 9 || record.PoolType == 10 {
		row.OutfitCategory = m.outfits[record.PoolId].Rewards[record.ItemId]
		if row.OutfitCategory == "" {
			row.OutfitCategory = "unknown"
		}
	}
	return row
}

func (p *HistoryPage) scanMatches(tx *xorm.Session, condition builder.Cond, filter HistoryFilter, page int, metadata historyMetadata, outcomes map[model.Record]string) error {
	rows, err := tx.Where(condition).Desc("timestamp", "id", "rowid").Rows(new(model.Record))
	if err != nil {
		return err
	}
	defer rows.Close()
	var lastPage []model.Record
	for rows.Next() {
		var record model.Record
		if err := rows.Scan(&record); err != nil {
			return err
		}
		rank := metadata.recordedRank(record)
		if filter.Rank != 0 && filter.Rank != rank && !(filter.Rank == -1 && rank == 0 && record.PoolType != 9 && record.PoolType != 10) {
			continue
		}
		if filter.Outcome != "" && filter.Outcome != metadata.outcome(record, rank, outcomes) {
			continue
		}
		rowPage := p.Total/p.PageSize + 1
		if page == 0 || rowPage == page {
			p.Records = append(p.Records, metadata.historyPull(record, outcomes))
		}
		if rowPage < page {
			if p.Total%p.PageSize == 0 {
				lastPage = lastPage[:0]
			}
			lastPage = append(lastPage, record)
		}
		p.Total++
	}
	p.Page = historyPageNumber(p.Total, page, p.PageSize)
	if page > p.Page {
		for _, record := range lastPage {
			p.Records = append(p.Records, metadata.historyPull(record, outcomes))
		}
	}
	return rows.Err()
}

func (p *HistoryPage) loadCoverage(tx *xorm.Session, scope builder.Cond, selectedBanner string, metadata pullMetadata) error {
	var groups []struct {
		model.Record `xorm:"extends"`
		Saved        int
		Dated        int
		First        int64
		Last         int64
	}
	const dates = "CASE WHEN timestamp > 0 AND timestamp < 253402300800 THEN timestamp END"
	columns := "pool_type, pool_id, item_id, COUNT(*) AS saved, COUNT(" + dates + ") AS dated, COALESCE(MIN(" + dates + "), 0) AS first, COALESCE(MAX(" + dates + "), 0) AS last"
	if err := tx.Table(new(model.Record)).Where(scope).Select(columns).GroupBy("pool_type, pool_id, item_id").Find(&groups); err != nil {
		return err
	}
	banners := make(map[int64]string)
	for _, group := range groups {
		group.Timestamp = group.First
		name := metadata.bannerName(metadata.recordedBanner(group.Record))
		last := group.Record
		last.Timestamp = group.Last
		// A filter keyed by ID may cover two rotations. Use the ID alone
		// when a single name would describe only part of the result.
		if previous, exists := banners[group.PoolId]; (exists && previous != name) || (group.First != group.Last && metadata.bannerName(metadata.recordedBanner(last)) != name) {
			name = ""
		}
		banners[group.PoolId] = name
		if selectedBanner != "" && selectedBanner != strconv.FormatInt(group.PoolId, 10) {
			continue
		}
		p.Coverage.Saved += group.Saved
		p.Coverage.Undated += group.Saved - group.Dated
		if group.PoolType != 9 && group.PoolType != 10 && metadata.recordedRank(group.Record) == 0 {
			p.Coverage.UnknownRank += group.Saved
		}
		if group.First > 0 && (p.Coverage.First == 0 || group.First < p.Coverage.First) {
			p.Coverage.First = group.First
		}
		p.Coverage.Last = max(p.Coverage.Last, group.Last)
	}
	for id, name := range banners {
		p.Banners = append(p.Banners, HistoryBanner{ID: id, Name: name})
	}
	slices.SortFunc(p.Banners, func(a, b HistoryBanner) int {
		if order := cmp.Compare(a.Name, b.Name); order != 0 {
			return order
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return nil
}
