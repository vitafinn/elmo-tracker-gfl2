package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/service"
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"xorm.io/xorm"
)

const (
	standardBannerID    = 1001
	unknownBannerTarget = -1
	deleteBannerTarget  = -2
)

type BannerTargets struct {
	BannerID       int64                `json:"bannerId"`
	Name           string               `json:"name"`
	Status         string               `json:"status"`
	EndTime        int64                `json:"endTime"`
	Options        []BannerTargetOption `json:"options"`
	Changes        []BannerTargetChange `json:"changes"`
	Wins           int                  `json:"wins"`
	Losses         int                  `json:"losses"`
	Guaranteed     int                  `json:"guaranteed"`
	Unknown        int                  `json:"unknown"`
	Unselected     int                  `json:"unselected"`
	BeforeSelector int                  `json:"beforeSelector"`
	Results        []BannerTargetResult `json:"results"`
}

type BannerTargetOption struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Copies int    `json:"copies"`
	Kind   string `json:"kind"`
}

type BannerTargetChange struct {
	Effective int64 `json:"effective"`
	TargetID  int64 `json:"targetId"`
}

type BannerTargetResult struct {
	RecordID              string `json:"recordId"`
	ItemID                int64  `json:"itemId"`
	Reviewed              bool   `json:"reviewed"`
	Eligible              bool   `json:"eligible"`
	Timestamp             int64  `json:"timestamp"`
	Name                  string `json:"name"`
	TargetID              int64  `json:"targetId"`
	Outcome               string `json:"outcome"`
	CanConfirmNoGuarantee bool   `json:"canConfirmNoGuarantee"`
	NoGuaranteeConfirmed  bool   `json:"noGuaranteeConfirmed"`
}

func selectablePool(poolType int64) bool {
	return poolType == 1 || poolType == 6 || poolType == 7 ||
		poolType == service.ReunionDolls || poolType == service.ReunionWeapons
}

func selectableBanner(poolType, bannerID int64, pools map[int64]service.GachaPoolInfo) bool {
	if bannerID <= 0 || !selectablePool(poolType) {
		return false
	}
	if poolType == 1 {
		banner := pools[bannerID]
		return bannerID == standardBannerID || banner.PoolType == 1 && len(banner.TargetIDs) > 0
	}
	return service.DisplayPoolType(service.APIPoolType(poolType), bannerID, pools) == poolType
}

func bannerTargetSettingsPrefix(userID int64) string {
	return fmt.Sprintf("bannerTarget:%d:", userID)
}

func (m pullMetadata) bannerTargetChanges(tx *xorm.Session, userID, poolType, now int64) (map[int64][]BannerTargetChange, error) {
	pools := m.pools
	prefix := bannerTargetSettingsPrefix(userID)
	var settings []model.Setting
	if err := tx.Where("key LIKE ?", prefix+"%").Find(&settings); err != nil {
		return nil, err
	}
	values := make(map[int64]map[int64]int64)
	for _, setting := range settings {
		key, ok := strings.CutPrefix(setting.Key, prefix)
		if !ok {
			continue
		}
		bannerText, effectiveText, _ := strings.Cut(key, ":")
		bannerID, validBanner := targetSettingInt(bannerText)
		effective, validEffective := targetSettingInt(effectiveText)
		if !validBanner || !validEffective || !validPullTimestamp(effective) || effective > now || !selectableBanner(poolType, bannerID, pools) {
			continue
		}
		if beforeStandardSelector(m.gameServer, poolType, effective) {
			continue
		}
		banner := pools[bannerID]
		if banner.PoolType != 0 && banner.PoolType != service.APIPoolType(poolType) ||
			poolType != 1 && !withinTargetPeriod(banner, effective) {
			continue
		}
		targetID, validTarget := targetSettingInt(setting.Value)
		if !validTarget || targetID < unknownBannerTarget || targetID > 0 && !slices.Contains(banner.TargetIDs, targetID) {
			targetID = unknownBannerTarget
		}
		if values[bannerID] == nil {
			values[bannerID] = make(map[int64]int64)
		}
		if previous, exists := values[bannerID][effective]; exists && previous != targetID {
			targetID = unknownBannerTarget
		}
		values[bannerID][effective] = targetID
	}
	changes := make(map[int64][]BannerTargetChange, len(values))
	for bannerID, timeline := range values {
		for effective, targetID := range timeline {
			changes[bannerID] = append(changes[bannerID], BannerTargetChange{Effective: effective, TargetID: targetID})
		}
		slices.SortFunc(changes[bannerID], func(a, b BannerTargetChange) int {
			return cmp.Compare(a.Effective, b.Effective)
		})
	}
	return changes, nil
}

func targetSettingInt(text string) (int64, bool) {
	value, err := strconv.ParseInt(text, 10, 64)
	return value, err == nil && strconv.FormatInt(value, 10) == text
}

func withinTargetPeriod(banner service.GachaPoolInfo, effective int64) bool {
	return (!validPullTimestamp(banner.StartTime) || banner.StartTime <= effective) &&
		(!validPullTimestamp(banner.EndTime) || effective <= banner.EndTime)
}

