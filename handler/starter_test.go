package handler

import (
	"ElmoBeacon/model"
	"ElmoBeacon/service"
	"encoding/csv"
	"math"
	"slices"
	"strings"
	"testing"
)

func TestStarterHistoryWithLegacyFallback(t *testing.T) {
	engine, user := newPullTestUser(t)
	rows := []model.Record{
		{Id: 101, UserId: user.Id, PoolType: 5, PoolId: 4101, ItemId: 1021, Timestamp: 105},
		{Id: 102, UserId: user.Id, PoolType: 5, PoolId: 4101, ItemId: 1021, Timestamp: 106},
		{Id: 103, UserId: user.Id, PoolType: 2, PoolId: 1101, ItemId: 10001, Timestamp: 107},
		{Id: 104, UserId: user.Id, PoolType: 10, PoolId: 7001, ItemId: 10001, Timestamp: 108},
		{Id: 105, UserId: user.Id + 1, PoolType: 5, PoolId: 4101, ItemId: 1021, Timestamp: 109},
	}
	for i := 1; i <= 50; i++ {
		item := int64(10101)
		if i == 4 {
			item = 1021
		}
		rows = append(rows, model.Record{Id: uint64(i), UserId: user.Id, PoolType: 5, PoolId: 4001, ItemId: item, Timestamp: int64(100 + i)})
	}
	if _, err := engine.Insert(&rows); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	navigation, err := app.GetPoolNavigation(user.Id)
	if err != nil {
		t.Fatal(err)
	}
	for _, category := range []int64{2, 5, 10, service.Exclusive} {
		if !slices.ContainsFunc(navigation, func(item PoolNavigationItem) bool { return item.PoolType == category && !item.Unused }) {
			t.Errorf("sidebar missing used category %d: %+v", category, navigation)
		}
	}
	beginner, err := app.GetPoolInfo(user.Id, 5)
	if err != nil || beginner.TotalCount != 50 || beginner.Rank3Count != 49 || beginner.Rank5Count != 1 || beginner.StarterUncertain || beginner.Rank5UpAvg != 0 || len(beginner.RecordList) != 1 || beginner.RecordList[0].Count != 4 || beginner.StoredCount != 46 {
		t.Fatalf("beginner at cap with an early five-star: %+v, %v", beginner, err)
	}
	exclusive, err := app.GetPoolInfo(user.Id, service.Exclusive)
	if err != nil || exclusive.TotalCount != 2 || exclusive.Rank5Count != 2 || exclusive.StarterUncertain || len(exclusive.RecordList) != 2 || exclusive.RecordList[0].Count != 1 || exclusive.RecordList[0].PoolType != service.Exclusive {
		t.Fatalf("exclusive summary: %+v, %v", exclusive, err)
	}
	for _, tc := range []struct {
		category, banner int64
		total            int
	}{{5, 4001, 50}, {service.Exclusive, 4101, 2}, {service.Exclusive, 4001, 0}, {5, 4101, 0}} {
		page, err := app.GetBannerRecordedPulls(user.Id, tc.category, tc.banner, "", 1)
		if err != nil || page.Total != tc.total || len(page.Records) != tc.total {
			t.Fatalf("banner detail %d/%d: total=%d rows=%d, %v", tc.category, tc.banner, page.Total, len(page.Records), err)
		}
	}
	detail, err := app.GetItemHistory(user.Id, 1021)
	if err != nil || len(detail) != 3 || detail[0].PoolType != 5 || detail[1].PoolType != service.Exclusive || detail[2].PoolType != service.Exclusive {
		t.Fatalf("reward detail: %+v, %v", detail, err)
	}
	for _, tc := range []struct {
		category int64
		rank     int
	}{{2, 5}, {10, 0}} {
		page, err := app.GetFilteredHistory(user.Id, HistoryFilter{PoolType: tc.category}, 1)
		if err != nil || page.Total != 1 || len(page.Records) != 1 || page.Records[0].PoolType != tc.category || page.Records[0].Rank != tc.rank {
			t.Fatalf("legacy category %d history: %+v, %v", tc.category, page, err)
		}
	}
	roster, err := app.GetBannerTargets(user.Id, service.Exclusive, "en")
	if err != nil || len(roster) != 1 || len(roster[0].Options) != 8 || roster[0].Options[0].ID != 1021 || roster[0].Options[0].Copies != 2 || len(roster[0].Results) != 0 || len(roster[0].Changes) != 0 {
		t.Fatalf("exclusive fallback roster: %+v, %v", roster, err)
	}
	for _, save := range []bool{false, true} {
		if _, err := app.ReviewPullTargets(user.Id, service.Exclusive, 4101, []string{"101"}, 1021, save); err == nil || err.Error() != "invalid pull target review" {
			t.Fatalf("exclusive review (save=%v): %v", save, err)
		}
	}
	if err := app.SetSelectorOutcome(user.Id, "101", "win"); err == nil {
		t.Fatal("exclusive pull accepted a selector outcome")
	}
	if _, err := engine.Insert(&model.Record{Id: 51, UserId: user.Id, PoolType: 5, PoolId: 4001, ItemId: 10101, Timestamp: 151}); err != nil {
		t.Fatal(err)
	}
	beginner, err = app.GetPoolInfo(user.Id, 5)
	if err != nil || beginner.TotalCount != 51 || !beginner.StarterUncertain {
		t.Fatalf("beginner past cap: %+v, %v", beginner, err)
	}
}

