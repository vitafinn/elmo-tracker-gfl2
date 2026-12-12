package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/pb"
	"ElmoBeacon/service"
	"fmt"
	"github.com/rs/zerolog/log"
	"slices"
	"strconv"
	"time"
)

type OutfitRecord struct {
	ID           string   `json:"id"`
	ItemID       int64    `json:"itemId"`
	Name         string   `json:"name"`
	SearchNames  []string `json:"searchNames"`
	Category     string   `json:"category"`
	AccessNumber int64    `json:"accessNumber"`
	Timestamp    int64    `json:"timestamp"`
}
type OutfitSeason struct {
	ID           int64          `json:"id"`
	Name         string         `json:"name"`
	ThemeName    string         `json:"themeName,omitempty"`
	StartTime    int64          `json:"startTime"`
	EndTime      int64          `json:"endTime"`
	Status       string         `json:"status"`
	TotalCount   int64          `json:"totalCount"`
	LimitedCount int64          `json:"limitedCount"`
	RareCount    int64          `json:"rareCount"`
	NormalCount  int64          `json:"normalCount"`
	UnknownCount int64          `json:"unknownCount"`
	MainOutfit   string         `json:"mainOutfit"`
	DollName     string         `json:"dollName,omitempty"`
	MainOutfitAt int64          `json:"mainOutfitAt"`
	Records      []OutfitRecord `json:"records"`
}
type OutfitInfo struct {
	TotalCount int64          `json:"totalCount"`
	Seasons    []OutfitSeason `json:"seasons"`
}

func outfitItemName(id int64, items map[int64]*pb.Item, languages []map[int64]string) string {
	if name := localizedPullName(items[id].GetName().GetId(), languages); name != "" {
		return name
	}
	return fmt.Sprintf("Item #%d", id)
}

// Every access is retained, including currency and rewards absent from client tables.
func buildOutfitInfo(records []model.Record, poolType int64, pools map[int64]service.GachaPoolInfo, outfits map[int64]service.OutfitPoolInfo, outfitDolls map[int64]int64, items map[int64]*pb.Item, languages []map[int64]string, now int64) OutfitInfo {
	info := OutfitInfo{Seasons: make([]OutfitSeason, 0)}
	seasons := make(map[int64]*OutfitSeason)
	ensure := func(id int64) *OutfitSeason {
		if existing := seasons[id]; existing != nil {
			return existing
		}
		meta := pools[id]
		outfit := outfits[id]
		season := &OutfitSeason{
			ID: id, Name: localizedPullName(meta.NameID, languages),
			ThemeName: localizedPullName(outfit.ThemeNameID, languages),
			StartTime: meta.StartTime, EndTime: meta.EndTime, Status: "unknown", Records: make([]OutfitRecord, 0),
		}
		if season.Name == "" {
			season.Name = fmt.Sprintf("Outfit Procurement #%d", id)
		}
		if meta.EndTime > 0 && now > meta.EndTime {
			season.Status = "expired"
		} else if meta.StartTime > 0 && meta.StartTime <= now && now <= meta.EndTime {
			season.Status = "active"
		}
		if outfit.MainItem > 0 {
			season.MainOutfit = outfitItemName(outfit.MainItem, items, languages)
			doll := items[outfitDolls[outfit.MainItem]]
			season.DollName = localizedPullName(doll.GetName().GetId(), languages)
		}
		seasons[id] = season
		return season
	}
	for id, meta := range pools {
		if meta.PoolType == poolType && meta.StartTime > 0 && meta.StartTime <= now && now <= meta.EndTime {
			ensure(id)
		}
	}
	for _, record := range records {
		if record.PoolType != poolType {
			continue
		}
		season := ensure(record.PoolId)
		season.TotalCount++
		info.TotalCount++
		category := outfits[record.PoolId].Rewards[record.ItemId]
		switch category {
		case "limited":
			season.LimitedCount++
		case "rare":
			season.RareCount++
		case "normal":
			season.NormalCount++
		default:
			category = "unknown"
			season.UnknownCount++
		}
		if record.ItemId == outfits[record.PoolId].MainItem && season.MainOutfitAt == 0 {
			season.MainOutfitAt = season.TotalCount
		}
		season.Records = append(season.Records, OutfitRecord{ID: strconv.FormatUint(record.Id, 10), ItemID: record.ItemId, Name: outfitItemName(record.ItemId, items, languages), SearchNames: itemSearchNames(record.ItemId, items, languages), Category: category, AccessNumber: season.TotalCount, Timestamp: record.Timestamp})
	}
	for _, season := range seasons {
		slices.Reverse(season.Records)
		info.Seasons = append(info.Seasons, *season)
	}
	slices.SortFunc(info.Seasons, func(a, b OutfitSeason) int {
		return compareBannerOrder(a.Status, pools[a.ID].Priority, a.StartTime, a.ID, b.Status, pools[b.ID].Priority, b.StartTime, b.ID)
	})
	return info
}
func (a *App) GetOutfitInfo(userID, poolType int64) (OutfitInfo, error) {
	if poolType != 9 && poolType != 10 {
		return OutfitInfo{}, fmt.Errorf("not an outfit category")
	}
	var user model.User
	found, err := db.Engine.ID(userID).Get(&user)
	if err != nil {
		return OutfitInfo{}, err
	}
	if !found {
		return OutfitInfo{}, fmt.Errorf("user not found")
	}
	var records []model.Record
	if err := db.Engine.Where("user_id = ? AND pool_type = ?", userID, poolType).OrderBy("id").Find(&records); err != nil {
		return OutfitInfo{}, err
	}
	langSetting, err := a.GetSetting("lang")
	if err != nil {
		return OutfitInfo{}, err
	}
	lang, err := service.GetLangDataMap(user.GameDataDir, user.GameServer, langSetting)
	if err != nil {
		log.Warn().Err(err).Msg("Outfit labels unavailable; displaying IDs")
	}
	items, err := service.GetItemDataMap(user.GameDataDir, user.GameServer)
	if err != nil {
		log.Warn().Err(err).Msg("Outfit item data unavailable; displaying IDs")
	}
	pools, _, err := service.GetGachaPoolMap(user.GameDataDir, user.GameServer)
	if err != nil {
		log.Warn().Err(err).Msg("Outfit schedule unavailable")
	}
	outfits, err := service.GetOutfitPoolMap(user.GameDataDir, user.GameServer)
	if err != nil {
		log.Warn().Err(err).Msg("Outfit reward categories unavailable")
	}
	outfitDolls, err := service.GetOutfitDollMap(user.GameDataDir, user.GameServer, items)
	if err != nil {
		log.Warn().Err(err).Msg("Outfit doll owners unavailable")
	}
	languages := searchLanguages(user.GameDataDir, user.GameServer, lang, langSetting)
	return buildOutfitInfo(records, poolType, pools, outfits, outfitDolls, items, languages, time.Now().Unix()), nil
}
