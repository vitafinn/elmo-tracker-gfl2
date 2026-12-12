package handler

import (
	"ElmoBeacon/model"
	"cmp"
	"slices"
	"strconv"
	"time"
)

const (
	mysteryBoxPoolType int64 = 8
	// Unix seconds at 10000-01-01T00:00:00Z, beyond the four-digit month format.
	mysteryBoxTimestampLimit int64 = 253402300800
	maxSafeJSONInteger       int64 = 1<<53 - 1
)

type MysteryBoxStats struct {
	Dolls        []MysteryBoxDoll        `json:"dolls"`
	Rewards      []MysteryBoxReward      `json:"rewards"`
	Rarities     []MysteryBoxRarity      `json:"rarities"`
	Months       []MysteryBoxMonth       `json:"months"`
	Gaps         *MysteryBoxGaps         `json:"gaps,omitempty"`
	Recent100    MysteryBoxSample        `json:"recent100"`
	Recent500    MysteryBoxSample        `json:"recent500"`
	UndatedCount int64                   `json:"undatedCount"`
	FiveStarDoll *MysteryBoxFiveStarDoll `json:"fiveStarDoll,omitempty"`
}

type MysteryBoxFiveStarDoll struct {
	ItemID int64  `json:"itemId"`
	Name   string `json:"name"`
}

type MysteryBoxDoll struct {
	ItemID         int64                `json:"itemId"`
	Name           string               `json:"name"`
	Count          int64                `json:"count"`
	LastPulled     int64                `json:"lastPulled"`
	Copies         []MysteryBoxDollCopy `json:"copies"`
	PullsSinceLast *int64               `json:"pullsSinceLast,omitempty"`
}

type MysteryBoxDollCopy struct {
	ID        string `json:"id"`
	Timestamp int64  `json:"timestamp"`
	Gap       *int64 `json:"gap,omitempty"`
}

type MysteryBoxRewardRange struct {
	TotalCount int64              `json:"totalCount"`
	LatestPull int64              `json:"latestPull"`
	Rewards    []MysteryBoxReward `json:"rewards"`
}

type MysteryBoxReward struct {
	ItemID          int64  `json:"itemId"`
	Name            string `json:"name"`
	Rank            int    `json:"rank"`
	Count           int64  `json:"count"`
	Resource        bool   `json:"resource"`
	EstimatedEarned *int64 `json:"estimatedEarned,omitempty"`
	PayoutPerDrop   *int64 `json:"payoutPerDrop,omitempty"`
}

type MysteryBoxRarity struct {
	Rank  int   `json:"rank"`
	Count int64 `json:"count"`
}

type MysteryBoxMonth struct {
	Month     string `json:"month"`
	Pulls     int64  `json:"pulls"`
	FiveStars int64  `json:"fiveStars"`
}

// MysteryBoxGaps summarizes observed completed pull gaps in saved history.
// Each gap counts pulls after one five-star through the next five-star.
type MysteryBoxGaps struct {
	Count    int     `json:"count"`
	Shortest int64   `json:"shortest"`
	Median   float64 `json:"median"`
	Longest  int64   `json:"longest"`
}

type MysteryBoxSample struct {
	Pulls     int64 `json:"pulls"`
	FiveStars int64 `json:"fiveStars"`
	Unknown   int64 `json:"unknown"`
}

// The accumulator receives saved pulls in ascending timestamp, ID, and rowid order.
type mysteryBoxAccumulator struct {
	mysteryBoxRewards
	dolls           map[int64]*MysteryBoxDoll
	lastDollBanner  map[int64]int64
	lastDollPulls   map[[2]int64]int64
	recordedBanners map[int64]struct{}
	bannerPulls     map[int64]int64
	rarityCounts    [6]int64
	months          []MysteryBoxMonth
	undated         int64
	recentTiers     [500]int
	dated           int
	gapPulls        map[int64]int64
	completedGaps   []int64
}

func newMysteryBoxAccumulator(metadata pullMetadata, payouts map[int64]map[int64]int64) *mysteryBoxAccumulator {
	return &mysteryBoxAccumulator{
		mysteryBoxRewards: newMysteryBoxRewards(metadata, payouts),
		dolls:             make(map[int64]*MysteryBoxDoll),
		lastDollBanner:    make(map[int64]int64),
		lastDollPulls:     make(map[[2]int64]int64),
		recordedBanners:   make(map[int64]struct{}),
		bannerPulls:       make(map[int64]int64),
		months:            []MysteryBoxMonth{},
		gapPulls:          make(map[int64]int64),
	}
}