func TestStarterCapAndMultipleDrops(t *testing.T) {
	for _, tc := range []struct {
		name   string
		drops  map[int]int64
		counts []int64
	}{
		{name: "no five-star"},
		{name: "first on pull 50", drops: map[int]int64{50: 1021}, counts: []int64{50}},
		{name: "multiple dolls", drops: map[int]int64{7: 1021, 50: 1025}, counts: []int64{43, 7}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine, user := newPullTestUser(t)
			banners := targetBannerFixture(uint64(service.BeginnerBannerID), 5, 41, 100, 200, 1021, 1025)
			banners = append(banners, targetBannerFixture(uint64(service.ExclusiveBannerID), 5, 42, 100, 200, 1021, 1025)...)
			writePullTable(t, user, "GachaData", banners)
			rows := []model.Record{{Id: 101, UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: 1021, Timestamp: 130}}
			for i := 1; i <= 50; i++ {
				item := int64(10101)
				if drop, ok := tc.drops[i]; ok {
					item = drop
				}
				rows = append(rows,
					model.Record{Id: uint64(2*i - 1), UserId: user.Id, PoolType: 5, PoolId: service.BeginnerBannerID, ItemId: item, Timestamp: int64(100 + i)},
					model.Record{Id: uint64(2 * i), UserId: user.Id, PoolType: 5, PoolId: service.ExclusiveBannerID, ItemId: item, Timestamp: int64(100 + i)},
				)
			}
			if _, err := engine.Insert(&rows); err != nil {
				t.Fatal(err)
			}
			app := NewApp()
			for _, category := range []int64{5, service.Exclusive} {
				info, err := app.GetPoolInfo(user.Id, category)
				if err != nil || info.TotalCount != 50 || info.Rank5Count != int64(len(tc.drops)) || info.StarterUncertain != (len(tc.drops) == 0) || info.TargetAttempts != 0 || info.TargetWins != 0 {
					t.Fatalf("category %d summary: %+v, %v", category, info, err)
				}
				var counts []int64
				for _, rec := range info.RecordList {
					if rec.PoolType != category || rec.Outcome != "" || rec.TargetKnown || rec.SequenceEstimated {
						t.Errorf("category %d unexpected 5★ evidence: %+v", category, rec)
					}
					counts = append(counts, rec.Count)
				}
				if !slices.Equal(counts, tc.counts) {
					t.Errorf("category %d 5★ counts %v, want %v", category, counts, tc.counts)
				}
			}
			rosters, err := app.GetBannerTargets(user.Id, service.Exclusive, "en")
			if err != nil || len(rosters) != 1 {
				t.Fatalf("Exclusive roster: %+v, %v", rosters, err)
			}
			roster := rosters[0]
			var copies int
			for _, option := range roster.Options {
				copies += option.Copies
			}
			if copies != len(tc.drops) || len(roster.Results) != 0 || len(roster.Changes) != 0 {
				t.Fatalf("Exclusive copies or target evidence: %+v", roster)
			}
		})
	}
}

