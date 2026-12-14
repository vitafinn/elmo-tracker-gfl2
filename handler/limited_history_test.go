package handler

import (
	"ElmoBeacon/model"
	"ElmoBeacon/service"
	"strings"
	"testing"
)

func TestInternationalLaunchBanners(t *testing.T) {
	const now = int64(1797000000)
	for _, tc := range []struct{ id, kind, featured, at int64 }{
		{1031001, 3, 1039, 1734000000}, {1032001, 4, 10393, 1734000000},
		{1033001, 3, 1037, 1734000000}, {1034001, 4, 10373, 1734000000},
		{103001, 3, 1025, 1736000000}, {102001, 4, 11038, 1736000000},
		{1023001, 3, 1034, 1736000000}, {1024001, 4, 10343, 1736000000},
		{1019001, 3, 1033, 1738000000}, {1020001, 4, 10333, 1738000000},
		{106001, 3, 1032, 1738000000}, {105001, 4, 11053, 1738000000},
	} {
		for _, region := range []string{"us", "intl", "jp", "kr", "tw", "cn", ""} {
			m := historyMetadata{pullMetadata: pullMetadata{gameServer: region}, now: now}
			r := model.Record{PoolType: tc.kind, PoolId: tc.id, ItemId: tc.featured, Timestamp: tc.at}
			if region == "cn" || region == "" {
				if m.outcome(r, 5, nil) != "unknown" {
					t.Fatalf("leaked region %s %d", region, tc.id)
				}
				continue
			}
			if got := m.historyPull(r, nil); got.Outcome != "featured" || got.BannerID != tc.id || got.Rank != 5 {
				t.Fatalf("%s %+v -> %+v", region, tc, got)
			}
			r.ItemId = 1015
			if tc.kind == 4 {
				r.ItemId = 11016
			}
			if m.outcome(r, 5, nil) != "offBanner" {
				t.Fatalf("loss %s %+v", region, tc)
			}
			r.PoolType = 7 - tc.kind
			if m.outcome(r, 5, nil) != "unknown" {
				t.Fatal("crossed categories")
			}
			r.PoolType = tc.kind
			for _, at := range []int64{0, 1700000000, now + 1} {
				r.Timestamp = at
				if m.outcome(r, 5, nil) != "unknown" {
					t.Fatalf("bad date %d %+v", at, tc)
				}
			}
		}
	}
}

func TestLimitedArchiveAndReusedIDs(t *testing.T) {
	for id, period := range archivedPeriods {
		if period.start >= period.end || period.featured <= 0 || (period.poolType != 3 && period.poolType != 4) {
			t.Fatalf("bad period %d", id)
		}
		for region, offset := range limitedServerOffset {
			m := pullMetadata{gameServer: region}
			for _, at := range []int64{period.start, period.end} {
				r := model.Record{PoolId: id, PoolType: period.poolType, Timestamp: at - offset, ItemId: period.featured}
				if limitedOutcome(r, m.bannerForPull(r), r.Timestamp) != "featured" {
					t.Fatalf("%s %d %d", region, id, at)
				}
			}
		}
	}
	m := historyMetadata{pullMetadata: pullMetadata{gameServer: "us", pools: map[int64]service.GachaPoolInfo{103001: {PoolType: 4, StartTime: 1741089600, EndTime: 1742896799, UpItem: map[int64]struct{}{10533: {}}}}}, now: 1797000000}
	r := model.Record{PoolId: 103001, PoolType: 3, Timestamp: 1736000000, ItemId: 1025}
	if m.outcome(r, 5, nil) != "featured" {
		t.Fatal("lost historical Tololo banner")
	}
	r.Timestamp = 1742000000
	if m.outcome(r, 5, nil) != "unknown" {
		t.Fatal("historical ID leaked into a later period")
	}
	r.PoolType = 4
	r.ItemId = 10533
	if m.outcome(r, 5, nil) != "featured" {
		t.Fatal("lost newer equipment banner")
	}
	r.PoolId = 1045001
	r.PoolType = 3
	r.Timestamp = 1734000000
	if m.outcome(r, 5, nil) != "unknown" {
		t.Fatal("invented an alias by stripping 10")
	}
}

