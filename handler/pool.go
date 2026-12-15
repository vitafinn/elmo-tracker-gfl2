package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/pb"
	"ElmoBeacon/service"
	"cmp"
	"slices"
	"strconv"
	"time"

	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
)

type DisplayRecord struct {
	ID                string
	ItemID            int64
	ItemType          int64
	PoolType          int64
	BannerID          int64
	BannerName        string
	Outcome           string
	Annotation        string
	Name              string
	SearchNames       []string
	Icon              string
	Count             int64
	SequenceEstimated bool
	Timestamp         int64
	IsMissing         bool
	TargetKnown       bool
	AcquisitionCount  int64
	PreviousLoss      *AcquisitionLoss
	CostBasis         string
	bannerStart       int64
}

type PoolInfo struct {
	BannerPeriods       []BannerPeriod   `json:"bannerPeriods"`
	ActiveBanners       []BannerPeriod   `json:"activeBanners"`
	LatestPull          int64            `json:"latestPull"`
	Pity                PityOverview     `json:"pity"`
	Rank5Spent          float64          `json:"rank5Spent"`
	ExpiredPity         int64            `json:"expiredPity"`
	PendingPity         int64            `json:"pendingPity"`
	UnknownRankCount    int64            `json:"unknownRankCount"`
	TargetAttempts      int64            `json:"targetAttempts"`
	TargetWins          int64            `json:"targetWins"`
	UnknownOutcomes     int64            `json:"unknownOutcomes"`
	BeforeSelectorCount int64            `json:"beforeSelectorCount"`
	PityEstimated       bool             `json:"pityEstimated"`
	StarterUncertain    bool             `json:"starterUncertain"`
	StoredCount         int64            `json:"storedCount"`
	RecordList          []DisplayRecord  `json:"recordList"`
	TotalCount          int64            `json:"totalCount"`
	Rank5Count          int64            `json:"rank5Count"`
	Rank4Count          int64            `json:"rank4Count"`
	Rank3Count          int64            `json:"rank3Count"`
	Rank2Count          int64            `json:"rank2Count"`
	Rank5Rate           float64          `json:"rank5Rate"`
	Rank4Rate           float64          `json:"rank4Rate"`
	Rank3Rate           float64          `json:"rank3Rate"`
	Rank2Rate           float64          `json:"rank2Rate"`
	Rank5Avg            float64          `json:"rank5Avg"`
	Rank5UpAvg          float64          `json:"rank5UpAvg"`
	MissingCount        int64            `json:"missingCount"`
	MissingRate         float64          `json:"missingRate"`
	MysteryBox          *MysteryBoxStats `json:"mysteryBox,omitempty"`
}

func getItemRank(id int64) int {
	fourStarDolls := map[int64]bool{
		1001: true, 1008: true, 1009: true, 1017: true, 1022: true,
		1024: true, 1026: true, 1036: true, 1038: true, 1041: true,
	}
	fiveStarWeapons11 := map[int64]bool{
		11016: true, 11020: true, 11038: true, 11044: true, 11047: true, 11053: true, 11056: true,
	}
	fourStarWeapons11 := map[int64]bool{
		11007: true, 11014: true, 11015: true, 11021: true, 11023: true, 11026: true, 11031: true,
		11037: true, 11040: true, 11043: true, 11046: true, 11049: true, 11052: true, 11055: true,
	}

	// Apply the existing doll pattern only within the known roster range.
	if id >= 1001 && id <= 1041 {
		if fourStarDolls[id] {
			return 4
		}
		return 5
	}

	if id >= 10000 && id < 20000 {
		if id >= 10001 && id <= 10099 {
			return 5
		}
		if id >= 10100 && id < 11000 {
			lastDigit := id % 10
			if lastDigit == 1 {
				return 3
			}
			if lastDigit == 2 {
				return 4
			}
			if lastDigit == 3 {
				return 5
			}
		}
		if id >= 11000 {
			if fiveStarWeapons11[id] {
				return 5
			}
			if fourStarWeapons11[id] {
				return 4
			}
		}
	}

	return 0
}

func itemGrade(item *pb.Item) int {
	if rank := int(item.GetRank()); rank >= 2 && rank <= 5 {
		return rank
	}
	return 0
}

func resolvePullRank(itemID int64, item *pb.Item, tableRanks map[int64]int, featured map[int64]struct{}) int {
	if rank := itemGrade(item); rank != 0 {
		return rank
	}
	if rank := tableRanks[itemID]; rank >= 3 && rank <= 5 {
		return rank
	}
	if _, found := featured[itemID]; found {
		return 5
	}
	return getItemRank(itemID)
}

