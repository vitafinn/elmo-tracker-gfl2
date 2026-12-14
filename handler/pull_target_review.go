package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/service"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"xorm.io/xorm"
)

type pullTargetOverlay struct {
	targets       map[uint64]int64
	ambiguous     map[uint64]bool
	legacyRecords map[uint64]bool
	noGuarantees  map[uint64]db.HistoryStandardNoGuarantee
}

func loadPullTargetOverlay(tx *xorm.Session, userID int64, checkAllIDs bool) (pullTargetOverlay, error) {
	overlay := pullTargetOverlay{targets: make(map[uint64]int64), ambiguous: make(map[uint64]bool)}
	prefix := db.PullTargetSettingsPrefix(userID)
	confirmPrefix := db.StandardNoGuaranteeSettingsPrefix(userID)
	var settings []model.Setting
	if err := tx.Where("key GLOB ? OR key GLOB ?", prefix+"*", confirmPrefix+"*").Find(&settings); err != nil {
		return overlay, err
	}
	for _, setting := range settings {
		if text, confirmation := strings.CutPrefix(setting.Key, confirmPrefix); confirmation {
			id, ok := db.ParsePullTargetRecordID(text)
			if !ok {
				continue
			}
			if overlay.noGuarantees == nil {
				overlay.noGuarantees = make(map[uint64]db.HistoryStandardNoGuarantee)
			}
			c, valid := db.ParseStandardNoGuarantee(userID, id, setting.Value)
			if _, duplicate := overlay.noGuarantees[id]; duplicate || !valid {
				c = db.HistoryStandardNoGuarantee{}
			}
			overlay.noGuarantees[id] = c
			continue
		}
		id, ok := db.ParsePullTargetRecordID(strings.TrimPrefix(setting.Key, prefix))
		if !ok {
			continue
		}
		target, valid := targetSettingInt(setting.Value)
		previous, exists := overlay.targets[id]
		if !valid || target < unknownBannerTarget || exists && previous != target {
			target = unknownBannerTarget
		}
		overlay.targets[id] = target
	}
	if checkAllIDs || len(overlay.targets) != 0 || len(overlay.noGuarantees) != 0 {
		var duplicates []model.Record
		if err := tx.Where("user_id = ?", userID).Cols("id").GroupBy("id").Having("COUNT(*) > 1").Find(&duplicates); err != nil {
			return overlay, err
		}
		for _, record := range duplicates {
			overlay.ambiguous[record.Id] = true
			delete(overlay.targets, record.Id)
			delete(overlay.noGuarantees, record.Id)
		}
	}
	legacyRecords, err := db.ReadLegacyBannerTargetRecords(tx, userID)
	overlay.legacyRecords = legacyRecords
	return overlay, err
}

func (o pullTargetOverlay) allowsDatedTarget(id uint64) bool {
	return o.legacyRecords == nil || o.legacyRecords[id]
}

type pullTargetResult struct {
	targetID              int64
	outcome               string
	reviewed              bool
	eligible              bool
	canConfirmNoGuarantee bool
	noGuaranteeConfirmed  bool
}

func (m pullMetadata) verifiedFiveStar(record model.Record) bool {
	item := m.items[record.ItemId]
	banner := m.pools[record.PoolId]
	_, featured := banner.UpItem[record.ItemId]
	return (item.GetType() == 0 || targetKind(item.GetType()) != "unknown") &&
		(itemGrade(item) == 5 || m.ranks[record.ItemId] == 5 || slices.Contains(banner.TargetIDs, record.ItemId) ||
			record.PoolType != 1 && featured)
}

func (m pullMetadata) targetForPull(record model.Record, now, datedTarget int64, overlay pullTargetOverlay) pullTargetResult {
	result := pullTargetResult{targetID: unknownBannerTarget, outcome: "unknown"}
	if overlay.allowsDatedTarget(record.Id) {
		result.targetID = datedTarget
	}
	if !validPullTimestamp(record.Timestamp) || record.Timestamp > now || beforeStandardSelector(m.gameServer, record.PoolType, record.Timestamp) {
		result.targetID = unknownBannerTarget
		return result
	}
	banner := m.pools[record.PoolId]
	result.eligible = m.verifiedAccount && record.Id > 0 && record.PoolId > 0 && record.ItemId > 0 && !overlay.ambiguous[record.Id] &&
		banner.PoolType == record.PoolType && len(banner.TargetIDs) != 0 && m.verifiedFiveStar(record) &&
		withinTargetPeriod(banner, record.Timestamp) && (record.PoolType == 1 || bannerIsActive(banner, record.Timestamp))
	if target, exists := overlay.targets[record.Id]; exists {
		result.reviewed = true
		result.targetID = unknownBannerTarget
		if result.eligible && (target <= 0 || slices.Contains(banner.TargetIDs, target)) {
			result.targetID = target
		}
	}
	return result
}

