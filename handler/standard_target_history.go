package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"slices"

	"xorm.io/builder"
	"xorm.io/xorm"
)

const (
	standardSelectorUSStart = db.StandardSelectorUSStart
	beforeSelectorOutcome   = "beforeSelector"
)

func beforeStandardSelector(gameServer string, poolType, at int64) bool {
	return gameServer == "us" && poolType == 1 && validPullTimestamp(at) && at < standardSelectorUSStart
}

type bannerTargetHistory struct {
	changes        []BannerTargetChange
	targetID       int64
	evidenceTarget int64
	guarantee      string
	standard       bool
	undated        bool
	selector       selectorGuarantees
}

func (m pullMetadata) newBannerTargetHistory(poolType int64, changes []BannerTargetChange, pulls []model.Record) bannerTargetHistory {
	history := bannerTargetHistory{
		changes: changes, targetID: unknownBannerTarget, evidenceTarget: unknownBannerTarget,
		guarantee: "unknown", standard: poolType == 1,
	}
	if !history.standard {
		history.selector = make(selectorGuarantees)
		return history
	}
	for _, record := range pulls {
		if !validPullTimestamp(record.Timestamp) {
			rank := m.recordedRank(record)
			// An undated pull that could be a 5★ could belong anywhere in the sequence.
			history.undated = history.undated || rank == 0 || rank == 5
		}
	}
	return history
}

func (h *bannerTargetHistory) advance(at int64) {
	for len(h.changes) > 0 && h.changes[0].Effective <= at {
		change := h.changes[0]
		h.changes = h.changes[1:]
		if change.TargetID != h.targetID {
			h.targetID = change.TargetID
			h.guarantee = "unknown"
		}
	}
}

func (h *bannerTargetHistory) observe(record model.Record, rank int, now int64, m pullMetadata, overlay pullTargetOverlay, annotations map[string]string) pullTargetResult {
	if overlay.allowsDatedTarget(record.Id) && validPullTimestamp(record.Timestamp) && record.Timestamp <= now {
		h.advance(record.Timestamp)
	}
	if rank == 0 {
		h.guarantee = "unknown"
		if !h.standard {
			h.selector[record.PoolId] = "unknown"
		}
	}
	if rank != 5 {
		return pullTargetResult{}
	}
	result := m.targetForPull(record, now, h.targetID, overlay)
	if h.standard {
		result.noGuaranteeConfirmed = result.reviewed && result.eligible && result.targetID == record.ItemId &&
			slices.Contains(m.pools[record.PoolId].TargetIDs, result.targetID) &&
			overlay.noGuarantees[record.Id].Matches(record.PoolId, record.Timestamp, record.ItemId)
		result.outcome = h.standardOutcome(record, now, m, &result)
	} else {
		result.outcome, _ = h.selector.observe(record.PoolId, annotationForPull(annotations, record.Id))
	}
	return result
}

func (h *bannerTargetHistory) standardOutcome(record model.Record, now int64, m pullMetadata, result *pullTargetResult) string {
	targetID := result.targetID
	if beforeStandardSelector(m.gameServer, record.PoolType, record.Timestamp) {
		return beforeSelectorOutcome
	}
	if !validPullTimestamp(record.Timestamp) || record.Timestamp > now {
		return "unknown"
	}
	if targetID != h.evidenceTarget {
		h.evidenceTarget, h.guarantee = targetID, "unknown"
	}
	if targetID < 0 {
		return "unknown"
	}
	if targetID == 0 {
		return "unselected"
	}
	banner := m.pools[record.PoolId]
	if h.undated || banner.PoolType != record.PoolType || !m.verifiedFiveStar(record) {
		h.guarantee = "unknown"
		return "unknown"
	}
	if record.ItemId != targetID {
		if h.guarantee == "guaranteed" {
			// The result contradicts the guarantee. The sequence or target history is incomplete.
			h.guarantee = "unknown"
			return "unknown"
		}
		h.guarantee = "guaranteed"
		return "loss"
	}
	outcome := "unknown"
	switch h.guarantee {
	case "chance":
		outcome = "win"
	case "guaranteed":
		outcome = "guaranteed"
	default:
		result.canConfirmNoGuarantee = result.eligible && slices.Contains(banner.TargetIDs, targetID) && !result.noGuaranteeConfirmed
		if result.noGuaranteeConfirmed {
			outcome = "win"
		}
	}
	h.guarantee = "chance"
	return outcome
}

func (m pullMetadata) standardTargetResults(records []model.Record, changes map[int64][]BannerTargetChange, now int64, overlay pullTargetOverlay) map[model.Record]pullTargetResult {
	periods := make(map[int64][]model.Record)
	for _, record := range records {
		if record.PoolType == 1 && (selectableBanner(1, record.PoolId, m.pools) ||
			beforeStandardSelector(m.gameServer, record.PoolType, record.Timestamp)) {
			periods[record.PoolId] = append(periods[record.PoolId], record)
		}
	}
	result := make(map[model.Record]pullTargetResult)
	for id, pulls := range periods {
		history := m.newBannerTargetHistory(1, changes[id], pulls)
		for _, record := range pulls {
			rank := m.recordedRank(record)
			row := history.observe(record, rank, now, m, overlay, nil)
			if rank == 5 {
				result[record] = row
			}
		}
	}
	return result
}

func (m pullMetadata) loadStandardTargetResults(tx *xorm.Session, scope builder.Cond, userID, now int64, overlay pullTargetOverlay) (map[model.Record]pullTargetResult, error) {
	changes, err := m.bannerTargetChanges(tx, userID, 1, now)
	if err != nil {
		return nil, err
	}
	if len(changes) == 0 && len(overlay.targets) == 0 {
		return nil, nil
	}
	// A review may exist on a banner with no dated target choices.
	condition := scope.And(builder.Eq{"pool_type": 1})
	if len(overlay.targets) == 0 {
		banners := make([]int64, 0, len(changes))
		for id := range changes {
			banners = append(banners, id)
		}
		condition = condition.And(pullIDsFilter("pool_id", banners))
	}
	var records []model.Record
	if err := tx.Where(condition).Asc("timestamp", "id", "rowid").Find(&records); err != nil {
		return nil, err
	}
	return m.standardTargetResults(records, changes, now, overlay), nil
}
