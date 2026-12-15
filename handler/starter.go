package handler

import (
	"ElmoBeacon/model"
	"ElmoBeacon/service"

	"xorm.io/xorm"
)

const starterPullLimit = 50

func (m pullMetadata) recordedBanner(record model.Record) service.GachaPoolInfo {
	banner := m.bannerForPull(record)
	if service.APIPoolType(record.PoolType) == 5 && banner.PoolType != 5 {
		return service.GachaPoolInfo{}
	}
	return banner
}

func verifiedStarterPull(record model.Record, banner service.GachaPoolInfo, rank int, now int64) bool {
	if record.PoolId != service.BeginnerBannerID && record.PoolId != service.ExclusiveBannerID {
		return false
	}
	if rank < 2 || rank > 5 || !validPullTimestamp(record.Timestamp) || record.Timestamp > now {
		return false
	}
	if banner.PoolType != 0 && banner.PoolType != record.PoolType {
		return false
	}
	return (banner.StartTime == 0 && banner.EndTime == 0) || bannerIsActive(banner, record.Timestamp)
}

func (m pullMetadata) exclusiveBannerTargets(tx *xorm.Session, userID, now int64) (BannerTargets, error) {
	const bannerID = service.ExclusiveBannerID
	apiType := service.APIPoolType(service.Exclusive)
	var pulls []model.Record
	if err := tx.Where("user_id = ? AND pool_type = ? AND pool_id = ?", userID, apiType, bannerID).Cols("item_id").Find(&pulls); err != nil {
		return BannerTargets{}, err
	}
	copies := make(map[int64]int)
	for _, pull := range pulls {
		copies[pull.ItemId]++
	}

	banner := m.pools[bannerID]
	if banner.PoolType != apiType {
		banner = service.GachaPoolInfo{}
	}
	roster := make([]int64, 0, len(banner.TargetIDs))
	for _, id := range banner.TargetIDs {
		if kind := m.items[id].GetType(); id > 0 && (kind == 0 || kind == 10) {
			roster = append(roster, id)
		}
	}
	if len(roster) == 0 {
		roster = []int64{1021, 1025, 1027, 1029, 1033, 1043, 1049, 1015}
	}
	readout := BannerTargets{
		BannerID: bannerID, Name: m.bannerName(banner), Status: "unknown",
		Options: make([]BannerTargetOption, 0, len(roster)), Changes: []BannerTargetChange{}, Results: []BannerTargetResult{},
	}
	if bannerIsActive(banner, banner.EndTime) {
		readout.EndTime = banner.EndTime
		if bannerIsActive(banner, now) {
			readout.Status = "active"
		} else if now > banner.EndTime {
			readout.Status = "expired"
		}
	}
	seen := make(map[int64]bool)
	for _, id := range roster {
		if seen[id] {
			continue
		}
		seen[id] = true
		readout.Options = append(readout.Options, BannerTargetOption{ID: id, Name: m.targetRewardName(id), Copies: copies[id], Kind: "doll"})
	}
	return readout, nil
}
