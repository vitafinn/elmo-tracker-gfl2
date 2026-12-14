package handler

import (
	"ElmoBeacon/model"
	"testing"
)

func TestAcquisitionDoesNotGuessLossFromStandardRoster(t *testing.T) {
	engine, user := newPullTestUser(t)
	// Tololo is on the Standard roster and can also headline limited banners.
	// The only earlier 5★ here comes from a banner missing from the catalog.
	pulls := []model.Record{
		{Id: 1, UserId: user.Id, PoolType: 3, PoolId: 9000001, ItemId: 1025, Timestamp: 1734000000},
		{Id: 2, UserId: user.Id, PoolType: 3, PoolId: 1031001, ItemId: 1001, Timestamp: 1734000001},
		{Id: 3, UserId: user.Id, PoolType: 3, PoolId: 1031001, ItemId: 1039, Timestamp: 1734000002},
	}
	if _, err := engine.Insert(&pulls); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	stats, err := app.GetPoolInfo(user.Id, 3)
	if err != nil || len(stats.RecordList) != 2 || stats.RecordList[1].IsMissing || stats.RecordList[1].Outcome != "unknown" || stats.MissingCount != 0 {
		t.Fatalf("unverified 5★ was treated as a miss: %+v, %v", stats, err)
	}
	copies, err := app.GetItemHistory(user.Id, 1039)
	if err != nil || len(copies) != 1 || copies[0].CostBasis != "bannerUnknown" || copies[0].PreviousLoss != nil || copies[0].AcquisitionCount != 2 {
		t.Fatalf("unverified 5★ inflated a copy's cost: %+v, %v", copies, err)
	}
}

func TestAcquisitionDoesNotLinkReusedWeaponBanner(t *testing.T) {
	rows := []DisplayRecord{
		{ID: "1", ItemID: 11038, PoolType: 4, BannerID: 105001, Count: 42, IsMissing: true, TargetKnown: true, bannerStart: 1737000000},
		{ID: "2", ItemID: 10523, PoolType: 4, BannerID: 105001, Count: 39, TargetKnown: true, bannerStart: 1775120400},
	}
	got := withAcquisitionCosts(rows)[1]
	if got.PreviousLoss != nil || got.AcquisitionCount != 39 || got.CostBasis != "direct" {
		t.Fatalf("weapon loss carried across reused ID: %+v", got)
	}
}

func TestAcquisitionCosts(t *testing.T) {
	makeRecord := func(id string, item, pool, banner, count int64, outcome string, missing, known bool) DisplayRecord {
		return DisplayRecord{ID: id, ItemID: item, PoolType: pool, BannerID: banner, Count: count, Outcome: outcome, IsMissing: missing, TargetKnown: known}
	}
	tests := []struct {
		name   string
		rows   []DisplayRecord
		index  int
		cost   int64
		basis  string
		linked bool
	}{
		{"limited loss plus target", []DisplayRecord{makeRecord("1", 1, 3, 10, 65, "", true, true), makeRecord("2", 2, 3, 10, 60, "", false, true)}, 1, 125, "linked", true},
		{"selector recorded loss sequence", []DisplayRecord{makeRecord("1", 1, -6, 10, 65, "loss", true, false), makeRecord("2", 2, -6, 10, 60, "guaranteed", false, false)}, 1, 125, "recordedLoss", true},
		{"selector expiry isolates", []DisplayRecord{makeRecord("1", 1, -6, 10, 65, "loss", true, false), makeRecord("2", 2, -6, 11, 60, "initial", false, false)}, 1, 60, "direct", false},
		{"unknown is not a loss", []DisplayRecord{makeRecord("1", 1, -6, 10, 65, "unknown", false, false), makeRecord("2", 2, -6, 10, 60, "unknown", false, false)}, 1, 60, "unknown", false},
		{"limited carryover", []DisplayRecord{makeRecord("1", 1, 3, 10, 65, "", true, true), makeRecord("2", 2, 3, 11, 60, "", false, true)}, 1, 125, "carried", true},
		{"unverified presumed loss", []DisplayRecord{makeRecord("1", 1, 3, 10, 65, "unknown", true, false), makeRecord("2", 2, 3, 10, 60, "featured", false, true)}, 1, 60, "bannerUnknown", false},
		{"unverified featured after loss", []DisplayRecord{makeRecord("1", 1, 3, 10, 65, "offBanner", true, true), makeRecord("2", 2, 3, 11, 60, "unknown", false, false)}, 1, 60, "bannerUnknown", false},
		{"weapon loss only follows its own banner", []DisplayRecord{makeRecord("1", 1, 4, 10, 65, "offBanner", true, true), makeRecord("2", 2, 4, 11, 60, "featured", false, true)}, 1, 60, "direct", false},
		{"known weapon loss then feature", []DisplayRecord{makeRecord("1", 1, 4, 10, 65, "offBanner", true, true), makeRecord("2", 2, 4, 10, 60, "featured", false, true)}, 1, 125, "linked", true},
		{"same character not double counted", []DisplayRecord{makeRecord("1", 2, 3, 10, 65, "", true, true), makeRecord("2", 2, 3, 11, 60, "", false, true)}, 1, 60, "direct", false},
		{"no repeated loss", []DisplayRecord{makeRecord("1", 1, 3, 10, 65, "", true, true), makeRecord("2", 2, 3, 10, 60, "", false, true), makeRecord("3", 2, 3, 10, 10, "", false, true)}, 2, 10, "direct", false},
		{"incomplete guarantee", []DisplayRecord{makeRecord("1", 2, 6, 10, 60, "guaranteed", false, false)}, 0, 60, "incomplete", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := withAcquisitionCosts(tt.rows)[tt.index]
			if got.AcquisitionCount != tt.cost || got.CostBasis != tt.basis || (got.PreviousLoss != nil) != tt.linked {
				t.Fatalf("%+v", got)
			}
		})
	}
}
