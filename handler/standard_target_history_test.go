package handler

import (
	"ElmoBeacon/model"
	"ElmoBeacon/service"
	"encoding/csv"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestStandardTargetReviewsOnNewPullsIgnoreLegacyTimeline(t *testing.T) {
	const doll, weapon = 1015, 11016
	const at = standardSelectorUSStart
	metadata := pullMetadata{
		gameServer: "us", verifiedAccount: true,
		pools: map[int64]service.GachaPoolInfo{1001: {PoolType: 1, TargetIDs: []int64{doll, weapon}}},
		ranks: map[int64]int{doll: 5, weapon: 5},
	}
	pulls := []model.Record{
		{Id: 1, PoolType: 1, PoolId: 1001, ItemId: weapon, Timestamp: at},
		{Id: 2, PoolType: 1, PoolId: 1001, ItemId: doll, Timestamp: at + 2},
	}
	changes := map[int64][]BannerTargetChange{1001: {{at, doll}, {at + 1, weapon}}}
	overlay := pullTargetOverlay{targets: map[uint64]int64{1: doll, 2: doll}, legacyRecords: map[uint64]bool{}}
	results := metadata.standardTargetResults(pulls, changes, at+2, overlay)
	if results[pulls[0]].outcome != "loss" || results[pulls[1]].outcome != "guaranteed" {
		t.Fatalf("dated choice interrupted explicit reviews of new pulls: %+v", results)
	}
	delete(overlay.targets, 2)
	results = metadata.standardTargetResults(pulls, changes, at+2, overlay)
	if row := results[pulls[1]]; row.outcome != "unknown" || row.targetID != unknownBannerTarget {
		t.Fatalf("review removal revealed a legacy target on a new pull: %+v", row)
	}
}

func TestUSStandardSelectorIntroduction(t *testing.T) {
	engine, user := newPullTestUser(t)
	app := NewApp()
	const doll, weapon = 1015, 11016
	cutoff := int64(1738627200) // 2025-02-04 00:00 UTC
	writePullTable(t, user, "GachaData", targetBannerFixture(1001, 1, 41, 0, 0, doll, weapon))

	var pulls []model.Record
	for i, item := range []int64{doll, weapon, doll, weapon, doll, doll, weapon, doll, doll} {
		pulls = append(pulls, model.Record{
			Id: uint64(i + 1), UserId: user.Id, PoolType: 1, PoolId: 1001,
			ItemId: item, Timestamp: cutoff + int64(i) - 4,
		})
	}
	pulls = append(pulls,
		model.Record{Id: 10, UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: 1001, Timestamp: cutoff + 5},
		model.Record{Id: 11, UserId: user.Id, PoolType: 3, PoolId: 1001, ItemId: doll, Timestamp: cutoff - 1},
	)
	if _, err := engine.Insert(&pulls); err != nil {
		t.Fatal(err)
	}

	checkBefore := func() {
		t.Helper()
		page, err := app.GetFilteredHistory(user.Id, HistoryFilter{PoolType: 1}, 1)
		if err != nil || page.Total != 10 {
			t.Fatalf("Standard history: %+v, %v", page, err)
		}
		var outcomes []string
		for _, row := range page.Records {
			outcomes = append(outcomes, row.Outcome)
		}
		want := []string{"", "unknown", "unknown", "unknown", "unknown", "unknown", "beforeSelector", "beforeSelector", "beforeSelector", "beforeSelector"}
		if !slices.Equal(outcomes, want) {
			t.Fatalf("Standard history outcomes: %v", outcomes)
		}
		for filter, count := range map[string]int{"beforeSelector": 4, "unknown": 5, "loss": 0, "win": 0, "guaranteed": 0, "unselected": 0} {
			page, err := app.GetFilteredHistory(user.Id, HistoryFilter{PoolType: 1, Outcome: filter}, 1)
			if err != nil || page.Total != count {
				t.Fatalf("%s filter: %+v, %v", filter, page, err)
			}
		}
	}
	checkBefore() // No saved timeline.

	legacy := model.Setting{Key: fmt.Sprintf("bannerTarget:%d:1001:%d", user.Id, cutoff-4), Value: "1015"}
	if _, err := engine.Insert(&legacy); err != nil {
		t.Fatal(err)
	}
	var saved model.Setting
	if found, err := engine.Where("key = ?", legacy.Key).Get(&saved); err != nil || !found || saved.Value != legacy.Value {
		t.Fatalf("legacy target was modified: %+v, %v", saved, err)
	}
	checkBefore() // Legacy timeline still provides no target evidence.

	targets, err := app.GetBannerTargets(user.Id, 1, "en")
	if err != nil || len(targets) != 1 {
		t.Fatalf("target readout: %+v, %v", targets, err)
	}
	standard := targets[0]
	if standard.BeforeSelector != 4 || standard.Unknown != 5 || standard.Wins != 0 || standard.Losses != 0 || standard.Guaranteed != 0 || standard.Unselected != 0 ||
		len(standard.Changes) != 0 || len(standard.Results) != 9 ||
		len(standard.Options) != 2 || standard.Options[0].Copies != 6 || standard.Options[1].Copies != 3 {
		t.Fatalf("legacy target influenced selector results or copies: %+v", standard)
	}
	for _, row := range standard.Results[:4] {
		if row.Outcome != "beforeSelector" || row.TargetID != unknownBannerTarget {
			t.Fatalf("pre-launch result: %+v", row)
		}
	}

	cross, err := app.GetFilteredHistory(user.Id, HistoryFilter{AcrossPools: true, Rank: 5, Outcome: "unknown"}, 1)
	if err != nil || cross.Total != 6 || cross.Records[5].ID != "11" || cross.Records[5].PoolType != 3 {
		t.Fatalf("cross-pool regular history: %+v, %v", cross, err)
	}
	export, err := app.filteredHistory(user.Id, HistoryFilter{AcrossPools: true, Outcome: "beforeSelector"}, 0)
	if err != nil || export.Total != 4 {
		t.Fatalf("CSV matches: %+v, %v", export, err)
	}
	var csvData strings.Builder
	if err := writeHistoryCSV(&csvData, export.Records); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(csvData.String(), "\ufeff"))).ReadAll()
	if err != nil || len(rows) != 5 || rows[0][9] != "outcome" || rows[1][10] != "2025-02-03T23:59:59Z" {
		t.Fatalf("CSV rows: %v, %v", rows, err)
	}
	for _, row := range rows[1:] {
		if row[9] != "beforeSelector" {
			t.Fatalf("CSV outcome: %v", row)
		}
	}

	insertLegacyBannerTargets(t, engine, user.Id, 1001, BannerTargetChange{cutoff, doll})
	pool, err := app.GetPoolInfo(user.Id, 1)
	if err != nil || pool.TotalCount != 10 || pool.Rank5Count != 9 || pool.BeforeSelectorCount != 4 || pool.StoredCount != 1 || pool.Pity.Cap != 80 || pool.MissingCount != 0 {
		t.Fatalf("overview or pity: %+v, %v", pool, err)
	}
	wantOverview := []string{"win", "guaranteed", "loss", "win", "unknown", "beforeSelector", "beforeSelector", "beforeSelector", "beforeSelector"}
	for i, want := range wantOverview {
		if got := pool.RecordList[i].Outcome; got != want {
			t.Fatalf("overview row %d outcome %q, want %q", i, got, want)
		}
	}
}