func validPullTimestamp(timestamp int64) bool {
	return timestamp > 0 && timestamp < mysteryBoxTimestampLimit
}

type mysteryBoxRewards struct {
	metadata    pullMetadata
	payouts     map[int64]map[int64]int64
	payoutDrops map[int64]int64
	rewards     map[int64]MysteryBoxReward
}

func newMysteryBoxRewards(metadata pullMetadata, payouts map[int64]map[int64]int64) mysteryBoxRewards {
	return mysteryBoxRewards{
		metadata:    metadata,
		payouts:     payouts,
		payoutDrops: make(map[int64]int64),
		rewards:     make(map[int64]MysteryBoxReward),
	}
}

func (m *mysteryBoxRewards) observeReward(record model.Record) MysteryBoxReward {
	item := m.metadata.items[record.ItemId]
	reward, found := m.rewards[record.ItemId]
	if !found {
		names := itemSearchNames(record.ItemId, m.metadata.items, m.metadata.languages)
		reward = MysteryBoxReward{ItemID: record.ItemId, Name: pullRewardName(record.ItemId, names), Rank: itemGrade(item)}
		switch item.GetType() {
		case 1, 4, 122:
			reward.Resource = true
		}
	}
	reward.Count++
	if amount := m.payouts[record.PoolId][record.ItemId]; reward.Resource && amount > 0 && amount <= maxSafeJSONInteger {
		m.payoutDrops[record.ItemId]++
		if m.payoutDrops[record.ItemId] == 1 {
			reward.EstimatedEarned = &amount
			reward.PayoutPerDrop = &amount
		} else {
			if reward.EstimatedEarned != nil && *reward.EstimatedEarned <= maxSafeJSONInteger-amount {
				total := *reward.EstimatedEarned + amount
				reward.EstimatedEarned = &total
			} else {
				reward.EstimatedEarned = nil
			}
			if reward.PayoutPerDrop != nil && *reward.PayoutPerDrop != amount {
				reward.PayoutPerDrop = nil
			}
		}
	}
	m.rewards[record.ItemId] = reward
	return reward
}

func (m *mysteryBoxAccumulator) observe(record model.Record, tier int) {
	m.recordedBanners[record.PoolId] = struct{}{}
	reward := m.observeReward(record)
	m.rarityCounts[reward.Rank]++
	dated := validPullTimestamp(record.Timestamp)
	if dated {
		m.bannerPulls[record.PoolId]++
	}
	if m.metadata.items[record.ItemId].GetType() == 10 {
		m.observeDoll(record, reward.Name, dated)
	}
	if !dated {
		m.undated++
		return
	}
	gapPulls, hasFiveStar := m.gapPulls[record.PoolId]
	switch tier {
	case 0:
		delete(m.gapPulls, record.PoolId)
	case 5:
		if hasFiveStar {
			m.completedGaps = append(m.completedGaps, gapPulls+1)
		}
		m.gapPulls[record.PoolId] = 0
	default:
		if hasFiveStar {
			m.gapPulls[record.PoolId] = gapPulls + 1
		}
	}

	month := time.Unix(record.Timestamp, 0).UTC().Format("2006-01")
	if len(m.months) == 0 || m.months[len(m.months)-1].Month != month {
		m.months = append(m.months, MysteryBoxMonth{Month: month})
	}
	bucket := &m.months[len(m.months)-1]
	bucket.Pulls++
	if tier == 5 {
		bucket.FiveStars++
	}
	m.recentTiers[m.dated%len(m.recentTiers)] = tier
	m.dated++
}

func (m *mysteryBoxAccumulator) observeDoll(record model.Record, name string, dated bool) {
	doll := m.dolls[record.ItemId]
	if doll == nil {
		doll = &MysteryBoxDoll{ItemID: record.ItemId, Name: name}
		m.dolls[record.ItemId] = doll
	}
	copy := MysteryBoxDollCopy{ID: strconv.FormatUint(record.Id, 10)}
	if dated {
		copy.Timestamp = record.Timestamp
		doll.LastPulled = record.Timestamp
		key := [2]int64{record.PoolId, record.ItemId}
		position := m.bannerPulls[record.PoolId]
		if previous, found := m.lastDollPulls[key]; found {
			gap := position - previous
			copy.Gap = &gap
		}
		m.lastDollPulls[key] = position
		m.lastDollBanner[record.ItemId] = record.PoolId
	}
	doll.Copies = append(doll.Copies, copy)
	doll.Count++
}

