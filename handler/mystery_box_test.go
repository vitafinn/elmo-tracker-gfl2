package handler

import (
	"ElmoBeacon/model"
	"ElmoBeacon/pb"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

func writeMysteryBoxItems(t *testing.T, user model.User) {
	t.Helper()
	tables := map[string]proto.Message{
		"ItemData": &pb.ItemData{Units: []*pb.Item{
			{Id: 2, Type: 1, Rank: 2, Name: &pb.LanguageStringData{Id: 42}},
			{Id: 9010, Type: 1, Rank: 2, Name: &pb.LanguageStringData{Id: 42}},
			{Id: 1001, Type: 10, Rank: 4, Name: &pb.LanguageStringData{Id: 43}},
			{Id: 10010, Type: 20, Rank: 5, Name: &pb.LanguageStringData{Id: 44}},
		}},
		"LangPackageTableEnusData": &pb.LangPackageTableEnusData{Units: []*pb.LangPackageTableEnus{
			{Id: 42, Content: "Material"}, {Id: 43, Content: "Écho Doll"}, {Id: 44, Content: "Echo Weapon"},
		}},
	}
	for name, table := range tables {
		data, err := proto.Marshal(table)
		if err != nil {
			t.Fatal(err)
		}
		writePullTable(t, user, name, data)
	}
}

func writeMysteryBoxBanners(t *testing.T, user model.User, banners map[uint64]string) {
	t.Helper()
	var data []byte
	for id, rewards := range banners {
		banner := protowire.AppendVarint(protowire.AppendTag(nil, 1, protowire.VarintType), id)
		banner = protowire.AppendVarint(protowire.AppendTag(banner, 4, protowire.VarintType), 8)
		banner = protowire.AppendString(protowire.AppendTag(banner, 21, protowire.BytesType), "5:0.0189")
		banner = protowire.AppendString(protowire.AppendTag(banner, 22, protowire.BytesType), rewards)
		data = protowire.AppendBytes(protowire.AppendTag(data, 1, protowire.BytesType), banner)
	}
	writePullTable(t, user, "GachaData", data)
}

func writeMysteryBoxPayouts(t *testing.T, user model.User, packages map[uint64][]string) {
	t.Helper()
	var data []byte
	for id, entries := range packages {
		row := protowire.AppendVarint(protowire.AppendTag(nil, 1, protowire.VarintType), id)
		for _, entry := range entries {
			row = protowire.AppendString(protowire.AppendTag(row, 2, protowire.BytesType), entry)
		}
		data = protowire.AppendBytes(protowire.AppendTag(data, 1, protowire.BytesType), row)
	}
	writePullTable(t, user, "DropPackageData", data)
}

func TestMysteryBoxPayoutsAndCopyLinks(t *testing.T) {
	engine, user := newPullTestUser(t)
	writeMysteryBoxItems(t, user)
	writeMysteryBoxBanners(t, user, map[uint64]string{10: "5:1001,3:2:9010:10010", 11: "3:2:9010"})
	writeMysteryBoxPayouts(t, user, map[uint64][]string{
		10: {"2:6000:200", "9010:4", "1001:1:5", "10010:1:10"},
		11: {"2:3000:200", "9010:99:0"},
		12: {"2:9999:200", "9010:4:200", "1001:1:5", "10010:1:10"},
	})
	records := []model.Record{
		{Id: 1, UserId: user.Id, PoolType: 8, PoolId: 10, ItemId: 1001, Timestamp: 0},
		{Id: 2, UserId: user.Id, PoolType: 8, PoolId: 10, ItemId: 1001, Timestamp: 100},
		{Id: 3, UserId: user.Id, PoolType: 8, PoolId: 10, ItemId: 2, Timestamp: 100},
		{Id: 4, UserId: user.Id, PoolType: 8, PoolId: 11, ItemId: 2, Timestamp: 100},
		{Id: 5, UserId: user.Id, PoolType: 8, PoolId: 10, ItemId: 1001, Timestamp: 100},
		{Id: 6, UserId: user.Id, PoolType: 8, PoolId: 11, ItemId: 1001, Timestamp: 100},
		{Id: 7, UserId: user.Id, PoolType: 8, PoolId: 10, ItemId: 9010, Timestamp: 100},
		{Id: 8, UserId: user.Id, PoolType: 8, PoolId: 11, ItemId: 9010, Timestamp: 100},
		{Id: 9, UserId: user.Id, PoolType: 8, PoolId: 10, ItemId: 10010, Timestamp: 100},
	}
	if _, err := engine.Insert(&records); err != nil {
		t.Fatal(err)
	}
	info, err := NewApp().GetPoolInfo(user.Id, 8)
	if err != nil || info.MysteryBox == nil {
		t.Fatalf("pool info: %+v, %v", info, err)
	}
	if len(info.MysteryBox.Dolls) != 1 || info.LatestPull != 100 {
		t.Fatalf("dolls or latest pull: %+v", info)
	}
	doll := info.MysteryBox.Dolls[0]
	gap := int64(2)
	want := []MysteryBoxDollCopy{{ID: "6", Timestamp: 100}, {ID: "5", Timestamp: 100, Gap: &gap}, {ID: "2", Timestamp: 100}, {ID: "1"}}
	if doll.Count != 4 || doll.LastPulled != 100 || !reflect.DeepEqual(doll.Copies, want) {
		t.Fatalf("unexpected doll history: %+v", doll)
	}
	for _, copy := range doll.Copies {
		if !slices.ContainsFunc(info.RecordList, func(row DisplayRecord) bool {
			return row.ID == copy.ID && row.ItemID == doll.ItemID && row.ItemType == 10 && row.PoolType == 8
		}) {
			t.Fatalf("missing details for copy %s: %+v", copy.ID, info.RecordList)
		}
	}
	for _, reward := range info.MysteryBox.Rewards {
		switch reward.ItemID {
		case 2:
			if !reward.Resource || reward.EstimatedEarned == nil || *reward.EstimatedEarned != 9000 || reward.PayoutPerDrop != nil {
				t.Fatalf("mixed payout: %+v", reward)
			}
		case 9010:
			if !reward.Resource || reward.EstimatedEarned != nil || reward.PayoutPerDrop != nil {
				t.Fatalf("malformed payout: %+v", reward)
			}
		default:
			if reward.Resource || reward.EstimatedEarned != nil || reward.PayoutPerDrop != nil {
				t.Fatalf("non-resource payout: %+v", reward)
			}
		}
	}
}

func TestMysteryBoxPayoutJSONIntegerLimit(t *testing.T) {
	metadata := pullMetadata{items: map[int64]*pb.Item{2: {Type: 4}, 3: {Type: 122}}}
	box := newMysteryBoxAccumulator(metadata, map[int64]map[int64]int64{10: {2: maxSafeJSONInteger, 3: maxSafeJSONInteger + 1}})
	box.observe(model.Record{PoolId: 10, ItemId: 2}, 3)
	box.observe(model.Record{PoolId: 10, ItemId: 2}, 3)
	box.observe(model.Record{PoolId: 10, ItemId: 3}, 3)
	rewards := box.stats().Rewards
	if !rewards[0].Resource || rewards[0].EstimatedEarned != nil || rewards[0].PayoutPerDrop == nil || *rewards[0].PayoutPerDrop != maxSafeJSONInteger {
		t.Fatalf("unsafe total: %+v", rewards[0])
	}
	if !rewards[1].Resource || rewards[1].EstimatedEarned != nil || rewards[1].PayoutPerDrop != nil {
		t.Fatalf("unsafe payout: %+v", rewards[1])
	}
}

func TestMysteryBoxPoolStats(t *testing.T) {
	engine, user := newPullTestUser(t)
	writeMysteryBoxItems(t, user)
	writeMysteryBoxBanners(t, user, map[uint64]string{
		10: "5:10010,3:2:9010",
		11: "5:1021,4:1001,3:10010:9010:10101,2:25",
	})

	// Midnight UTC on February 1 is still January at the fixture's local offset.
	feb := time.Date(2026, time.January, 31, 19, 0, 0, 0, time.FixedZone("UTC-5", -5*3600)).Unix()
	fixtures := []struct{ banner, item, timestamp int64 }{
		{10, 9010, 0}, {10, 9010, feb - 1}, {10, 10010, feb - 1},
		{10, 2, feb}, {10, 10010, feb},
		{10, 21090, feb}, {10, 10010, feb}, {10, 10010, feb},
		{11, 10010, feb}, {11, 1021, feb},
		{11, 10101, feb}, {11, 1001, feb}, {11, 9010, feb}, {11, 10010, feb},
		{10, 10010, feb}, {10, 9010, feb},
	}
	records := []model.Record{
		{Id: 100, UserId: user.Id, PoolType: 1, PoolId: 11, ItemId: 10010, Timestamp: feb},
		{Id: 101, UserId: user.Id + 1, PoolType: 8, PoolId: 10, ItemId: 9010, Timestamp: feb},
	}
	for i, fixture := range fixtures {
		records = append(records, model.Record{Id: uint64(i + 1), UserId: user.Id, PoolType: 8, PoolId: fixture.banner, ItemId: fixture.item, Timestamp: fixture.timestamp})
	}
	if _, err := engine.Insert(&records); err != nil {
		t.Fatal(err)
	}

	app := NewApp()
	info, err := app.GetPoolInfo(user.Id, 8)
	if err != nil || info.MysteryBox == nil {
		t.Fatalf("missing Mystery Box stats: %+v, %v", info, err)
	}
	if info.TotalCount != 16 || info.Rank2Count != 0 || info.Rank3Count != 8 || info.Rank4Count != 1 || info.Rank5Count != 6 || info.UnknownRankCount != 1 {
		t.Fatalf("incorrect rarity totals: %+v", info)
	}
	if info.Rank2Rate != 0 || info.Rank3Rate != 8.0/16 || info.Rank4Rate != 1.0/16 || info.Rank5Rate != 6.0/16 {
		t.Fatalf("incorrect rarity rates: %+v", info)
	}
	if info.PityEstimated || info.StoredCount != 1 || len(info.RecordList) != 7 || info.RecordList[0].ID != "15" {
		t.Fatalf("unexpected five-star history: %+v", info)
	}
	for _, row := range info.RecordList {
		if row.ItemID != 1021 && row.ItemID != 1001 && (row.ItemID != 10010 || row.BannerID != 10) {
			t.Fatalf("non-five-star tier in history: %+v", row)
		}
	}

	streak := int64(2)
	want := &MysteryBoxStats{
		Dolls: []MysteryBoxDoll{{ItemID: 1001, Name: "Écho Doll", Count: 1, LastPulled: feb, PullsSinceLast: &streak, Copies: []MysteryBoxDollCopy{{ID: "12", Timestamp: feb}}}},
		Rewards: []MysteryBoxReward{
			{ItemID: 10010, Name: "Echo Weapon", Rank: 5, Count: 7},
			{ItemID: 9010, Name: "Material", Rank: 2, Count: 4, Resource: true},
			{ItemID: 2, Name: "Material", Rank: 2, Count: 1, Resource: true},
			{ItemID: 1001, Name: "Écho Doll", Rank: 4, Count: 1},
			{ItemID: 1021, Name: "Unknown #1021", Rank: 0, Count: 1},
			{ItemID: 10101, Name: "Unknown #10101", Rank: 0, Count: 1},
			{ItemID: 21090, Name: "Unknown #21090", Rank: 0, Count: 1},
		},
		Rarities: []MysteryBoxRarity{{2, 5}, {3, 0}, {4, 1}, {5, 7}, {0, 3}},
		Months: []MysteryBoxMonth{
			{Month: "2026-01", Pulls: 2, FiveStars: 1},
			{Month: "2026-02", Pulls: 13, FiveStars: 5},
		},
		Gaps:         &MysteryBoxGaps{Count: 3, Shortest: 1, Median: 1, Longest: 2},
		Recent100:    MysteryBoxSample{Pulls: 15, FiveStars: 6, Unknown: 1},
		Recent500:    MysteryBoxSample{Pulls: 15, FiveStars: 6, Unknown: 1},
		UndatedCount: 1,
	}
	if got := info.MysteryBox; !reflect.DeepEqual(got, want) {
		t.Fatalf("stats = %+v, gaps = %+v; want %+v, gaps %+v", got, got.Gaps, want, want.Gaps)
	}
	page, err := app.GetRecordedPulls(user.Id, 8, "", 1)
	boxPage, boxErr := app.GetMysteryBoxPulls(user.Id, false, 0, 0, "", 1)
	if err != nil || boxErr != nil || page.Total != 16 || !reflect.DeepEqual(page, boxPage) {
		t.Fatalf("history endpoints: %+v, %v, %v", page, err, boxErr)
	}
	wantRanks := map[string][2]int{"4": {2, 3}, "5": {5, 5}, "6": {0, 0}, "9": {5, 3}, "10": {0, 5}}
	for _, row := range page.Records {
		if ranks, ok := wantRanks[row.ID]; ok && [2]int{row.Rank, row.DropTier} != ranks {
			t.Fatalf("history row %+v, want grade and tier %v", row, ranks)
		}
	}
	fiveStars, err := app.GetMysteryBoxPulls(user.Id, false, 10010, 5, "", 1)
	if err != nil || fiveStars.Total != 5 {
		t.Fatalf("five-star tier and reward intersection: %+v, %v", fiveStars, err)
	}
	for _, row := range fiveStars.Records {
		if row.BannerID != 10 || row.DropTier != 5 {
			t.Fatalf("incorrect banner tier: %+v", row)
		}
	}
	other, err := app.GetPoolInfo(user.Id, 1)
	if err != nil || other.MysteryBox != nil || other.TotalCount != 1 || other.Rank5Count != 1 {
		t.Fatalf("unexpected stats outside Mystery Box: %+v, %v", other, err)
	}
	otherPage, err := app.GetRecordedPulls(user.Id, 1, "", 1)
	if err != nil || len(otherPage.Records) != 1 || otherPage.Records[0].Rank != 5 || otherPage.Records[0].DropTier != 0 {
		t.Fatalf("history outside Mystery Box: %+v, %v", otherPage, err)
	}
	got, err := json.Marshal(other)
	if err != nil || strings.Contains(string(got), `"mysteryBox"`) || strings.Contains(string(got), `"rank2Material`) {
		t.Fatalf("pool JSON = %s, %v", got, err)
	}
}

func TestMysteryBoxRecentSamples(t *testing.T) {
	engine, user := newPullTestUser(t)
	writeMysteryBoxBanners(t, user, map[uint64]string{10: "5:10010,3:10101"})
	records := []model.Record{
		{Id: 1, UserId: user.Id, PoolType: 8, ItemId: 9010, Timestamp: -1},
		{Id: 508, UserId: user.Id, PoolType: 8, ItemId: 10010, Timestamp: 0},
		{Id: 507, UserId: user.Id, PoolType: 8, ItemId: 10010, Timestamp: mysteryBoxTimestampLimit},
	}
	for id := uint64(2); id <= 506; id++ {
		item := int64(10101)
		switch id {
		case 6, 406, 506:
			item = 10010
		case 7, 407:
			item = 9010
		}
		records = append(records, model.Record{Id: id, UserId: user.Id, PoolType: 8, PoolId: 10, ItemId: item, Timestamp: 100})
	}
	records = append(records, model.Record{Id: 509, UserId: user.Id, PoolType: 8, ItemId: 9010, Timestamp: mysteryBoxTimestampLimit})
	if _, err := engine.Insert(&records); err != nil {
		t.Fatal(err)
	}
	info, err := NewApp().GetPoolInfo(user.Id, 8)
	if err != nil || info.MysteryBox == nil {
		t.Fatalf("missing Mystery Box stats: %+v, %v", info, err)
	}
	stats := info.MysteryBox
	if info.Rank2Count != 0 || info.UnknownRankCount != 6 || stats.UndatedCount != 4 || stats.Gaps != nil {
		t.Fatalf("expected unknown tiers and no completed gaps: %+v, %+v", info, stats)
	}
	if stats.Recent100 != (MysteryBoxSample{Pulls: 100, FiveStars: 1, Unknown: 1}) || stats.Recent500 != (MysteryBoxSample{Pulls: 500, FiveStars: 2, Unknown: 2}) {
		t.Fatalf("recent samples with tied timestamps: %+v", stats)
	}
	if !reflect.DeepEqual(stats.Months, []MysteryBoxMonth{{Month: "1970-01", Pulls: 505, FiveStars: 3}}) {
		t.Fatalf("monthly history: %+v", stats.Months)
	}
}

func TestMysteryBoxPullsFiltersAndPagination(t *testing.T) {
	engine, user := newPullTestUser(t)
	writeMysteryBoxItems(t, user)
	records := []model.Record{
		{Id: 53, UserId: user.Id, PoolType: 8, ItemId: 10010, Timestamp: 100},
		{Id: 54, UserId: user.Id, PoolType: 8, ItemId: 1002, Timestamp: 100},
		{Id: 55, UserId: user.Id, PoolType: 8, ItemId: 9010, Timestamp: 100},
		{Id: 56, UserId: user.Id, PoolType: 1, ItemId: 1001, Timestamp: 100},
		{Id: 57, UserId: user.Id + 1, PoolType: 8, ItemId: 1001, Timestamp: 100},
	}
	for id := uint64(1); id <= 52; id++ {
		records = append(records, model.Record{Id: id, UserId: user.Id, PoolType: 8, ItemId: 1001, Timestamp: 100})
	}
	if _, err := engine.Insert(&records); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	first, err := app.GetMysteryBoxPulls(user.Id, true, 0, 0, "", -1)
	if err != nil || first.Total != 52 || first.Page != 1 || first.PageSize != 50 || len(first.Records) != 50 || first.Records[0].ID != "52" || first.Records[49].ID != "3" {
		t.Fatalf("first Dolls page: %+v, %v", first, err)
	}
	last, err := app.GetMysteryBoxPulls(user.Id, true, 0, 0, "ＥＣＨＯ", 99)
	if err != nil || last.Total != 52 || last.Page != 2 || len(last.Records) != 2 || last.Records[0].ID != "2" || last.Records[1].ID != "1" {
		t.Fatalf("last Dolls page: %+v, %v", last, err)
	}
	for _, tc := range []struct {
		dollsOnly bool
		itemID    int64
		query     string
		wantTotal int
	}{
		{false, 0, "", 55}, {false, 0, "1001", 53},
		{false, 1001, "1001", 52}, {false, 1001, "weapon", 0}, {false, 10010, "echo", 1},
		{false, 1002, "", 1}, {true, 1002, "", 0}, {true, 10010, "echo", 0}, {true, 1001, "echo", 52},
	} {
		page, err := app.GetMysteryBoxPulls(user.Id, tc.dollsOnly, tc.itemID, 0, tc.query, 1)
		if err != nil || page.Total != tc.wantTotal || page.Records == nil || len(page.Records) != min(tc.wantTotal, recordedPullPageSize) {
			t.Fatalf("picks %+v: %+v, %v", tc, page, err)
		}
		for _, row := range page.Records {
			if tc.itemID > 0 && row.ItemID != tc.itemID {
				t.Fatalf("picks %+v returned reward %d", tc, row.ItemID)
			}
		}
	}
}

func TestMysteryBoxEmptyStats(t *testing.T) {
	_, user := newPullTestUser(t)
	info, err := NewApp().GetPoolInfo(user.Id, 8)
	if err != nil || info.MysteryBox == nil {
		t.Fatalf("missing Mystery Box stats: %+v, %v", info, err)
	}
	got, err := json.Marshal(info.MysteryBox)
	const want = `{"dolls":[],"rewards":[],"rarities":[{"rank":2,"count":0},{"rank":3,"count":0},{"rank":4,"count":0},{"rank":5,"count":0}],"months":[],"recent100":{"pulls":0,"fiveStars":0,"unknown":0},"recent500":{"pulls":0,"fiveStars":0,"unknown":0},"undatedCount":0}`
	if err != nil || string(got) != want {
		t.Fatalf("empty stats JSON = %s, %v", got, err)
	}
}