func TestStandardSummaryCountsAcrossTargetChange(t *testing.T) {
	engine, user := newPullTestUser(t)
	const at, doll, weapon = standardSelectorUSStart, 1015, 11016
	const bannerID = 1001
	writePullTable(t, user, "GachaData", targetBannerFixture(bannerID, 1, 41, 0, 0, doll, weapon))
	insertLegacyBannerTargets(t, engine, user.Id, bannerID,
		BannerTargetChange{at, doll}, BannerTargetChange{at + 3, weapon}, BannerTargetChange{at + 7, 0})
	rows := []model.Record{
		{Id: 1, UserId: user.Id, PoolType: 1, PoolId: bannerID, ItemId: doll, Timestamp: at - 1},
		{Id: 2, UserId: user.Id, PoolType: 1, PoolId: bannerID, ItemId: weapon, Timestamp: at},
		{Id: 3, UserId: user.Id, PoolType: 1, PoolId: bannerID, ItemId: doll, Timestamp: at + 1},
		{Id: 4, UserId: user.Id, PoolType: 1, PoolId: bannerID, ItemId: doll, Timestamp: at + 2},
		{Id: 5, UserId: user.Id, PoolType: 1, PoolId: bannerID, ItemId: weapon, Timestamp: at + 3},
		{Id: 6, UserId: user.Id, PoolType: 1, PoolId: bannerID, ItemId: weapon, Timestamp: at + 4},
		{Id: 7, UserId: user.Id, PoolType: 1, PoolId: 1999, ItemId: doll, Timestamp: at + 5},
		{Id: 8, UserId: user.Id, PoolType: 5, PoolId: service.ExclusiveBannerID, ItemId: doll, Timestamp: at + 6},
		{Id: 9, UserId: user.Id, PoolType: 1, PoolId: bannerID, ItemId: doll, Timestamp: at + 7},
	}
	if _, err := engine.Insert(&rows); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	info, err := app.GetPoolInfo(user.Id, 1)
	if err != nil || info.TotalCount != 8 || info.Rank5Count != 8 || info.TargetWins != 2 || info.TargetAttempts != 3 || info.UnknownOutcomes != 2 || info.BeforeSelectorCount != 1 {
		t.Fatalf("Standard overview: %+v, %v", info, err)
	}
	var outcomes []string
	for _, record := range info.RecordList {
		outcomes = append(outcomes, record.Outcome)
	}
	if want := []string{"unselected", "unknown", "win", "unknown", "win", "guaranteed", "loss", "beforeSelector"}; !slices.Equal(outcomes, want) {
		t.Fatalf("Standard outcomes: %v, want %v", outcomes, want)
	}
	for _, across := range []bool{false, true} {
		unknown, err := app.GetFilteredHistory(user.Id, HistoryFilter{PoolType: 1, AcrossPools: across, Outcome: "unknown"}, 1)
		if err != nil || int64(unknown.Total) != info.UnknownOutcomes || len(unknown.Records) != 2 || unknown.Records[0].ID != "7" || unknown.Records[0].Outcome != "unknown" || unknown.Records[0].TargetID != unknownBannerTarget {
			t.Fatalf("Standard unknown filter across=%t: %+v, %v", across, unknown, err)
		}
	}
	rosters, err := app.GetBannerTargets(user.Id, 1, "en")
	if err != nil || len(rosters) != 1 || len(rosters[0].Results) != 7 {
		t.Fatalf("Standard target results: %+v, %v", rosters, err)
	}
	for i, want := range []int64{unknownBannerTarget, doll, doll, doll, weapon, weapon, 0} {
		row := rosters[0].Results[i]
		if row.TargetID != want {
			t.Errorf("target for pull %s = %d, want %d", row.RecordID, row.TargetID, want)
		}
	}
}

