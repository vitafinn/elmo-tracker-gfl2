package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/service"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"xorm.io/xorm"
	"xorm.io/xorm/names"
)

func TestPoolTypesRetainOnlySelectedUsersHistory(t *testing.T) {
	engine, err := xorm.NewEngine("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	engine.SetMaxOpenConns(1)
	engine.SetMapper(names.GonicMapper{})
	previous := db.Engine
	db.Engine = engine
	t.Cleanup(func() { db.Engine = previous; engine.Close() })
	if err := engine.Sync(new(model.User), new(model.Record)); err != nil {
		t.Fatal(err)
	}
	user := model.User{GameDataDir: t.TempDir(), GameServer: "us"}
	if _, err := engine.Insert(&user); err != nil {
		t.Fatal(err)
	}
	records := []model.Record{{Id: 1, UserId: user.Id, PoolType: 42}, {Id: 2, UserId: user.Id + 1, PoolType: 99}, {Id: 3, UserId: user.Id, PoolType: 6, PoolId: 252001}, {Id: 4, UserId: user.Id, PoolType: 7, PoolId: 253001}}
	if _, err := engine.Insert(&records); err != nil {
		t.Fatal(err)
	}
	got, err := NewApp().GetPoolTypes(user.Id)
	if err != nil || !reflect.DeepEqual(got, []int64{1, 3, 4, 5, 6, 7, 8, 9, 42, -6, -7}) {
		t.Fatalf("%v %v", got, err)
	}
	if _, err := NewApp().GetPoolTypes(user.Id + 100); err == nil {
		t.Fatal("expected missing-user error")
	}
}

func TestPoolNavigationRetainsAvailableBannersAndSavedHistory(t *testing.T) {
	const now = 100
	pools := map[int64]service.GachaPoolInfo{
		101: {PoolType: 1},
		103: {PoolType: 3, StartTime: 100, EndTime: 100},
		104: {PoolType: 4, StartTime: 70, EndTime: 99},
		105: {PoolType: 5, StartTime: 70, EndTime: 99},
		106: {PoolType: 6, StartTime: 70, EndTime: 99},
		107: {PoolType: 7, StartTime: 90, EndTime: 80},
		109: {PoolType: 9, StartTime: 101, EndTime: 130},
		110: {PoolType: 10, StartTime: 70, EndTime: 130},
	}
	records := []model.Record{
		{PoolType: 5, PoolId: 105},
		{PoolType: 6, PoolId: 252001},
		{PoolType: 42, PoolId: 142},
	}
	want := []PoolNavigationItem{
		{PoolType: 1},
		{PoolType: 2, Unused: true},
		{PoolType: 3},
		{PoolType: 4, Unused: true},
		{PoolType: 5},
		{PoolType: 6, Unused: true},
		{PoolType: 7},
		{PoolType: 9, Unused: true},
		{PoolType: 10},
		{PoolType: 42},
		{PoolType: service.ReunionDolls},
	}
	got := buildPoolNavigation([]int64{1, 2, 3, 4, 5, 6, 7, 9}, records, pools, now)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("navigation = %+v, want %+v", got, want)
	}
}

func TestPoolNavigationHidesOnlyTheUndatedStandardWeaponPlaceholder(t *testing.T) {
	const now = 100
	tests := []struct {
		name       string
		records    []model.Record
		bannerID   int64
		banner     service.GachaPoolInfo
		wantUnused bool
	}{
		{
			name:       "undated placeholder",
			bannerID:   1101,
			banner:     service.GachaPoolInfo{PoolType: 2},
			wantUnused: true,
		},
		{
			name:     "saved history in the placeholder category",
			records:  []model.Record{{PoolType: 2, PoolId: 1101}},
			bannerID: 1101,
			banner:   service.GachaPoolInfo{PoolType: 2},
		},
		{
			name:     "the same banner now has an active schedule",
			bannerID: 1101,
			banner:   service.GachaPoolInfo{PoolType: 2, StartTime: 90, EndTime: 110},
		},
		{
			name:     "another undated banner remains visible",
			bannerID: 1102,
			banner:   service.GachaPoolInfo{PoolType: 2},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pools := map[int64]service.GachaPoolInfo{1001: {PoolType: 1}, tt.bannerID: tt.banner}
			got := buildPoolNavigation([]int64{1}, tt.records, pools, now)
			want := []PoolNavigationItem{{PoolType: 1}, {PoolType: 2, Unused: tt.wantUnused}}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("navigation = %+v, want %+v", got, want)
			}
		})
	}
}

func TestPoolNavigationKeepsAllCategoriesIfBannerDataIsUnavailable(t *testing.T) {
	records := []model.Record{{PoolType: 7, PoolId: 253001}}
	want := []PoolNavigationItem{{PoolType: 1}, {PoolType: 2}, {PoolType: 7}, {PoolType: service.ReunionWeapons}}
	got := buildPoolNavigation([]int64{1, 2}, records, nil, 100)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("navigation = %+v, want %+v", got, want)
	}
}

func TestInstalledReunionHistory(t *testing.T) {
	path := os.Getenv("ELMOBEACON_TEST_DB")
	if path == "" {
		t.Skip("set ELMOBEACON_TEST_DB for a read-only history check")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	engine, err := xorm.NewEngine("sqlite", filepath.ToSlash(absolute)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	engine.SetMapper(names.GonicMapper{})
	previous := db.Engine
	db.Engine = engine
	t.Cleanup(func() { db.Engine = previous; engine.Close() })
	var record model.Record
	found, err := engine.Where("pool_id = ?", 252001).Get(&record)
	if err != nil || !found {
		t.Fatalf("reunion record not found: %v", err)
	}
	info, err := NewApp().GetPoolInfo(record.UserId, -6)
	if err != nil {
		t.Fatal(err)
	}
	if info.TotalCount != 80 || info.StoredCount+info.ExpiredPity+info.PendingPity != 20 || len(info.RecordList) != 1 || info.RecordList[0].Count != 60 || info.RecordList[0].IsMissing || info.RecordList[0].Outcome != "initial" || info.Rank5Avg != 60 || info.Rank5Spent != 80 || info.TargetAttempts != 0 {
		t.Fatalf("unexpected Reunion stats: %+v", info)
	}
	var oldRecords []model.Record
	if err := engine.Where("user_id = ? AND pool_type = 6 AND pool_id != 252001", record.UserId).Find(&oldRecords); err != nil {
		t.Fatal(err)
	}
	custom, err := NewApp().GetPoolInfo(record.UserId, 6)
	if err != nil {
		t.Fatal(err)
	}
	if custom.TotalCount != int64(len(oldRecords)) {
		t.Fatalf("custom %d, expected %d", custom.TotalCount, len(oldRecords))
	}
	t.Logf("Reunion: 80 total, Centaureissi at 60, 20 toward next five-star, no loss; Custom: %d separate pulls", custom.TotalCount)
}
