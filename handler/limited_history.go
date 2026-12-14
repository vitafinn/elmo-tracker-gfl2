package handler

import (
	"ElmoBeacon/model"
	"ElmoBeacon/service"
)

// Use the same evidence for the overview, the history filter and CSV. A name
// (or membership in the Standard roster) cannot prove a past rate-up.
func limitedOutcome(record model.Record, banner service.GachaPoolInfo, now int64) string {
	if record.PoolId <= 0 || record.ItemId <= 0 || banner.PoolType != record.PoolType ||
		!validPullTimestamp(record.Timestamp) || record.Timestamp > now || len(banner.UpItem) == 0 ||
		((banner.StartTime != 0 || banner.EndTime != 0) && !bannerIsActive(banner, record.Timestamp)) {
		return "unknown"
	}
	if _, featured := banner.UpItem[record.ItemId]; featured {
		return "featured"
	}
	return "offBanner"
}

// Doll guarantees carry across rotations. Weapon evidence belongs to the
// banner where it was recorded. An unknown reset invalidates only that chain.
type limitedReset struct {
	start   int64
	outcome string
}

type limitedHistory map[int64]limitedReset

func (history limitedHistory) observe(pool *PoolInfo, record model.Record, start int64, outcome string) {
	key := int64(0)
	if record.PoolType == 4 {
		key = record.PoolId
	} else {
		start = 0
	}
	previous := history[key].outcome
	if last := history[key].start; last != 0 && start != 0 && start != last {
		previous = ""
	}
	history[key] = limitedReset{start, outcome}
	switch outcome {
	case "unknownRarity", "unknown":
		// An unidentified rarity is counted separately from a known 5★.
		if outcome == "unknown" {
			pool.UnknownOutcomes++
		}
		if record.PoolType == 4 && record.PoolId <= 0 {
			for id := range history {
				history[id] = limitedReset{outcome: outcome}
			}
		}
	case "offBanner":
		pool.MissingCount++
		// A miss proves the roll was not guaranteed. Two apparent misses
		// in succession contradict the guarantee, so don't score the second.
		if previous != "offBanner" {
			pool.TargetAttempts++
		}
	case "featured":
		// Preserve the ordinary pool's starting convention. After a gap
		// the first hit may have used a guarantee, but resets the next roll.
		if previous == "" || previous == "featured" {
			pool.TargetAttempts++
			pool.TargetWins++
		}
	}
}
