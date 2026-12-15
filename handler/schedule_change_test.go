package handler

import (
	"ElmoBeacon/service"
	"testing"
)

func TestNextBannerChanges(t *testing.T) {
	items := []PoolNavigationItem{{PoolType: 6}, {PoolType: service.ReunionDolls}, {PoolType: 9, Unused: true}, {PoolType: 5}, {PoolType: 3}}
	pools := map[int64]service.GachaPoolInfo{
		101:    {PoolType: 6, StartTime: 40, EndTime: 100},
		102:    {PoolType: 6, StartTime: 200, EndTime: 300},
		252001: {PoolType: 6, StartTime: 90, EndTime: 150},
		103:    {PoolType: 9, StartTime: 181, EndTime: 400},
		4001:   {PoolType: 5},
		104:    {PoolType: 3, StartTime: 701, EndTime: 600},
	}
	for _, tc := range []struct {
		now  int64
		want []int64
	}{
		{100, []int64{101, 151, 181, 0, 0}},
		{101, []int64{200, 151, 181, 0, 0}},
		{181, []int64{200, 0, 401, 0, 0}},
		{401, []int64{0, 0, 0, 0, 0}},
	} {
		setNextBannerChanges(items, pools, tc.now)
		for i, entry := range items {
			if entry.NextChange != tc.want[i] {
				t.Errorf("at %d, category %d: got %d, want %d", tc.now, entry.PoolType, entry.NextChange, tc.want[i])
			}
		}
	}
}