func (m *mysteryBoxAccumulator) stats() *MysteryBoxStats {
	stats := &MysteryBoxStats{
		Dolls:        make([]MysteryBoxDoll, 0, len(m.dolls)),
		Rewards:      m.sortedRewards(),
		FiveStarDoll: m.fiveStarDoll(),
		Rarities:     make([]MysteryBoxRarity, 0, 5),
		Months:       m.months,
		Recent100:    m.recent(100),
		Recent500:    m.recent(500),
		UndatedCount: m.undated,
	}
	for rank := 2; rank <= 5; rank++ {
		stats.Rarities = append(stats.Rarities, MysteryBoxRarity{Rank: rank, Count: m.rarityCounts[rank]})
	}
	if unknown := m.rarityCounts[0]; unknown > 0 {
		stats.Rarities = append(stats.Rarities, MysteryBoxRarity{Rank: 0, Count: unknown})
	}
	for _, doll := range m.dolls {
		entry := *doll
		if bannerID, found := m.lastDollBanner[doll.ItemID]; found {
			// Only the banner containing the dated copy has an observed reset.
			position := m.lastDollPulls[[2]int64{bannerID, doll.ItemID}]
			since := m.bannerPulls[bannerID] - position
			entry.PullsSinceLast = &since
		}
		entry.Copies = slices.Clone(doll.Copies)
		slices.SortStableFunc(entry.Copies, func(a, b MysteryBoxDollCopy) int {
			if order := cmp.Compare(b.Timestamp, a.Timestamp); order != 0 {
				return order
			}
			if order := cmp.Compare(len(b.ID), len(a.ID)); order != 0 {
				return order
			}
			return cmp.Compare(b.ID, a.ID)
		})
		stats.Dolls = append(stats.Dolls, entry)
	}
	slices.SortFunc(stats.Dolls, func(a, b MysteryBoxDoll) int {
		if order := cmp.Compare(b.Count, a.Count); order != 0 {
			return order
		}
		return cmp.Compare(a.ItemID, b.ItemID)
	})
	if count := len(m.completedGaps); count > 0 {
		slices.Sort(m.completedGaps)
		stats.Gaps = &MysteryBoxGaps{
			Count:    count,
			Shortest: m.completedGaps[0],
			Median:   (float64(m.completedGaps[(count-1)/2]) + float64(m.completedGaps[count/2])) / 2,
			Longest:  m.completedGaps[count-1],
		}
	}
	return stats
}

func (m *mysteryBoxRewards) sortedRewards() []MysteryBoxReward {
	rewards := make([]MysteryBoxReward, 0, len(m.rewards))
	for _, reward := range m.rewards {
		if m.payoutDrops[reward.ItemID] != reward.Count {
			reward.EstimatedEarned = nil
			reward.PayoutPerDrop = nil
		}
		rewards = append(rewards, reward)
	}
	slices.SortFunc(rewards, func(a, b MysteryBoxReward) int {
		if order := cmp.Compare(b.Count, a.Count); order != 0 {
			return order
		}
		return cmp.Compare(a.ItemID, b.ItemID)
	})
	return rewards
}

func (m *mysteryBoxAccumulator) fiveStarDoll() *MysteryBoxFiveStarDoll {
	for id := range m.recordedBanners {
		if m.metadata.pools[id].PoolType != mysteryBoxPoolType {
			return nil
		}
	}
	var soleItemID int64
	for _, banner := range m.metadata.pools {
		if banner.PoolType != mysteryBoxPoolType {
			continue
		}
		hasFiveStar := false
		for itemID, tier := range banner.BoxTiers {
			if tier != 5 {
				continue
			}
			if soleItemID != 0 && soleItemID != itemID {
				return nil
			}
			soleItemID = itemID
			hasFiveStar = true
		}
		if !hasFiveStar {
			return nil
		}
	}
	if soleItemID == 0 || m.metadata.items[soleItemID].GetType() != 10 {
		return nil
	}
	names := itemSearchNames(soleItemID, m.metadata.items, m.metadata.languages)
	if len(names) == 0 {
		return nil
	}
	return &MysteryBoxFiveStarDoll{ItemID: soleItemID, Name: names[0]}
}

func (m *mysteryBoxAccumulator) recent(limit int) MysteryBoxSample {
	count := min(limit, m.dated)
	sample := MysteryBoxSample{Pulls: int64(count)}
	for i := m.dated - count; i < m.dated; i++ {
		switch m.recentTiers[i%len(m.recentTiers)] {
		case 5:
			sample.FiveStars++
		case 0:
			sample.Unknown++
		}
	}
	return sample
}