func TestStarterNavigationRollover(t *testing.T) {
	pools := map[int64]service.GachaPoolInfo{
		4001: {PoolType: 5, StartTime: 100, EndTime: 200},
		4101: {PoolType: 5, StartTime: 201, EndTime: 300},
		4102: {PoolType: 5, StartTime: 301, EndTime: 400},
	}
	for _, tc := range []struct {
		now     int64
		visible []int64
	}{
		{99, nil}, {100, []int64{5}}, {200, []int64{5}},
		{201, []int64{service.Exclusive}}, {300, []int64{service.Exclusive}}, {301, nil},
	} {
		var visible []int64
		for _, item := range buildPoolNavigation([]int64{5}, nil, pools, tc.now) {
			if !item.Unused {
				visible = append(visible, item.PoolType)
			}
		}
		if !slices.Equal(visible, tc.visible) {
			t.Errorf("time %d: visible = %v, want %v", tc.now, visible, tc.visible)
		}
	}
}

func TestStarterRejectsInvalidMetadata(t *testing.T) {
	record := model.Record{PoolType: 5, PoolId: 4101, ItemId: 9999, Timestamp: 150}
	for _, tc := range []struct {
		name   string
		banner service.GachaPoolInfo
		rank   int
		valid  bool
	}{
		{"valid", service.GachaPoolInfo{PoolType: 5, StartTime: 100, EndTime: 150}, 5, true},
		{"missing", service.GachaPoolInfo{}, 4, true},
		{"unknown rarity", service.GachaPoolInfo{}, 0, false},
		{"expired before pull", service.GachaPoolInfo{PoolType: 5, StartTime: 100, EndTime: 149}, 5, false},
		{"reversed dates", service.GachaPoolInfo{PoolType: 5, StartTime: 200, EndTime: 100}, 5, false},
		{"partial dates", service.GachaPoolInfo{PoolType: 5, EndTime: 200}, 5, false},
		{"wrong category", service.GachaPoolInfo{PoolType: 3}, 5, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := verifiedStarterPull(record, tc.banner, tc.rank, 150); got != tc.valid {
				t.Errorf("verifiedStarterPull = %v, want %v", got, tc.valid)
			}
		})
	}
	if verifiedStarterPull(record, service.GachaPoolInfo{}, 5, 149) {
		t.Fatal("accepted a future pull")
	}
	engine, user := newPullTestUser(t)
	metadata := pullMetadata{pools: map[int64]service.GachaPoolInfo{
		4101: {PoolType: 3, NameID: 1, TargetIDs: []int64{9999}, UpItem: map[int64]struct{}{9999: {}}},
	}, languages: []map[int64]string{{1: "Conflicting banner"}}}
	if row := metadata.recordedPull(record, nil); row.Rank != 0 || row.BannerName != "" {
		t.Fatalf("starter detail trusted conflicting banner metadata: %+v", row)
	}
	record.Id, record.UserId = 1, user.Id
	if _, err := engine.Insert(&record); err != nil {
		t.Fatal(err)
	}
	tx := engine.NewSession()
	defer tx.Close()
	page, err := queryHistory(tx, user.Id, HistoryFilter{PoolType: service.Exclusive}, 1, historyMetadata{pullMetadata: metadata})
	if err != nil || page.Coverage.UnknownRank != 1 || len(page.Banners) != 1 || page.Banners[0].Name != "" {
		t.Fatalf("starter coverage trusted conflicting banner metadata: %+v, %v", page, err)
	}
	metadata.pools[4101] = service.GachaPoolInfo{PoolType: 5, StartTime: 200, EndTime: 100, TargetIDs: []int64{0, -1, 1029, 1029}}
	roster, err := metadata.exclusiveBannerTargets(tx, user.Id, 150)
	if err != nil || roster.EndTime != 0 || roster.Status != "unknown" || len(roster.Options) != 1 || roster.Options[0].ID != 1029 {
		t.Fatalf("exclusive roster with invalid metadata: %+v, %v", roster, err)
	}
}