func TestLimitedStatsPartialCoverageAndRecovery(t *testing.T) {
	engine, user := newPullTestUser(t)
	app := NewApp()
	const base = int64(1734000000)
	for i, row := range [][2]int64{{1031001, 1039}, {1031001, 1015}, {1033001, 1037}, {9999999, 1025}, {1031001, 1039}, {1031001, 1039}, {1031001, 1001}} {
		if _, err := engine.Insert(&model.Record{Id: uint64(i + 1), UserId: user.Id, PoolType: 3, PoolId: row[0], ItemId: row[1], Timestamp: base + int64(i)}); err != nil {
			t.Fatal(err)
		}
	}
	info, err := app.GetPoolInfo(user.Id, 3)
	if err != nil || info.TotalCount != 7 || info.StoredCount != 1 || info.Rank5Count != 6 || info.UnknownOutcomes != 1 || info.MissingCount != 1 || info.TargetAttempts != 3 || info.TargetWins != 2 || info.MissingRate != 1.0/3 || info.Rank5UpAvg != 0 {
		t.Fatalf("partial coverage %+v %v", info, err)
	}
	for outcome, count := range map[string]int{"featured": 4, "offBanner": 1, "unknown": 1} {
		page, err := app.GetFilteredHistory(user.Id, HistoryFilter{PoolType: 3, Outcome: outcome}, 1)
		if err != nil || page.Total != count {
			t.Fatalf("%s: %+v %v", outcome, page, err)
		}
		var csv strings.Builder
		if err := writeHistoryCSV(&csv, page.Records); err != nil || !strings.Contains(csv.String(), outcome) {
			t.Fatalf("%s CSV: %s %v", outcome, csv.String(), err)
		}
	}
	copies, err := app.GetItemHistory(user.Id, 1037)
	if err != nil || len(copies) != 1 || copies[0].CostBasis != "carried" || copies[0].PreviousLoss == nil || copies[0].PreviousLoss.BannerID != 1031001 {
		t.Fatalf("linked copy %+v %v", copies, err)
	}
	if _, err := engine.Where("id = ?", 4).Delete(new(model.Record)); err != nil {
		t.Fatal(err)
	}
	info, err = app.GetPoolInfo(user.Id, 3)
	if err != nil || info.UnknownOutcomes != 0 || info.TargetAttempts != 4 || info.TargetWins != 3 || info.MissingRate != 0.25 || info.Rank5UpAvg != 1.5 {
		t.Fatalf("full coverage %+v %v", info, err)
	}
}

func TestWeaponChanceDoesNotCarryAcrossReusedID(t *testing.T) {
	var pool PoolInfo
	h := make(limitedHistory)
	r := model.Record{PoolId: 105001, PoolType: 4}
	h.observe(&pool, r, launchPeriods[105001].start, "offBanner")
	h.observe(&pool, r, archivedPeriods[105001].start, "featured")
	if pool.TargetAttempts != 2 || pool.TargetWins != 1 {
		t.Fatalf("reused weapon banner inherited a guarantee: %+v", pool)
	}
}

func TestLimitedChanceContinuity(t *testing.T) {
	for _, kind := range []int64{3, 4} {
		h := make(limitedHistory)
		var p PoolInfo
		observe := func(id int64, outcome string) { h.observe(&p, model.Record{PoolId: id, PoolType: kind}, 1, outcome) }
		observe(1, "offBanner")
		observe(2, "featured")
		if p.TargetAttempts != kind-2 || p.TargetWins != kind-3 {
			t.Fatalf("type %d wrong carry %+v", kind, p)
		}
		previous := p.TargetAttempts
		observe(2, "unknownRarity")
		observe(2, "featured")
		if p.TargetAttempts != previous {
			t.Fatal("unknown rarity became a win")
		}
		observe(2, "featured")
		observe(2, "offBanner")
		observe(2, "offBanner")
		if p.TargetAttempts != previous+2 || p.TargetWins > p.TargetAttempts {
			t.Fatal("contradiction inflated rate")
		}
	}
}
