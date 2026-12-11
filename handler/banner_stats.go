package handler

import (
	"cmp"
	"slices"

	"ElmoBeacon/service"
)

type BannerPeriod struct {
	ID               int64   `json:"id"`
	Name             string  `json:"name"`
	StartTime        int64   `json:"startTime"`
	EndTime          int64   `json:"endTime"`
	LastTimestamp    int64   `json:"lastTimestamp"`
	Status           string  `json:"status"`
	TotalCount       int64   `json:"totalCount"`
	Rank5Count       int64   `json:"rank5Count"`
	CompletedPulls   int64   `json:"completedPulls"`
	Rank5Avg         float64 `json:"rank5Avg"`
	Rank5Spent       float64 `json:"rank5Spent"`
	TailCount        int64   `json:"tailCount"`
	PityEstimated    bool    `json:"pityEstimated"`
	TargetAttempts   int64   `json:"targetAttempts"`
	TargetWins       int64   `json:"targetWins"`
	UnknownOutcomes  int64   `json:"unknownOutcomes"`
	UnknownRankCount int64   `json:"unknownRankCount"`
}

func newBannerPeriod(id int64, info service.GachaPoolInfo) *BannerPeriod {
	return &BannerPeriod{ID: id, StartTime: info.StartTime, EndTime: info.EndTime}
}
func finalizeSelectorPeriods(info *PoolInfo, periods map[int64]*BannerPeriod, now int64) {
	info.StoredCount = 0
	info.PityEstimated = false
	var total, drops, completed int64
	for _, period := range periods {
		total += period.TotalCount
		drops += period.Rank5Count
		completed += period.CompletedPulls
		info.PityEstimated = info.PityEstimated || period.PityEstimated
		period.Status = "unknown"
		switch {
		case period.EndTime > 0 && now > period.EndTime:
			period.Status = "expired"
			info.ExpiredPity += period.TailCount
		case period.StartTime > 0 && period.StartTime <= now && now <= period.EndTime:
			period.Status = "active"
			info.StoredCount += period.TailCount
		default:
			info.PendingPity += period.TailCount
		}
		if period.Rank5Count > 0 {
			period.Rank5Avg = float64(period.CompletedPulls) / float64(period.Rank5Count)
			period.Rank5Spent = float64(period.TotalCount) / float64(period.Rank5Count)
		}
		info.BannerPeriods = append(info.BannerPeriods, *period)
	}
	if drops > 0 {
		info.Rank5Avg = float64(completed) / float64(drops)
		info.Rank5Spent = float64(total) / float64(drops)
	}
	slices.SortFunc(info.BannerPeriods, func(a, b BannerPeriod) int {
		return compareBannerOrder(a.Status, a.StartTime, a.ID, b.Status, b.StartTime, b.ID)
	})
}

func compareBannerOrder(aStatus string, aStart, aID int64, bStatus string, bStart, bID int64) int {
	if aStatus != bStatus {
		if aStatus == "active" {
			return -1
		}
		if bStatus == "active" {
			return 1
		}
	}
	if newer := cmp.Compare(bStart, aStart); newer != 0 {
		return newer
	}
	return cmp.Compare(bID, aID)
}
