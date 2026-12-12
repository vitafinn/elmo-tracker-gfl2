package handler

import (
	"testing"

	"ElmoBeacon/model"
	"ElmoBeacon/service"
)

func TestPityOverviewSelector(t *testing.T) {
	var history pityHistory
	banner := service.GachaPoolInfo{PoolType: 7, StartTime: 10, EndTime: 100}
	record := model.Record{PoolType: 7, PoolId: 1, Timestamp: 20}
	for _, step := range []struct {
		rank    int
		outcome string
		count   int64
		want    PityOverview
	}{
		{4, "", 1, PityOverview{Uncertainty: "noReset"}},
		{5, "loss", 0, PityOverview{Cap: 70, Featured: "guaranteed"}},
		{5, "guaranteed", 0, PityOverview{Cap: 70, Featured: "reset"}},
		{0, "", 1, PityOverview{Uncertainty: "unknownRarity"}},
	} {
		history.observe(record, banner, step.rank, step.outcome, 50)
		if got := history.overview(7, 1, step.count); got != step.want {
			t.Errorf("rank %d outcome %q: got %+v, want %+v", step.rank, step.outcome, got, step.want)
		}
		record.Timestamp++
	}
}

func TestPityOverviewKeepsNumericProgressAcrossConcurrentBanners(t *testing.T) {
	for _, poolType := range []int64{3, 4} {
		var history pityHistory
		first := service.GachaPoolInfo{PoolType: poolType, StartTime: 10, EndTime: 100, UpItem: map[int64]struct{}{1: {}}}
		second := service.GachaPoolInfo{PoolType: poolType, StartTime: 10, EndTime: 100, UpItem: map[int64]struct{}{2: {}}}
		history.observe(model.Record{PoolType: poolType, PoolId: 1, ItemId: 3, Timestamp: 20}, first, 5, "", 40)
		history.observe(model.Record{PoolType: poolType, PoolId: 2, ItemId: 4, Timestamp: 30}, second, 4, "", 40)
		overview := history.overview(poolType, 2, 1)
		for _, bannerID := range []int64{1, 2, 7} {
			got := history.onBanner(overview, poolType, bannerID)
			want := PityOverview{Cap: regularPityCap(poolType)}
			if poolType == 3 || bannerID == 1 {
				want.Featured = "guaranteed"
			}
			if got != want {
				t.Errorf("pool %d, banner %d: got %+v, want %+v", poolType, bannerID, got, want)
			}
		}
		history.observe(model.Record{PoolType: poolType, PoolId: 2, ItemId: 7, Timestamp: 35}, second, 0, "", 40)
		if got := history.overview(poolType, 3, 2); got.Cap != 0 || got.Uncertainty != "unknownRarity" {
			t.Errorf("pool %d: a pull of unknown rarity must still suppress remaining pulls: %+v", poolType, got)
		}
	}
}

func TestPityOverviewNumericResetWithMissingSchedule(t *testing.T) {
	var history pityHistory
	history.observe(model.Record{PoolType: 3, PoolId: 10, ItemId: 1001, Timestamp: 20}, service.GachaPoolInfo{}, 5, "", 40)
	if got := history.overview(3, 1, 0); got.Cap != 80 || got.Featured != "unknown" {
		t.Fatalf("missing schedule should affect only the featured outcome: %+v", got)
	}
}
