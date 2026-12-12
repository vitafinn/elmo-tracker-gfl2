package handler

import (
	"ElmoBeacon/model"
	"testing"
)

func TestMysteryBoxRewardRangeAndPullsShareBoundaries(t *testing.T) {
	engine, user := newPullTestUser(t)
	writeMysteryBoxItems(t, user)
	writeMysteryBoxBanners(t, user, map[uint64]string{10: "5:1001,3:2", 11: "5:1001,3:2"})
	writeMysteryBoxPayouts(t, user, map[uint64][]string{10: {"2:6000:200"}, 11: {"2:3000:200"}})
	rows := []model.Record{
		{Id: 1, UserId: user.Id, PoolType: 8, PoolId: 10, ItemId: 2, Timestamp: 99},
		{Id: 2, UserId: user.Id, PoolType: 8, PoolId: 10, ItemId: 2, Timestamp: 100},
		{Id: 3, UserId: user.Id, PoolType: 8, PoolId: 10, ItemId: 1001, Timestamp: 150},
		{Id: 4, UserId: user.Id, PoolType: 8, PoolId: 11, ItemId: 2, Timestamp: 199},
		{Id: 5, UserId: user.Id, PoolType: 8, PoolId: 10, ItemId: 2, Timestamp: 200},
		{Id: 6, UserId: user.Id + 1, PoolType: 8, PoolId: 10, ItemId: 2, Timestamp: 180},
		{Id: 7, UserId: user.Id, PoolType: 3, PoolId: 10, ItemId: 2, Timestamp: 190},
	}
	if _, err := engine.Insert(&rows); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	summary, err := app.GetMysteryBoxRewardRange(user.Id, 100, 200)
	if err != nil || summary.TotalCount != 3 || summary.LatestPull != 199 || len(summary.Rewards) != 2 {
		t.Fatalf("date scope: %+v, %v", summary, err)
	}
	reward := summary.Rewards[0]
	if reward.ItemID != 2 || reward.Count != 2 || reward.EstimatedEarned == nil || *reward.EstimatedEarned != 9000 || reward.PayoutPerDrop != nil {
		t.Fatalf("payout estimate: %+v", reward)
	}
	page, err := app.GetMysteryBoxPullsInRange(user.Id, reward.ItemID, 0, 100, 200, "2", 7)
	if err != nil || page.Page != 1 || page.Total != 2 || len(page.Records) != 2 || page.Records[0].Timestamp != 199 || page.Records[1].Timestamp != 100 {
		t.Fatalf("ranged reward history: %+v, %v", page, err)
	}
	page, err = app.GetMysteryBoxPullsInRange(user.Id, 0, 5, 100, 200, "", 1)
	if err != nil || len(page.Records) != 1 || page.Records[0].ItemID != 1001 {
		t.Fatalf("ranged tier history: %+v, %v", page, err)
	}
	if _, err := app.GetMysteryBoxRewardRange(user.Id, 200, 200); err == nil {
		t.Fatal("accepted invalid range")
	}
	if empty, err := app.GetMysteryBoxRewardRange(user.Id, 201, 300); err != nil || empty.TotalCount != 0 || empty.LatestPull != 0 || empty.Rewards == nil {
		t.Fatalf("empty range: %+v, %v", empty, err)
	}
	info, err := app.GetPoolInfo(user.Id, 8)
	if err != nil || info.MysteryBox == nil || info.MysteryBox.FiveStarDoll == nil || info.MysteryBox.FiveStarDoll.ItemID != 1001 {
		t.Fatalf("configured 5-star doll unavailable: %v", err)
	}
	streak := info.MysteryBox.Dolls[0].PullsSinceLast
	if streak == nil || *streak != 1 {
		t.Fatalf("expected one pull after the last copy in its own banner, got %v", streak)
	}
}
