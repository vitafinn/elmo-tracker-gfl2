package handler

import (
	"ElmoBeacon/model"
	"ElmoBeacon/service"
	"time"
)

// These are historical lookup windows only. Never add them to the live lineup,
// infer a banner from a date alone, or change the ID saved in a pull or CSV.
type limitedPeriod struct {
	poolType, featured, start, end int64
}

// International launch rotations. See POOL_SUPPORT.md for the two sources.
// Keep full IDs: 1033001 is Ullrid, while 33001 is a different doll. Four
// six-digit IDs were reused later, sometimes for a different procurement type.
// Calendar days guard the early rotations without claiming exact opening hours.
var launchPeriods = func() map[int64]limitedPeriod {
	day := func(y int, m time.Month, d int) int64 { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() }
	dec3, dec26, jan16, feb6 := day(2024, 12, 3), day(2024, 12, 26), day(2025, 1, 16), day(2025, 2, 6)
	const lastSecond = 24*60*60 - 1
	return map[int64]limitedPeriod{
		1031001: {3, 1039, dec3, dec26 + lastSecond},
		1032001: {4, 10393, dec3, dec26 + lastSecond},
		1033001: {3, 1037, dec3, dec26 + lastSecond},
		1034001: {4, 10373, dec3, dec26 + lastSecond},
		1023001: {3, 1034, dec26, jan16 + lastSecond},
		1024001: {4, 10343, dec26, jan16 + lastSecond},
		103001:  {3, 1025, dec26, jan16 + lastSecond},
		102001:  {4, 11038, dec26, jan16 + lastSecond},
		1019001: {3, 1033, jan16, feb6 + lastSecond},
		1020001: {4, 10333, jan16, feb6 + lastSecond},
		106001:  {3, 1032, jan16, feb6 + lastSecond},
		105001:  {4, 11053, jan16, feb6 + lastSecond},
	}
}()

// Regional differences in the public client tables, in seconds from UTC.
var limitedServerOffset = map[string]int64{"us": -4 * 3600, "intl": 0, "tw": 8 * 3600, "jp": 9 * 3600, "kr": 9 * 3600}

// Launch suffixes apply to every pull in the exact doll or weapon rotation,
// including off-banner pulls. Later runs may reuse the ID.
func (m pullMetadata) bannerForPull(record model.Record) service.GachaPoolInfo {
	banner := m.resolveBanner(record)
	period, ok := launchPeriods[record.PoolId]
	if !ok || record.PoolType != period.poolType || banner.PoolType != period.poolType {
		return banner
	}
	offset, supported := limitedServerOffset[m.gameServer]
	if !supported || !validPullTimestamp(record.Timestamp) || record.Timestamp+offset < period.start || record.Timestamp+offset > period.end {
		return banner
	}
	if _, featured := banner.UpItem[period.featured]; !featured {
		return banner
	}
	switch record.PoolId {
	case 103001, 102001, 1019001, 1020001: // Tololo and Mosin-Nagant rotations
		banner.DisplaySuffix = " β"
	case 106001, 105001: // Daiyan rotations
		banner.DisplaySuffix = " α"
	}
	return banner
}

func (m pullMetadata) resolveBanner(record model.Record) service.GachaPoolInfo {
	current := m.pools[record.PoolId]
	if record.PoolType != 3 && record.PoolType != 4 {
		return current
	}
	if bannerIsActive(current, record.Timestamp) && len(current.UpItem) > 0 && current.PoolType == record.PoolType {
		return current
	}
	if offset, ok := limitedServerOffset[m.gameServer]; ok && validPullTimestamp(record.Timestamp) {
		period, launch := launchPeriods[record.PoolId]
		if !launch || record.Timestamp+offset < period.start || record.Timestamp+offset > period.end {
			period = archivedPeriods[record.PoolId]
		}
		if period.poolType == record.PoolType && period.start <= record.Timestamp+offset && record.Timestamp+offset <= period.end {
			return service.GachaPoolInfo{PoolType: period.poolType, StartTime: period.start - offset, EndTime: period.end - offset, UpItem: map[int64]struct{}{period.featured: {}}}
		}
	}
	// Do not show a later rotation's name or use it as rarity evidence.
	if current.PoolType != record.PoolType || (current.StartTime != 0 || current.EndTime != 0) && !bannerIsActive(current, record.Timestamp) {
		return service.GachaPoolInfo{}
	}
	return current
}
