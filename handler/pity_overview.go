package handler

import (
	"ElmoBeacon/model"
	"ElmoBeacon/service"
)

// PityOverview describes the observed history since the last identified 5★.
// A zero Cap means the history does not support a remaining-pulls claim.
type PityOverview struct {
	Cap         int64  `json:"cap"`
	Uncertainty string `json:"uncertainty"`
	Featured    string `json:"featured"`
}

func regularPityCap(poolType int64) int64 {
	switch poolType {
	case 1, 3, 6, service.ReunionDolls:
		return 80
	case 4, 7, service.ReunionWeapons:
		return 70
	default:
		return 0
	}
}

type pityHistory struct {
	resetBanner int64
	featured    string
	uncertainty string
}

func (history *pityHistory) observe(record model.Record, banner service.GachaPoolInfo, rank int, outcome string, now int64) {
	validTime := validPullTimestamp(record.Timestamp) && record.Timestamp <= now
	verifiedBanner := validTime && banner.PoolType == record.PoolType && bannerIsActive(banner, record.Timestamp)
	limited := record.PoolType == 3 || record.PoolType == 4
	selector := record.PoolType == 6 || record.PoolType == 7
	if rank == 5 {
		afterLoss := history.featured == "guaranteed" && history.uncertainty == ""
		history.resetBanner = record.PoolId
		history.uncertainty = ""
		history.featured = "unknown"
		switch {
		case limited && verifiedBanner && len(banner.UpItem) > 0:
			history.featured = "guaranteed"
			if _, featured := banner.UpItem[record.ItemId]; featured {
				history.featured = "reset"
			}
		case selector && outcome == "loss":
			history.featured = "guaranteed"
		case selector && (outcome == "win" || outcome == "guaranteed" && afterLoss):
			history.featured = "reset"
		}
	}
	// Ordinary limited pulls share a counter within their procurement type.
	// A missing schedule can leave the featured result unknown, while the
	// stored type, timestamp and rarity still identify the numeric reset.
	if rank == 0 {
		history.uncertainty = "unknownRarity"
	} else if !validTime || record.PoolId <= 0 || selector && !verifiedBanner ||
		limited && banner.PoolType != 0 && banner.PoolType != record.PoolType {
		history.uncertainty = "invalidHistory"
	}
}

func (history pityHistory) overview(poolType, total, count int64) PityOverview {
	cap := regularPityCap(poolType)
	switch {
	case total == 0:
		return PityOverview{Uncertainty: "noPulls"}
	case history.uncertainty != "":
		return PityOverview{Uncertainty: history.uncertainty}
	case cap == 0:
		return PityOverview{Uncertainty: "unsupported"}
	case count < 0 || count >= cap:
		return PityOverview{Uncertainty: "outsideCap"}
	case history.resetBanner == 0:
		return PityOverview{Uncertainty: "noReset"}
	default:
		return PityOverview{Cap: cap, Featured: history.featured}
	}
}

func (history pityHistory) onBanner(overview PityOverview, poolType, bannerID int64) PityOverview {
	// Dolls share the featured guarantee. For weapons, show the recorded
	// featured status on the banner that supplied the last known reset.
	if poolType == 4 && bannerID != history.resetBanner {
		overview.Featured = ""
	}
	return overview
}

func bannerIsActive(banner service.GachaPoolInfo, at int64) bool {
	return validPullTimestamp(banner.StartTime) && validPullTimestamp(banner.EndTime) &&
		banner.StartTime <= at && at <= banner.EndTime
}
