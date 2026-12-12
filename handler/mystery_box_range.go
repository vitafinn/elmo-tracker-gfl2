package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/service"

	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
	"xorm.io/builder"
)

func mysteryBoxDateFilter(startInclusive, endExclusive int64) (builder.Cond, error) {
	if !validPullTimestamp(startInclusive) || endExclusive <= startInclusive || endExclusive > mysteryBoxTimestampLimit {
		return nil, errors.New("invalid Mystery Box date range")
	}
	return builder.Gte{"timestamp": startInclusive}.And(builder.Lt{"timestamp": endExclusive}), nil
}

// GetMysteryBoxRewardRange summarizes the same saved pulls used by the date-filtered history.
func (a *App) GetMysteryBoxRewardRange(userID, startInclusive, endExclusive int64) (MysteryBoxRewardRange, error) {
	dateFilter, err := mysteryBoxDateFilter(startInclusive, endExclusive)
	if err != nil {
		return MysteryBoxRewardRange{}, err
	}
	user, metadata, err := a.loadPullMetadata(userID)
	if err != nil {
		return MysteryBoxRewardRange{}, err
	}
	payouts, err := service.GetMysteryBoxPayouts(user.GameDataDir, user.GameServer, metadata.pools)
	if err != nil {
		log.Debug().Err(err).Msg("Mystery Box payouts unavailable")
	}
	filter := builder.Eq{"user_id": userID, "pool_type": mysteryBoxPoolType}.And(dateFilter)
	var records []model.Record
	if err := db.Engine.Where(filter).Cols("item_id", "pool_id", "timestamp").Find(&records); err != nil {
		return MysteryBoxRewardRange{}, errors.Wrap(err, "load Mystery Box reward range")
	}
	rewards := newMysteryBoxRewards(metadata, payouts)
	result := MysteryBoxRewardRange{TotalCount: int64(len(records))}
	for _, record := range records {
		rewards.observeReward(record)
		result.LatestPull = max(result.LatestPull, record.Timestamp)
	}
	result.Rewards = rewards.sortedRewards()
	return result, nil
}