func TestStarterFilteredPageSizesAndCSV(t *testing.T) {
	engine, user := newPullTestUser(t)
	var records []model.Record
	for i := 1; i <= 55; i++ {
		records = append(records, model.Record{Id: uint64(i), UserId: user.Id, PoolType: 5, PoolId: 4101, ItemId: 1021, Timestamp: int64(i)})
	}
	records = append(records, model.Record{Id: 56, UserId: user.Id, PoolType: 5, PoolId: 4001, ItemId: 1021, Timestamp: 56})
	if _, err := engine.Insert(&records); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	for _, rank := range []int{0, 5} {
		for _, tc := range []struct {
			size, requested, pageSize, page, count int
			firstID                                string
		}{
			{0, 1, 50, 1, 50, "55"},
			{25, -5, 25, 1, 25, "55"},
			{25, 2, 25, 2, 25, "30"},
			{25, math.MaxInt, 25, 3, 5, "5"},
			{50, 2, 50, 2, 5, "5"},
			{100, 2, 100, 1, 55, "55"},
			{200, 1, 200, 1, 55, "55"},
		} {
			filter := HistoryFilter{PoolType: service.Exclusive, Query: "1021", Rank: rank, PageSize: tc.size}
			page, err := app.GetFilteredHistory(user.Id, filter, tc.requested)
			if err != nil || page.Total != 55 || page.PageSize != tc.pageSize || page.Page != tc.page || len(page.Records) != tc.count {
				t.Fatalf("rank=%d size=%d requested=%d: total=%d size=%d page=%d rows=%d, %v", rank, tc.size, tc.requested, page.Total, page.PageSize, page.Page, len(page.Records), err)
			}
			if first := page.Records[0]; first.ID != tc.firstID || first.PoolType != service.Exclusive {
				t.Errorf("rank=%d size=%d requested=%d: first row %+v, want ID %s in Exclusive", rank, tc.size, tc.requested, first, tc.firstID)
			}
		}
		filter := HistoryFilter{PoolType: service.Exclusive, ItemID: 9000, Rank: rank, PageSize: 25}
		empty, err := app.GetFilteredHistory(user.Id, filter, math.MaxInt)
		if err != nil || empty.Total != 0 || empty.Page != 1 || empty.PageSize != 25 || len(empty.Records) != 0 {
			t.Fatalf("empty page at rank %d: %+v, %v", rank, empty, err)
		}
	}
	for _, size := range []int{-1, 1, 51, 201} {
		if _, err := app.GetFilteredHistory(user.Id, HistoryFilter{PoolType: 5, PageSize: size}, 1); err == nil {
			t.Errorf("accepted invalid page size %d", size)
		}
	}
	filter := HistoryFilter{AcrossPools: true, Query: "1021", Rank: 5, PageSize: 25}
	export, err := app.filteredHistory(user.Id, filter, 0)
	if err != nil || len(export.Records) != 56 || export.Total != 56 {
		t.Fatalf("CSV selection: total=%d rows=%d, %v", export.Total, len(export.Records), err)
	}
	var output strings.Builder
	if err := writeHistoryCSV(&output, export.Records); err != nil {
		t.Fatal(err)
	}
	csvRows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(output.String(), "\ufeff"))).ReadAll()
	if err != nil || len(csvRows) != 57 || csvRows[1][1] != "5" || csvRows[1][2] != "'4001" || csvRows[2][1] != "-5" || csvRows[2][2] != "'4101" || csvRows[56][0] != "'1" {
		t.Fatalf("CSV row count or display categories: %d rows, %v", len(csvRows), err)
	}
}