type pullMetadata struct {
	verifiedAccount bool
	gameServer      string
	items           map[int64]*pb.Item
	pools           map[int64]service.GachaPoolInfo
	ranks           map[int64]int
	languages       []map[int64]string
}

func (a *App) loadPullMetadata(userID int64) (model.User, pullMetadata, error) {
	var user model.User
	found, err := db.Engine.ID(userID).Get(&user)
	if err != nil {
		return user, pullMetadata{}, err
	}
	if !found {
		return user, pullMetadata{}, errors.New("user not found")
	}
	locale, err := a.GetSetting("lang")
	if err != nil {
		return user, pullMetadata{}, err
	}
	return user, loadPullMetadataFor(user, locale), nil
}

func loadPullMetadataFor(user model.User, locale string) pullMetadata {
	current, err := service.GetLangDataMap(user.GameDataDir, user.GameServer, locale)
	if err != nil {
		log.Warn().Err(err).Msg("Current language table unavailable")
	}
	items, err := service.GetItemDataMap(user.GameDataDir, user.GameServer)
	if err != nil {
		log.Warn().Err(err).Msg("Item table unavailable; using stored item IDs and rank fallbacks")
	}
	pools, ranks, err := service.GetGachaPoolMap(user.GameDataDir, user.GameServer)
	if err != nil {
		log.Warn().Err(err).Msg("Banner table unavailable; using stored banner IDs and rank fallbacks")
	}
	return pullMetadata{
		verifiedAccount: db.ValidHistoryIdentity(user.Uid, user.GameServer),
		gameServer:      user.GameServer, items: items, pools: pools, ranks: ranks,
		languages: searchLanguages(user.GameDataDir, user.GameServer, current, locale),
	}
}

