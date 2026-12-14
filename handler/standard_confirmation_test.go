package handler

import (
	"ElmoBeacon/model"
	"strings"
	"testing"
)

func TestStandardExplicitFirstChanceWin(t *testing.T) {
	engine, user := newPullTestUser(t)
	user.Uid = 123
	if _, err := engine.ID(user.Id).Cols("uid").Update(&user); err != nil {
		t.Fatal(err)
	}
	const doll, other = 1015, 1025
	const at = standardSelectorUSStart + 100
	const id = "9007199254740993"
	writePullTable(t, user, "GachaData", targetBannerFixture(1001, 1, 41, 0, 0, doll, other))
	pull := model.Record{Id: 9007199254740993, UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: doll, Timestamp: at}
	if _, err := engine.Insert(&pull); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	preview, err := app.ReviewPullTargets(user.Id, 1, 1001, []string{id}, doll, false)
	if err != nil || len(preview) != 1 || preview[0].Outcome != "unknown" || !preview[0].CanConfirmNoGuarantee {
		t.Fatalf("default preview %+v %v", preview, err)
	}
	for _, test := range [][4]int64{{user.Id, 1001, at + 1, doll}, {user.Id, 1001, at, other}, {user.Id + 1, 1001, at, doll}, {user.Id, 1002, at, doll}} {
		if err := app.SetStandardNoGuarantee(test[0], test[1], id, test[2], test[3], true); err == nil {
			t.Fatalf("accepted stale match %+v", test)
		}
	}
	check := func(wins int64, outcome string) {
		t.Helper()
		pool, err := app.GetPoolInfo(user.Id, 1)
		if err != nil || pool.TargetAttempts != wins || pool.TargetWins != wins || pool.RecordList[0].Outcome != outcome || pool.StoredCount != 0 {
			t.Fatalf("overview %+v %v", pool, err)
		}
		page, err := app.GetFilteredHistory(user.Id, HistoryFilter{PoolType: 1, Outcome: outcome}, 1)
		if err != nil || page.Total != 1 || page.Records[0].ID != id {
			t.Fatalf("history %+v %v", page, err)
		}
		var csv strings.Builder
		if err := writeHistoryCSV(&csv, page.Records); err != nil || !strings.Contains(csv.String(), outcome) {
			t.Fatalf("CSV %s %v", csv.String(), err)
		}
		banners, err := app.GetBannerTargets(user.Id, 1, "en")
		if err != nil || len(banners) != 1 || len(banners[0].Results) != 1 || banners[0].Results[0].NoGuaranteeConfirmed != (wins == 1) {
			t.Fatalf("banner %+v %v", banners, err)
		}
	}
	check(0, "unknown")
	for _, confirm := range []bool{true, false, true} {
		if err := app.SetStandardNoGuarantee(user.Id, 1001, id, at, doll, confirm); err != nil {
			t.Fatal(err)
		}
		if confirm {
			check(1, "win")
		} else {
			check(0, "unknown")
		}
	}
	for _, target := range []int64{deleteBannerTarget, doll} {
		if _, err := app.ReviewPullTargets(user.Id, 1, 1001, []string{id}, target, true); err != nil {
			t.Fatal(err)
		}
		check(0, "unknown")
	}
	// A newly imported earlier miss makes a manual win contradictory.
	if err := app.SetStandardNoGuarantee(user.Id, 1001, id, at, doll, true); err != nil {
		t.Fatal(err)
	}
	pull.Id = 7
	pull.ItemId = other
	pull.Timestamp--
	if _, err := engine.Insert(&pull); err != nil {
		t.Fatal(err)
	}
	if _, err := app.ReviewPullTargets(user.Id, 1, 1001, []string{"7"}, doll, true); err != nil {
		t.Fatal(err)
	}
	pool, err := app.GetPoolInfo(user.Id, 1)
	if err != nil || pool.TargetAttempts != 1 || pool.TargetWins != 0 || pool.RecordList[0].Outcome != "guaranteed" {
		t.Fatalf("conflict %+v %v", pool, err)
	}
	if err := app.SetStandardNoGuarantee(user.Id, 1001, id, at, doll, false); err != nil {
		t.Fatal(err)
	}
	if err := app.SetStandardNoGuarantee(user.Id, 1001, id, at, doll, true); err == nil {
		t.Fatal("overrode proven guarantee")
	}
}
