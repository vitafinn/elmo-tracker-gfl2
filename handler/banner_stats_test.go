package handler

import (
	"ElmoBeacon/pb"
	"ElmoBeacon/service"
	"testing"
)

func TestExpiryPreservesSpendingAndCompletedAverage(t *testing.T) {
	for _, now := range []int64{150, 201} {
		info := PoolInfo{TotalCount: 80, Rank5Count: 1}
		periods := map[int64]*BannerPeriod{1: {ID: 1, StartTime: 100, EndTime: 200, TotalCount: 80, Rank5Count: 1, CompletedPulls: 60, TailCount: 20}}
		finalizeSelectorPeriods(&info, periods, now)
		p := info.BannerPeriods[0]
		if p.Rank5Avg != 60 || p.Rank5Spent != 80 || p.TailCount != 20 {
			t.Fatal(p)
		}
		if now == 150 && (info.StoredCount != 20 || info.ExpiredPity != 0) {
			t.Fatal(info)
		}
		if now == 201 && (info.StoredCount != 0 || info.ExpiredPity != 20) {
			t.Fatal(info)
		}
	}
}
func TestActiveBannerPrecedesANewerPeriod(t *testing.T) {
	info := PoolInfo{}
	periods := map[int64]*BannerPeriod{
		1: {ID: 1, StartTime: 10, EndTime: 100},
		2: {ID: 2, StartTime: 80, EndTime: 150},
		3: {ID: 3, StartTime: 1, EndTime: 9},
	}
	finalizeSelectorPeriods(&info, periods, 50)
	for i, expected := range []string{"active", "unknown", "expired"} {
		if actual := info.BannerPeriods[i].Status; actual != expected {
			t.Errorf("banner %d has status %q, want %q", i, actual, expected)
		}
	}
}

func TestBannerPriorityAndPublicNames(t *testing.T) {
	metadata := pullMetadata{
		items: map[int64]*pb.Item{1039: {Name: &pb.LanguageStringData{Id: 1}}},
		pools: map[int64]service.GachaPoolInfo{
			255001: {PoolType: 3, Priority: 585, StartTime: 10, EndTime: 100, UpItem: map[int64]struct{}{1039: {}}, NameID: 2, TabNameID: 3},
			222001: {PoolType: 3, Priority: 575, StartTime: 20, EndTime: 90, UpItem: map[int64]struct{}{1040: {}}, NameID: 2, TabNameID: 4},
			259001: {PoolType: 3, Priority: 175, StartTime: 30, EndTime: 80, NameID: 2},
		},
		languages: []map[int64]string{{1: "Asteria", 2: "Targeted Procurement", 3: "Asteria tab", 4: "Soppo", 5: "Custom Procurement"}},
	}
	active := activeLimitedBanners(3, 50, metadata)
	if len(active) != 3 {
		t.Fatal(active)
	}
	for i, want := range []struct {
		id   int64
		name string
	}{{255001, "Asteria"}, {222001, "Soppo"}, {259001, "Targeted Procurement"}} {
		if p := active[i]; p.ID != want.id || p.Name != want.name {
			t.Errorf("active banner %d = %+v, want %+v", i, p, want)
		}
	}
	selector := metadata.pools[255001]
	selector.PoolType, selector.NameID = 6, 5
	if got := metadata.bannerName(selector); got != "Custom Procurement" {
		t.Errorf("selector name = %q", got)
	}
	if got := metadata.bannerName(service.GachaPoolInfo{}); got != "" {
		t.Errorf("name without metadata = %q", got)
	}

	info := PoolInfo{}
	periods := map[int64]*BannerPeriod{
		1: newBannerPeriod(1, selector),
		2: newBannerPeriod(2, service.GachaPoolInfo{Priority: 1, StartTime: 20, EndTime: 90}),
		3: newBannerPeriod(3, service.GachaPoolInfo{Priority: 999, StartTime: 1, EndTime: 4}),
		4: newBannerPeriod(4, service.GachaPoolInfo{StartTime: 2, EndTime: 4}),
	}
	finalizeSelectorPeriods(&info, periods, 50)
	for i, want := range []int64{1, 2, 4, 3} {
		if got := info.BannerPeriods[i].ID; got != want {
			t.Errorf("selector period %d = %d, want %d", i, got, want)
		}
	}
}

func TestUnknownDatesAndZeroDrops(t *testing.T) {
	info := PoolInfo{}
	periods := map[int64]*BannerPeriod{1: {ID: 1, TotalCount: 20, TailCount: 20}, 2: {ID: 2, StartTime: 1, EndTime: 2, TotalCount: 7, TailCount: 7}}
	finalizeSelectorPeriods(&info, periods, 10)
	if info.PendingPity != 20 || info.ExpiredPity != 7 || info.StoredCount != 0 {
		t.Fatal(info)
	}
	for _, p := range info.BannerPeriods {
		if p.Rank5Avg != 0 || p.Rank5Spent != 0 {
			t.Fatal(p)
		}
	}
}

func TestAggregateWeightsDropsAndIncludesEmptyBanners(t *testing.T) {
	info := PoolInfo{}
	periods := map[int64]*BannerPeriod{
		1: {ID: 1, TotalCount: 80, Rank5Count: 1, CompletedPulls: 60, TailCount: 20},
		2: {ID: 2, TotalCount: 100, Rank5Count: 2, CompletedPulls: 90, TailCount: 10},
		3: {ID: 3, TotalCount: 20, TailCount: 20},
	}
	finalizeSelectorPeriods(&info, periods, 10)
	if info.Rank5Avg != 50 || info.Rank5Spent != 200.0/3 {
		t.Fatal(info)
	}
}