func (a *App) GetPoolInfo(userID, poolType int64) (PoolInfo, error) {
	user, metadata, err := a.loadPullMetadata(userID)
	if err != nil {
		return PoolInfo{}, err
	}
	dollIconMap, err := service.GetDollIconMap(user.GameDataDir, user.GameServer)
	if err != nil {
		log.Warn().Err(err).Msg("Doll icon table unavailable")
	}
	weaponIconMap, err := service.GetWeaponIconMap(user.GameDataDir, user.GameServer)
	if err != nil {
		log.Warn().Err(err).Msg("Weapon icon table unavailable")
	}

	var recordList []model.Record
	err = db.Engine.Asc("timestamp", "id", "rowid").Where("user_id = ? AND pool_type = ?", userID, service.APIPoolType(poolType)).Find(&recordList)
	if err != nil {
		return PoolInfo{}, errors.Wrap(err, "load pool history")
	}

	now := time.Now().Unix()
	var standardResults map[model.Record]pullTargetResult
	if poolType == 1 && len(recordList) > 0 {
		tx := db.Engine.NewSession()
		defer tx.Close()
		changes, err := metadata.bannerTargetChanges(tx, userID, poolType, now)
		if err != nil {
			return PoolInfo{}, err
		}
		overlay, err := loadPullTargetOverlay(tx, userID, false)
		if err != nil {
			return PoolInfo{}, err
		}
		standardResults = metadata.standardTargetResults(recordList, changes, now, overlay)
	}
	poolInfo := PoolInfo{ActiveBanners: activeLimitedBanners(poolType, now, metadata)}
	var mysteryBox *mysteryBoxAccumulator
	if poolType == mysteryBoxPoolType {
		payouts, err := service.GetMysteryBoxPayouts(user.GameDataDir, user.GameServer, metadata.pools)
		if err != nil {
			log.Debug().Err(err).Msg("Mystery Box payouts unavailable")
		}
		mysteryBox = newMysteryBoxAccumulator(metadata, payouts)
	}
	apiType := service.APIPoolType(poolType)
	isStarter := apiType == 5
	isSelector := selectorType(apiType)
	annotations := make(map[string]string)
	if isSelector {
		annotations, err = a.selectorAnnotations(userID)
		if err != nil {
			return PoolInfo{}, err
		}
	}
	periods := make(map[int64]*BannerPeriod)
	if isSelector {
		for id, banner := range metadata.pools {
			if service.DisplayPoolType(banner.PoolType, id, metadata.pools) == poolType && bannerIsActive(banner, now) {
				periods[id] = newBannerPeriod(id, banner)
			}
		}
	}
	activeByID := make(map[int64]*BannerPeriod, len(poolInfo.ActiveBanners))
	for i := range poolInfo.ActiveBanners {
		period := &poolInfo.ActiveBanners[i]
		activeByID[period.ID] = period
	}
	var pity pityHistory
	selectorPity := make(map[int64]pityHistory)
	if len(recordList) > 0 {
		var displayRecordList []DisplayRecord
		var count int64
		var sequenceEstimated bool
		limited := poolType == 3 || poolType == 4
		chances := make(limitedHistory)
		selectorHistory := make(selectorGuarantees)
		var completedPulls int64

		for _, record := range recordList {
			if service.DisplayPoolType(record.PoolType, record.PoolId, metadata.pools) != poolType {
				continue
			}
			if validPullTimestamp(record.Timestamp) {
				poolInfo.LatestPull = record.Timestamp
			}
			item := metadata.items[record.ItemId]
			banner := metadata.recordedBanner(record)
			var rank int
			if mysteryBox != nil {
				rank = banner.BoxTiers[record.ItemId]
				mysteryBox.observe(record, rank)
			} else {
				rank = resolvePullRank(record.ItemId, item, metadata.ranks, banner.UpItem)
			}

			var period *BannerPeriod
			if isSelector {
				period = periods[record.PoolId]
				if period == nil {
					period = newBannerPeriod(record.PoolId, metadata.pools[record.PoolId])
					periods[record.PoolId] = period
				}
				period.TotalCount++
				period.LastTimestamp = record.Timestamp
			}
			if active := activeByID[record.PoolId]; active != nil && (!limited || banner.StartTime == active.StartTime) {
				active.TotalCount++
				active.LastTimestamp = record.Timestamp
			}
			poolInfo.TotalCount++
			if isStarter && !verifiedStarterPull(record, metadata.pools[record.PoolId], rank, now) {
				poolInfo.StarterUncertain = true
			}
			if isSelector {
				count = period.TailCount
				sequenceEstimated = period.PityEstimated
			}
			count++

			if mysteryBox != nil && rank != 5 && item.GetType() == 10 {
				names := itemSearchNames(record.ItemId, metadata.items, metadata.languages)
				icon := dollIconMap[record.ItemId]
				if icon == "" {
					icon = "Avatar_Head_Unknown_Spine.png"
				}
				displayRecordList = append(displayRecordList, DisplayRecord{
					ID: strconv.FormatUint(record.Id, 10), ItemID: record.ItemId, ItemType: int64(item.GetType()),
					PoolType: poolType, BannerID: record.PoolId, BannerName: metadata.bannerName(banner),
					Name: pullRewardName(record.ItemId, names), SearchNames: names, Icon: icon,
					Timestamp: record.Timestamp, SequenceEstimated: true,
				})
			}
			var outcome, annotation string
			if rank == 5 {
				names := itemSearchNames(record.ItemId, metadata.items, metadata.languages)

				poolInfo.Rank5Count++

				var isMissing, targetKnown bool
				if poolType == 1 {
					outcome = standardResults[record].outcome
					if outcome == "" {
						outcome = "unknown"
					}
					switch outcome {
					case beforeSelectorOutcome:
						poolInfo.BeforeSelectorCount++
					case "win":
						poolInfo.TargetWins++
						poolInfo.TargetAttempts++
					case "loss":
						poolInfo.TargetAttempts++
					case "unknown":
						poolInfo.UnknownOutcomes++
					}
				}
				if isSelector {
					annotation = annotationForPull(annotations, record.Id)
					var eligible bool
					outcome, eligible = selectorHistory.observe(record.PoolId, annotation)
					isMissing = outcome == "loss"
					if eligible {
						poolInfo.TargetAttempts++
						period.TargetAttempts++
					}
					if outcome == "win" {
						poolInfo.TargetWins++
						period.TargetWins++
					}
					if outcome == "unknown" {
						poolInfo.UnknownOutcomes++
						period.UnknownOutcomes++
					}
					if isMissing {
						poolInfo.MissingCount++
					}
					period.Rank5Count++
					period.CompletedPulls += count
					completedPulls += count
				} else if limited {
					outcome = limitedOutcome(record, banner, now)
					chances.observe(&poolInfo, record, banner.StartTime, outcome)
					targetKnown = outcome != "unknown"
					isMissing = outcome == "offBanner"
				}

				icon := "Avatar_Head_Unknown_Spine.png"
				if item.GetType() == 10 {
					if i, hasIcon := dollIconMap[record.ItemId]; hasIcon {
						icon = i
					}
				} else if item.GetType() == 20 {
					if i, hasIcon := weaponIconMap[record.ItemId]; hasIcon {
						icon = i
					}
				}

				displayRecordList = append(displayRecordList, DisplayRecord{
					ID:                strconv.FormatUint(record.Id, 10),
					ItemID:            record.ItemId,
					ItemType:          int64(item.GetType()),
					PoolType:          poolType,
					BannerID:          record.PoolId,
					BannerName:        metadata.bannerName(banner),
					Outcome:           outcome,
					Annotation:        annotation,
					Name:              pullRewardName(record.ItemId, names),
					SearchNames:       names,
					Icon:              icon,
					Count:             count,
					SequenceEstimated: sequenceEstimated,
					Timestamp:         record.Timestamp,
					IsMissing:         isMissing,
					TargetKnown:       targetKnown,
					bannerStart:       banner.StartTime,
				})

				count = 0
				sequenceEstimated = false
			} else if rank == 4 {
				poolInfo.Rank4Count++
			} else if rank == 3 {
				poolInfo.Rank3Count++
			} else if rank == 2 {
				poolInfo.Rank2Count++
			} else {
				poolInfo.UnknownRankCount++
				sequenceEstimated = true
				if limited {
					chances.observe(&poolInfo, record, banner.StartTime, "unknownRarity")
				}
				if isSelector {
					period.UnknownRankCount++
					selectorHistory[record.PoolId] = "unknown"
				}
			}
			if isSelector {
				period.TailCount = count
				period.PityEstimated = sequenceEstimated
				history := selectorPity[record.PoolId]
				history.observe(record, banner, rank, outcome, now)
				selectorPity[record.PoolId] = history
			} else if regularPityCap(poolType) > 0 {
				pity.observe(record, banner, rank, outcome, now)
			}
		}

		if isStarter && (poolInfo.TotalCount > starterPullLimit || poolInfo.TotalCount == starterPullLimit && poolInfo.Rank5Count == 0) {
			poolInfo.StarterUncertain = true
		}
		poolInfo.StoredCount = count
		poolInfo.PityEstimated = sequenceEstimated
		if limited && poolInfo.TargetAttempts > 0 {
			poolInfo.MissingRate = float64(poolInfo.TargetAttempts-poolInfo.TargetWins) / float64(poolInfo.TargetAttempts)
		}
		if poolInfo.TotalCount > 0 {
			poolInfo.Rank5Rate = float64(poolInfo.Rank5Count) / float64(poolInfo.TotalCount)
			poolInfo.Rank4Rate = float64(poolInfo.Rank4Count) / float64(poolInfo.TotalCount)
			poolInfo.Rank3Rate = float64(poolInfo.Rank3Count) / float64(poolInfo.TotalCount)
			poolInfo.Rank2Rate = float64(poolInfo.Rank2Count) / float64(poolInfo.TotalCount)
		}

		if poolInfo.Rank5Count > 0 {
			poolInfo.Rank5Spent = float64(poolInfo.TotalCount) / float64(poolInfo.Rank5Count)
			poolInfo.Rank5Avg = poolInfo.Rank5Spent
			if isSelector {
				poolInfo.Rank5Avg = float64(completedPulls) / float64(poolInfo.Rank5Count)
			}
		}
		if !isStarter && poolInfo.Rank5Count-poolInfo.MissingCount > 0 && ((!limited && !isSelector) || poolInfo.UnknownOutcomes == 0) {
			poolInfo.Rank5UpAvg = float64(poolInfo.TotalCount) / float64(poolInfo.Rank5Count-poolInfo.MissingCount)
		}

		slices.Reverse(displayRecordList)
		poolInfo.RecordList = displayRecordList
	}

	if isSelector {
		finalizeSelectorPeriods(&poolInfo, periods, now)
		for i := range poolInfo.BannerPeriods {
			period := &poolInfo.BannerPeriods[i]
			period.Name = metadata.bannerName(metadata.pools[period.ID])
			period.Pity = selectorPity[period.ID].overview(poolType, period.TotalCount, period.TailCount)
		}
	} else {
		poolInfo.Pity = pity.overview(poolType, poolInfo.TotalCount, poolInfo.StoredCount)
		for i := range poolInfo.ActiveBanners {
			period := &poolInfo.ActiveBanners[i]
			period.Pity = pity.onBanner(poolInfo.Pity, poolType, period.ID)
		}
	}
	if mysteryBox != nil {
		poolInfo.MysteryBox = mysteryBox.stats()
	}
	return poolInfo, nil
}

func activeLimitedBanners(poolType, now int64, metadata pullMetadata) []BannerPeriod {
	active := []BannerPeriod{}
	if poolType != 3 && poolType != 4 {
		return active
	}
	for id, banner := range metadata.pools {
		if banner.PoolType != poolType || !bannerIsActive(banner, now) {
			continue
		}
		period := newBannerPeriod(id, banner)
		period.Name = metadata.bannerName(banner)
		active = append(active, *period)
	}
	slices.SortFunc(active, func(a, b BannerPeriod) int {
		if order := cmp.Compare(b.priority, a.priority); order != 0 {
			return order
		}
		if order := cmp.Compare(a.EndTime, b.EndTime); order != 0 {
			return order
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return active
}