func (m pullMetadata) displayTargetResult(record model.Record, result pullTargetResult) BannerTargetResult {
	return BannerTargetResult{
		RecordID: strconv.FormatUint(record.Id, 10), ItemID: record.ItemId,
		Timestamp: record.Timestamp, Name: m.targetRewardName(record.ItemId),
		TargetID: result.targetID, Outcome: result.outcome, Reviewed: result.reviewed, Eligible: result.eligible,
		CanConfirmNoGuarantee: result.canConfirmNoGuarantee, NoGuaranteeConfirmed: result.noGuaranteeConfirmed,
	}
}

// ReviewPullTargets previews or saves targets for an exact range of recorded five-stars.
func (a *App) ReviewPullTargets(userID, poolType, bannerID int64, recordIDs []string, targetID int64, save bool) ([]BannerTargetResult, error) {
	if userID <= 0 || bannerID <= 0 || !selectablePool(poolType) || len(recordIDs) == 0 || targetID < deleteBannerTarget {
		return nil, errors.New("invalid pull target review")
	}
	ids := make([]uint64, 0, len(recordIDs))
	seen := make(map[uint64]bool, len(recordIDs))
	for _, text := range recordIDs {
		id, valid := db.ParsePullTargetRecordID(text)
		if !valid || seen[id] {
			return nil, errors.New("invalid or repeated pull record ID")
		}
		ids = append(ids, id)
		seen[id] = true
	}
	if save {
		release, err := db.LockHistory()
		if err != nil {
			return nil, err
		}
		defer release()
	}

	tx := db.Engine.NewSession()
	defer tx.Close()
	if err := tx.Begin(); err != nil {
		return nil, err
	}
	defer tx.Rollback()
	review, err := loadPullReviewContext(tx, userID, poolType, bannerID)
	if err != nil {
		return nil, err
	}
	metadata, pulls, overlay, now := review.metadata, review.pulls, review.overlay, review.now
	if targetID > 0 && !slices.Contains(metadata.pools[bannerID].TargetIDs, targetID) {
		return nil, errors.New("target is not available for this banner")
	}
	apiType := service.APIPoolType(poolType)
	first := -1
	fiveStars := 0
	for _, record := range pulls {
		if metadata.recordedRank(record) != 5 {
			continue
		}
		if first == -1 && record.Id == ids[0] {
			first = fiveStars
		}
		index := fiveStars - first
		fiveStars++
		if first == -1 || index >= len(ids) {
			continue
		}
		if record.Id != ids[index] || !metadata.targetForPull(record, now, unknownBannerTarget, overlay).eligible {
			return nil, errors.New("review requires a contiguous range of eligible five-star pulls in chronological order")
		}
	}
	if first == -1 || first+len(ids) > fiveStars {
		return nil, errors.New("review range was not found on this account and banner")
	}
	for _, id := range ids {
		if targetID == deleteBannerTarget || overlay.noGuarantees[id].TargetID != targetID {
			delete(overlay.noGuarantees, id)
		}
		if targetID == deleteBannerTarget {
			delete(overlay.targets, id)
		} else {
			overlay.targets[id] = targetID
		}
	}
	changes, err := metadata.bannerTargetChanges(tx, userID, poolType, now)
	if err != nil {
		return nil, err
	}
	var annotations map[string]string
	if selectorType(apiType) {
		annotations, err = readSelectorAnnotations(tx, userID)
		if err != nil {
			return nil, err
		}
	}
	results := make([]BannerTargetResult, 0, len(ids))
	history := metadata.newBannerTargetHistory(poolType, changes[bannerID], pulls)
	for _, record := range pulls {
		rank := metadata.recordedRank(record)
		result := history.observe(record, rank, now, metadata, overlay, annotations)
		if rank == 5 && seen[record.Id] {
			results = append(results, metadata.displayTargetResult(record, result))
		}
	}
	if save {
		for i, id := range ids {
			if poolType == 1 && !results[i].NoGuaranteeConfirmed {
				key := db.StandardNoGuaranteeSettingsPrefix(userID) + strconv.FormatUint(id, 10)
				if _, err := tx.Where("key = ?", key).Delete(new(model.Setting)); err != nil {
					return nil, err
				}
			}
			key := db.PullTargetSettingsPrefix(userID) + strconv.FormatUint(id, 10)
			if _, err := tx.Where("key = ?", key).Delete(new(model.Setting)); err != nil {
				return nil, err
			}
			if targetID != deleteBannerTarget {
				if _, err := tx.Insert(&model.Setting{Key: key, Value: strconv.FormatInt(targetID, 10)}); err != nil {
					return nil, err
				}
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return results, nil
}

// SetStandardNoGuarantee records or clears evidence for one Standard match.
func (a *App) SetStandardNoGuarantee(userID, bannerID int64, recordID string, timestamp, targetID int64, confirmed bool) error {
	id, valid := db.ParsePullTargetRecordID(recordID)
	if !valid || userID <= 0 || bannerID <= 0 || !validPullTimestamp(timestamp) || targetID <= 0 {
		return errors.New("invalid Standard pull confirmation")
	}
	release, err := db.LockHistory()
	if err != nil {
		return err
	}
	defer release()

	tx := db.Engine.NewSession()
	defer tx.Close()
	if err := tx.Begin(); err != nil {
		return err
	}
	defer tx.Rollback()
	review, err := loadPullReviewContext(tx, userID, 1, bannerID)
	if err != nil {
		return err
	}
	changes, err := review.metadata.bannerTargetChanges(tx, userID, 1, review.now)
	if err != nil {
		return err
	}
	// Evaluate the selected target exactly as in the preview. Save it and
	// the explicit confirmation in one transaction or leave both unchanged.
	if confirmed {
		review.overlay.targets[id] = targetID
	}
	history := review.metadata.newBannerTargetHistory(1, changes[bannerID], review.pulls)
	for _, pull := range review.pulls {
		rank := review.metadata.recordedRank(pull)
		result := history.observe(pull, rank, review.now, review.metadata, review.overlay, nil)
		if pull.Id != id || pull.Timestamp != timestamp || pull.ItemId != targetID || result.targetID != targetID {
			continue
		}
		if (confirmed && !result.canConfirmNoGuarantee) || (!confirmed && !result.noGuaranteeConfirmed) {
			break
		}
		confirmation := db.HistoryStandardNoGuarantee{UserID: userID, RecordID: id, BannerID: bannerID, Timestamp: timestamp, TargetID: targetID}
		key := confirmation.SettingKey()
		if _, err := tx.Where("key = ?", key).Delete(new(model.Setting)); err != nil {
			return err
		}
		if confirmed {
			targetKey := db.PullTargetSettingsPrefix(userID) + recordID
			if _, err := tx.Where("key = ?", targetKey).Delete(new(model.Setting)); err != nil {
				return err
			}
			if _, err := tx.Insert(&model.Setting{Key: targetKey, Value: strconv.FormatInt(targetID, 10)}); err != nil {
				return err
			}
			if _, err := tx.Insert(&model.Setting{Key: key, Value: confirmation.SettingValue()}); err != nil {
				return err
			}
		}
		return tx.Commit()
	}
	return errors.New("Standard pull is no longer eligible for this confirmation")
}

type pullReviewContext struct {
	metadata pullMetadata
	pulls    []model.Record
	overlay  pullTargetOverlay
	now      int64
}

func loadPullReviewContext(tx *xorm.Session, userID, poolType, bannerID int64) (pullReviewContext, error) {
	var user model.User
	found, err := tx.ID(userID).Get(&user)
	if err != nil {
		return pullReviewContext{}, err
	}
	if !found || !db.ValidHistoryIdentity(user.Uid, user.GameServer) {
		return pullReviewContext{}, errors.New("account identity is unavailable")
	}
	var language model.Setting
	if _, err := tx.Where("key = ?", "lang").Get(&language); err != nil {
		return pullReviewContext{}, err
	}
	metadata := loadPullMetadataFor(user, language.Value)
	now := time.Now().Unix()
	apiType := service.APIPoolType(poolType)
	banner := metadata.pools[bannerID]
	if banner.PoolType != apiType || !selectableBanner(poolType, bannerID, metadata.pools) || len(banner.TargetIDs) == 0 {
		return pullReviewContext{}, errors.New("banner roster is unavailable for this procurement type")
	}
	var pulls []model.Record
	if err := tx.Where("user_id = ? AND pool_type = ? AND pool_id = ?", userID, apiType, bannerID).Asc("timestamp", "id", "rowid").Find(&pulls); err != nil {
		return pullReviewContext{}, err
	}
	overlay, err := loadPullTargetOverlay(tx, userID, true)
	if err != nil {
		return pullReviewContext{}, err
	}
	return pullReviewContext{metadata: metadata, pulls: pulls, overlay: overlay, now: now}, nil
}