func TestStandardSelectorIntroductionDoesNotApplyToOtherRegions(t *testing.T) {
	engine, user := newPullTestUser(t)
	user.GameServer = string(service.GameServerJP)
	if _, err := engine.ID(user.Id).Cols("game_server").Update(&user); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	const at = standardSelectorUSStart - 1
	if _, err := engine.Insert(&model.Record{UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: 1015, Timestamp: at}); err != nil {
		t.Fatal(err)
	}
	insertLegacyBannerTargets(t, engine, user.Id, 1001, BannerTargetChange{at, 0})
	page, err := app.GetFilteredHistory(user.Id, HistoryFilter{PoolType: 1, Outcome: "unselected"}, 1)
	if err != nil || page.Total != 1 {
		t.Fatalf("JP Standard history: %+v, %v", page, err)
	}
}

func TestExpiredCustomAndReunionKeepDatedNotes(t *testing.T) {
	engine, user := newPullTestUser(t)
	app := NewApp()
	const start = uint64(standardSelectorUSStart)
	const end = start + 300
	const doll = 1015
	banners := targetBannerFixture(3002, 6, 42, start, end, doll)
	banners = append(banners, targetBannerFixture(252001, 6, 559138, start, end, doll)...)
	writePullTable(t, user, "GachaData", banners)
	const at = int64(start + 100)
	categories := []struct{ displayType, id int64 }{{6, 3002}, {service.ReunionDolls, 252001}}
	for i, banner := range categories {
		recordID := uint64(i + 1)
		if _, err := engine.Insert(&model.Record{Id: recordID, UserId: user.Id, PoolType: 6, PoolId: banner.id, ItemId: doll, Timestamp: at}); err != nil {
			t.Fatal(err)
		}
		insertLegacyBannerTargets(t, engine, user.Id, banner.id, BannerTargetChange{at - 2, doll})
		if err := app.SetSelectorOutcome(user.Id, fmt.Sprint(recordID), "loss"); err != nil {
			t.Fatal(err)
		}
	}
	archiveBeforeNewPull(t, engine, model.Record{Id: 3, UserId: user.Id, PoolType: 6, PoolId: 252001, ItemId: doll, Timestamp: at - 1})
	for _, banner := range categories {
		targets, err := app.GetBannerTargets(user.Id, banner.displayType, "en")
		if err != nil || len(targets) != 1 || targets[0].Status != "expired" || targets[0].Losses != 1 ||
			!slices.Equal(targets[0].Changes, []BannerTargetChange{{at - 2, doll}}) {
			t.Fatalf("expired banner history changed: %+v, %v", targets, err)
		}
		last := targets[0].Results[len(targets[0].Results)-1]
		if last.Outcome != "loss" || last.TargetID != doll {
			t.Fatalf("manual loss or dated note changed: %+v", last)
		}
		if banner.displayType == service.ReunionDolls {
			if len(targets[0].Results) != 2 || targets[0].Guaranteed != 1 || targets[0].Results[0].Outcome != "initial" ||
				targets[0].Results[0].TargetID != unknownBannerTarget {
				t.Fatalf("backfill inherited a dated note or lost its automatic outcome: %+v", targets[0])
			}
			page, err := app.GetFilteredHistory(user.Id, HistoryFilter{PoolType: banner.displayType, Outcome: "initial"}, 1)
			if err != nil || page.Total != 1 || page.Records[0].ID != "3" || page.Records[0].TargetID != unknownBannerTarget {
				t.Fatalf("backfilled Reunion history: %+v, %v", page, err)
			}
		}
	}
}