func (a *App) GetBannerTargets(userID int64, poolType int64, lang string) ([]BannerTargets, error) {
	if userID <= 0 || poolType != service.Exclusive && !selectablePool(poolType) {
		return nil, errors.New("invalid account or procurement type")
	}
	tx := db.Engine.NewSession()
	defer tx.Close()
	if err := tx.Begin(); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var user model.User
	found, err := tx.ID(userID).Get(&user)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, errors.New("user not found")
	}
	metadata := loadPullMetadataFor(user, lang)
	now := time.Now().Unix()
	if poolType == service.Exclusive {
		roster, err := metadata.exclusiveBannerTargets(tx, userID, now)
		if err != nil {
			return nil, err
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return []BannerTargets{roster}, nil
	}
	changes, err := metadata.bannerTargetChanges(tx, userID, poolType, now)
	if err != nil {
		return nil, err
	}
	apiType := service.APIPoolType(poolType)
	var records []model.Record
	if err := tx.Where("user_id = ? AND pool_type = ?", userID, apiType).Asc("timestamp", "id", "rowid").Find(&records); err != nil {
		return nil, err
	}
	overlay, err := loadPullTargetOverlay(tx, userID, true)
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
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return metadata.summarizeBannerTargets(poolType, now, records, changes, annotations, overlay), nil
}

func (m pullMetadata) summarizeBannerTargets(poolType, now int64, records []model.Record, changes map[int64][]BannerTargetChange, annotations map[string]string, overlay pullTargetOverlay) []BannerTargets {
	apiType := service.APIPoolType(poolType)
	periods := make(map[int64][]model.Record)
	for id, banner := range m.pools {
		permanentStandard := poolType == 1 && id == standardBannerID
		if banner.PoolType == apiType && selectableBanner(poolType, id, m.pools) &&
			(permanentStandard || !validPullTimestamp(banner.StartTime) || banner.StartTime <= now) {
			periods[id] = nil
		}
	}
	for _, record := range records {
		if record.PoolType == apiType && (selectableBanner(poolType, record.PoolId, m.pools) ||
			beforeStandardSelector(m.gameServer, record.PoolType, record.Timestamp) && m.recordedRank(record) == 5) {
			periods[record.PoolId] = append(periods[record.PoolId], record)
		}
	}
	result := make([]BannerTargets, 0, len(periods))
	for id, pulls := range periods {
		banner := m.pools[id]
		if banner.PoolType != apiType {
			banner = service.GachaPoolInfo{}
		}
		readout := BannerTargets{
			BannerID: id, Name: m.bannerName(banner), Status: "unknown",
			Options: []BannerTargetOption{}, Changes: append([]BannerTargetChange{}, changes[id]...), Results: []BannerTargetResult{},
		}
		if poolType == 1 && id == standardBannerID && banner.PoolType == 1 {
			readout.Status = "active"
		} else {
			if validPullTimestamp(banner.EndTime) {
				readout.EndTime = banner.EndTime
				if now > banner.EndTime {
					readout.Status = "expired"
				}
			}
			if bannerIsActive(banner, now) {
				readout.Status = "active"
			}
		}
		copies := make(map[int64]int)
		for _, record := range pulls {
			copies[record.ItemId]++
		}
		seen := make(map[int64]bool)
		for _, targetID := range banner.TargetIDs {
			if seen[targetID] {
				continue
			}
			seen[targetID] = true
			readout.Options = append(readout.Options, BannerTargetOption{
				ID: targetID, Name: m.targetRewardName(targetID), Copies: copies[targetID],
				Kind: targetKind(m.items[targetID].GetType()),
			})
		}
		history := m.newBannerTargetHistory(poolType, readout.Changes, pulls)
		for _, record := range pulls {
			rank := m.recordedRank(record)
			row := history.observe(record, rank, now, m, overlay, annotations)
			if rank == 5 {
				readout.addResult(m.displayTargetResult(record, row))
			}
		}
		result = append(result, readout)
	}
	slices.SortFunc(result, func(a, b BannerTargets) int {
		ma, mb := m.pools[a.BannerID], m.pools[b.BannerID]
		return compareBannerOrder(a.Status, ma.Priority, ma.StartTime, a.BannerID, b.Status, mb.Priority, mb.StartTime, b.BannerID)
	})
	return result
}

func (m pullMetadata) targetRewardName(id int64) string {
	return pullRewardName(id, itemSearchNames(id, m.items, m.languages))
}

func targetKind(itemType int64) string {
	switch itemType {
	case 10:
		return "doll"
	case 20:
		return "weapon"
	default:
		return "unknown"
	}
}

func (b *BannerTargets) addResult(result BannerTargetResult) {
	b.Results = append(b.Results, result)
	switch result.Outcome {
	case "win":
		b.Wins++
	case "loss":
		b.Losses++
	case "initial", "guaranteed":
		b.Guaranteed++
	case "unselected":
		b.Unselected++
	case "unknown":
		b.Unknown++
	case beforeSelectorOutcome:
		b.BeforeSelector++
	}
}
