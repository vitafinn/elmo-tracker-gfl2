package service

import (
	"ElmoBeacon/model"
	"ElmoBeacon/request"
	"context"
	"slices"
	"testing"
)

func TestStarterImportSeparatesDisplayCategoriesAndKeepsRawRows(t *testing.T) {
	engine := importTestDB(t)
	user := model.User{Uid: 123, GameServer: "us"}
	if _, err := engine.Insert(&user); err != nil {
		t.Fatal(err)
	}
	beginner := request.GachaRecord{PoolId: BeginnerBannerID, ItemId: 1021, GachaTimestamp: 100}
	exclusive := request.GachaRecord{PoolId: ExclusiveBannerID, ItemId: 1021, GachaTimestamp: 100}
	rollover := request.GachaRecord{PoolId: ExclusiveBannerID, ItemId: 1029, GachaTimestamp: 101}
	pulls := []request.GachaRecord{exclusive, beginner, beginner}
	fetch := func(_ context.Context, cursor string, apiType int64) (request.GachaRecordListData, error) {
		if apiType != 5 || cursor != "" {
			t.Fatalf("unexpected request for type %d at cursor %q", apiType, cursor)
		}
		return request.GachaRecordListData{RecordList: pulls}, nil
	}
	check := func(wantDiff []SyncDiff, wantDisplay []int64, wantSaved int) {
		t.Helper()
		result, err := syncAccountHistory(t.Context(), engine, user, &user.Id, []int64{5}, nil, fetch)
		if err != nil || !slices.Equal(result.DiffList, wantDiff) {
			t.Fatalf("import summary: %+v, %v", result, err)
		}
		var display []int64
		for _, batch := range result.CommittedPulls() {
			for _, record := range batch {
				if record.PoolType != DisplayPoolType(5, record.PoolId, nil) {
					t.Errorf("invalid display category for committed row: %+v", record)
				}
				display = append(display, record.PoolType)
			}
		}
		slices.Sort(display)
		if !slices.Equal(display, wantDisplay) {
			t.Errorf("committed display categories = %v, want %v", display, wantDisplay)
		}
		var stored []model.Record
		if err := engine.Where("user_id = ?", user.Id).Find(&stored); err != nil || len(stored) != wantSaved {
			t.Fatalf("saved %d rows, want %d: %v", len(stored), wantSaved, err)
		}
		for _, row := range stored {
			if row.PoolType != 5 {
				t.Errorf("display type leaked into raw history: %+v", row)
			}
		}
	}
	check([]SyncDiff{{Exclusive, 1}, {5, 2}}, []int64{Exclusive, 5, 5}, 3)
	pulls = []request.GachaRecord{rollover, beginner, exclusive, beginner}
	check([]SyncDiff{{Exclusive, 1}}, []int64{Exclusive}, 4)
	check(nil, nil, 4)
}
