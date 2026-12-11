package handler

import (
	"maps"
	"time"

	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/service"
	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
)

type PoolNavigationItem struct {
	PoolType int64 `json:"poolType"`
	Unused   bool  `json:"unused"`
}

// GetPoolTypes returns all categories, including historical ones and empty entries.
func (a *App) GetPoolTypes(userID int64) ([]int64, error) {
	items, err := a.GetPoolNavigation(userID)
	if err != nil {
		return nil, err
	}
	types := make([]int64, 0, len(items))
	for _, item := range items {
		types = append(types, item.PoolType)
	}
	return types, nil
}

// GetPoolNavigation indicates which categories have neither saved history nor
// a potentially available banner, so the sidebar can hide empty placeholders.
func (a *App) GetPoolNavigation(userID int64) ([]PoolNavigationItem, error) {
	fallback := []int64{1, 3, 4, 5, 6, 7, 8, 9}
	if userID == 0 {
		return poolNavigationItems(append(fallback, service.ReunionDolls, service.ReunionWeapons), nil, false), nil
	}
	var user model.User
	found, err := db.Engine.ID(userID).Get(&user)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errors.New("user not found")
	}
	var records []model.Record
	if err := db.Engine.Distinct("pool_type", "pool_id").Where("user_id = ?", userID).Find(&records); err != nil {
		return nil, err
	}
	discovered, err := service.GetGachaPoolTypeList(user.GameDataDir, user.GameServer)
	if err != nil {
		log.Warn().Err(err).Msg("Pool discovery unavailable; showing known and stored categories")
		discovered = fallback
	}
	pools, _, err := service.GetGachaPoolMap(user.GameDataDir, user.GameServer)
	if err != nil {
		log.Warn().Err(err).Msg("Banner schedule unavailable; keeping all pool categories visible")
		pools = nil
	}
	return buildPoolNavigation(discovered, records, pools, time.Now().Unix()), nil
}

func buildPoolNavigation(discovered []int64, records []model.Record, pools map[int64]service.GachaPoolInfo, now int64) []PoolNavigationItem {
	inUse := make(map[int64]bool)
	types := make([]int64, 0, len(records)+len(pools))
	for id, banner := range pools {
		// The client lists an undated legacy Standard Weapon banner as type 2.
		// Keep it in the full list, but don't treat that entry as an active banner.
		if id == 1101 && banner.PoolType == 2 && banner.StartTime == 0 && banner.EndTime == 0 {
			types = append(types, banner.PoolType)
			continue
		}
		if poolMayBeAvailable(banner, now) {
			inUse[service.DisplayPoolType(banner.PoolType, id, pools)] = true
			types = append(types, banner.PoolType)
		}
	}
	// Preserve Reunion categories identified by historical banner IDs, even if
	// those banners have since disappeared from the installed game tables.
	allBanners := maps.Clone(pools)
	if allBanners == nil {
		allBanners = make(map[int64]service.GachaPoolInfo)
	}
	for _, record := range records {
		if _, exists := allBanners[record.PoolId]; !exists {
			allBanners[record.PoolId] = service.GachaPoolInfo{PoolType: record.PoolType}
		}
		inUse[service.DisplayPoolType(record.PoolType, record.PoolId, allBanners)] = true
		types = append(types, record.PoolType)
	}
	displayTypes := service.DisplayPoolTypes(service.NormalizePoolTypes(discovered, types), allBanners)
	return poolNavigationItems(displayTypes, inUse, len(pools) > 0)
}

func poolMayBeAvailable(banner service.GachaPoolInfo, now int64) bool {
	if banner.StartTime > 0 && banner.EndTime > 0 && banner.EndTime < banner.StartTime {
		return true
	}
	return banner.StartTime <= now && (banner.EndTime <= 0 || now <= banner.EndTime)
}

func poolNavigationItems(types []int64, inUse map[int64]bool, hasBannerData bool) []PoolNavigationItem {
	items := make([]PoolNavigationItem, 0, len(types))
	for _, poolType := range types {
		items = append(items, PoolNavigationItem{PoolType: poolType, Unused: hasBannerData && !inUse[poolType]})
	}
	return items
}
