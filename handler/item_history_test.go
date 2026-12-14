package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/pb"
	"ElmoBeacon/service"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"xorm.io/xorm"
	"xorm.io/xorm/names"
)

func TestInstalledCharacterHistory(t *testing.T) {
	path := os.Getenv("ELMOBEACON_TEST_DB")
	if path == "" {
		t.Skip("no database path")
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
	old := db.Engine
	db.Engine = engine
	t.Cleanup(func() { db.Engine = old; engine.Close() })
	var first model.Record
	found, err := engine.Where("item_id = ?", 1028).Get(&first)
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Skip("no Centaureissi records")
	}
	expected, err := engine.Where("user_id = ? AND item_id = ?", first.UserId, first.ItemId).Count(new(model.Record))
	if err != nil {
		t.Fatal(err)
	}
	records, err := NewApp().GetItemHistory(first.UserId, first.ItemId)
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(records)) != expected {
		t.Fatalf("got %d copies; raw history has %d", len(records), expected)
	}
	seen := map[string]bool{}
	for i, record := range records {
		if record.ItemID != first.ItemId || record.ItemType != 10 || seen[record.ID] {
			t.Fatalf("incorrect identity or duplicated record: %+v", record)
		}
		seen[record.ID] = true
		if i > 0 && records[i-1].Timestamp > record.Timestamp {
			t.Fatal("history is not chronological")
		}
		if record.Count <= 0 {
			t.Fatalf("missing acquisition sequence: %d", record.Count)
		}
	}
	t.Logf("Verified %d copies across imported categories without duplicating Custom/Reunion", len(records))
	weapon, err := NewApp().GetDollWeaponHistory(first.UserId, first.ItemId)
	if err != nil {
		t.Fatal(err)
	}
	if weapon.ItemID != 11056 || weapon.Name == "" {
		t.Fatalf("incorrect Centaureissi weapon: %d %q", weapon.ItemID, weapon.Name)
	}
	weaponCount, err := engine.Where("user_id = ? AND item_id = ?", first.UserId, weapon.ItemID).Count(new(model.Record))
	if err != nil {
		t.Fatal(err)
	}
	if int64(len(weapon.Records)) != weaponCount {
		t.Fatal("weapon history count differs from raw records")
	}
	for i, record := range weapon.Records {
		if record.ItemID != weapon.ItemID {
			t.Fatal("wrong weapon record")
		}
		if i > 0 && compareHistoryRecords(weapon.Records[i-1], record) > 0 {
			t.Fatal("weapon history not chronological")
		}
	}
}

func newPullTestUser(t testing.TB) (*xorm.Engine, model.User) {
	t.Helper()
	previousLocation := db.Location
	db.Location = db.DatabaseLocation{Path: filepath.Join(t.TempDir(), "pulls.db")}
	t.Cleanup(func() { db.Location = previousLocation })
	engine, err := xorm.NewEngine("sqlite", db.Location.Path)
	if err != nil {
		t.Fatal(err)
	}
	engine.SetMaxOpenConns(1)
	engine.SetMapper(names.GonicMapper{})
	previous := db.Engine
	db.Engine = engine
	t.Cleanup(func() { db.Engine = previous; engine.Close() })
	if err := engine.Sync(new(model.User), new(model.Record), new(model.Setting)); err != nil {
		t.Fatal(err)
	}
	user := model.User{GameDataDir: t.TempDir(), GameServer: "us"}
	if _, err := engine.Insert(&user); err != nil {
		t.Fatal(err)
	}
	return engine, user
}

func writePullTable(t *testing.T, user model.User, name string, data []byte) {
	t.Helper()
	dir := filepath.Join(user.GameDataDir, "Table")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".bytes"), append(make([]byte, 4), data...), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestRecordedPullsSearchAndPagination(t *testing.T) {
	engine, user := newPullTestUser(t)
	tables := map[string]proto.Message{
		"ItemData": &pb.ItemData{Units: []*pb.Item{
			{Id: 1001, Rank: 4, Name: &pb.LanguageStringData{Id: 42}},
			{Id: 10101, Rank: 3, Name: &pb.LanguageStringData{Id: 43}},
		}},
		"LangPackageTableEnusData": &pb.LangPackageTableEnusData{Units: []*pb.LangPackageTableEnus{{Id: 42, Content: "Écho—Unit"}}},
		"LangPackageTableZhtcData": &pb.LangPackageTableZhtcData{Units: []*pb.LangPackageTableZhtc{{Id: 42, Content: "回音人形"}}},
		"LangPackageTableJajpData": &pb.LangPackageTableJajpData{Units: []*pb.LangPackageTableJajp{{Id: 42, Content: "エコー"}}},
	}
	for name, table := range tables {
		data, err := proto.Marshal(table)
		if err != nil {
			t.Fatal(err)
		}
		writePullTable(t, user, name, data)
	}
	if _, err := engine.Insert(&model.Setting{Key: "lang", Value: "ja"}); err != nil {
		t.Fatal(err)
	}

	records := []model.Record{
		{Id: 1, UserId: user.Id, PoolType: 6, PoolId: 10, ItemId: 1001, Timestamp: 1},
		{Id: 54, UserId: user.Id, PoolType: 6, PoolId: 252001, ItemId: 1001, Timestamp: 200},
		{Id: 55, UserId: user.Id + 1, PoolType: 6, PoolId: 10, ItemId: 1001, Timestamp: 300},
	}
	for id := uint64(2); id <= 53; id++ {
		records = append(records, model.Record{Id: id, UserId: user.Id, PoolType: 6, PoolId: 10, ItemId: 10101, Timestamp: 100})
	}
	records[3].ItemId = 9010
	records[3].Timestamp = 101
	if _, err := engine.Insert(&records); err != nil {
		t.Fatal(err)
	}

	app := NewApp()
	first, err := app.GetRecordedPulls(user.Id, 6, "", -1)
	if err != nil || first.Page != 1 || first.PageSize != 50 || first.Total != 53 || len(first.Records) != 50 {
		t.Fatalf("first page: %+v, %v", first, err)
	}
	if row := first.Records[0]; row.ID != "2" || row.ItemID != 9010 || row.Rank != 0 {
		t.Fatalf("unknown pull: %+v", row)
	}
	for i, row := range first.Records[1:] {
		if row.ID != strconv.Itoa(53-i) || row.Rank != 3 {
			t.Fatalf("tied pulls sorted incorrectly at %d: %+v", i, row)
		}
	}
	last, err := app.GetRecordedPulls(user.Id, 6, "", 99)
	if err != nil || last.Page != 2 || len(last.Records) != 3 || last.Records[2].ID != "1" {
		t.Fatalf("last page: %+v, %v", last, err)
	}
	for _, query := range []string{"ＥＣＨＯ unit", "回音", "エコー", "１００１"} {
		got, err := app.GetRecordedPulls(user.Id, 6, query, 2)
		if err != nil || got.Total != 1 || got.Page != 1 || len(got.Records) != 1 || got.Records[0].ID != "1" || got.Records[0].Name != "エコー" || got.Records[0].Rank != 4 {
			t.Fatalf("search %q: %+v, %v", query, got, err)
		}
	}
	reunion, err := app.GetRecordedPulls(user.Id, -6, "回音", 1)
	if err != nil || reunion.Total != 1 || reunion.Records[0].ID != "54" {
		t.Fatalf("Reunion: %+v, %v", reunion, err)
	}
	encoded, err := json.Marshal(reunion)
	const want = `{"records":[{"id":"54","itemId":1001,"name":"エコー","rank":4,"bannerId":252001,"bannerName":"","timestamp":200}],"total":1,"page":1,"pageSize":50}`
	if err != nil || string(encoded) != want {
		t.Fatalf("bridge JSON: %s, %v", encoded, err)
	}
	empty, err := app.GetRecordedPulls(user.Id, 6, "no match", 99)
	if err != nil || empty.Page != 1 || empty.Total != 0 || empty.Records == nil {
		t.Fatalf("empty page: %+v, %v", empty, err)
	}
	if _, err := app.GetRecordedPulls(user.Id, 9, "", 1); err == nil {
		t.Fatal("expected outfit category to be rejected")
	}
}

func TestBannerRecordedPullsIsolationAndPagination(t *testing.T) {
	engine, user := newPullTestUser(t)
	records := []model.Record{
		{Id: 52, UserId: user.Id, PoolType: 6, PoolId: 11, ItemId: 9010, Timestamp: 200},
		{Id: 53, UserId: user.Id, PoolType: 6, PoolId: 252001, ItemId: 9010, Timestamp: 200},
		{Id: 54, UserId: user.Id + 1, PoolType: 6, PoolId: 10, ItemId: 9010, Timestamp: 200},
		{Id: 55, UserId: user.Id + 1, PoolType: 6, PoolId: 252001, ItemId: 9010, Timestamp: 200},
		{Id: 56, UserId: user.Id, PoolType: 7, PoolId: 10, ItemId: 9010, Timestamp: 200},
		{Id: 57, UserId: user.Id, PoolType: 7, PoolId: 253001, ItemId: 9010, Timestamp: 200},
		// Keep this unknown reward beyond the first unfiltered page.
		{Id: 1, UserId: user.Id, PoolType: 6, PoolId: 10, ItemId: 9010, Timestamp: 100},
	}
	for id := uint64(2); id <= 51; id++ {
		records = append(records, model.Record{Id: id, UserId: user.Id, PoolType: 6, PoolId: 10, ItemId: 9999, Timestamp: 100})
	}
	if _, err := engine.Insert(&records); err != nil {
		t.Fatal(err)
	}

	app := NewApp()
	first, err := app.GetBannerRecordedPulls(user.Id, 6, 10, "", 0)
	if err != nil || first.Total != 51 || first.Page != 1 || first.PageSize != 50 || len(first.Records) != 50 {
		t.Fatalf("first page: %+v, %v", first, err)
	}
	for i, row := range first.Records {
		if row.ID != strconv.Itoa(51-i) || row.BannerID != 10 {
			t.Fatalf("incorrect banner or newest-first order at %d: %+v", i, row)
		}
	}
	last, err := app.GetBannerRecordedPulls(user.Id, 6, 10, "", 99)
	if err != nil || last.Total != 51 || last.Page != 2 || len(last.Records) != 1 || last.Records[0].ID != "1" {
		t.Fatalf("last page: %+v, %v", last, err)
	}

	for _, test := range []struct {
		poolType, bannerID int64
		wantID             string
	}{
		{6, 10, "1"},
		{6, 11, "52"},
		{service.ReunionDolls, 252001, "53"},
		{7, 10, "56"},
		{service.ReunionWeapons, 253001, "57"},
		{6, 252001, ""},
		{service.ReunionDolls, 10, ""},
		{7, 253001, ""},
		{service.ReunionWeapons, 10, ""},
		{6, 12, ""},
	} {
		got, err := app.GetBannerRecordedPulls(user.Id, test.poolType, test.bannerID, " UNKNOWN #９０１０ ", 2)
		if err != nil || got.Page != 1 || got.PageSize != 50 || got.Records == nil {
			t.Fatalf("category %d banner %d: %+v, %v", test.poolType, test.bannerID, got, err)
		}
		if test.wantID == "" {
			if got.Total != 0 || len(got.Records) != 0 {
				t.Fatalf("category %d banner %d: expected empty page, got %+v", test.poolType, test.bannerID, got)
			}
			continue
		}
		if got.Total != 1 || len(got.Records) != 1 || got.Records[0].ID != test.wantID || got.Records[0].BannerID != test.bannerID || got.Records[0].Name != "Unknown #9010" {
			t.Fatalf("category %d banner %d: expected pull %s, got %+v", test.poolType, test.bannerID, test.wantID, got)
		}
	}

	for _, test := range []struct{ poolType, bannerID int64 }{{6, 0}, {6, -1}, {3, 10}, {9, 10}, {mysteryBoxPoolType, 10}} {
		if _, err := app.GetBannerRecordedPulls(user.Id, test.poolType, test.bannerID, "", 1); err == nil {
			t.Fatalf("accepted invalid category %d or banner %d", test.poolType, test.bannerID)
		}
	}
}

func TestPoolStatsAndAcquisitionWithMissingItemTable(t *testing.T) {
	engine, user := newPullTestUser(t)
	// A banner has rank evidence and a featured item absent from the item table.
	var banner []byte
	for _, field := range []struct{ tag, value uint64 }{{1, 10}, {4, 3}} {
		banner = protowire.AppendVarint(protowire.AppendTag(banner, protowire.Number(field.tag), protowire.VarintType), field.value)
	}
	banner = protowire.AppendString(protowire.AppendTag(banner, 22, protowire.BytesType), "4:21101,5:21105")
	banner = protowire.AppendString(protowire.AppendTag(banner, 27, protowire.BytesType), "5:21105:21106")
	title := protowire.AppendVarint(protowire.AppendTag(nil, 1, protowire.VarintType), 42)
	banner = protowire.AppendBytes(protowire.AppendTag(banner, 31, protowire.BytesType), title)
	writePullTable(t, user, "GachaData", protowire.AppendBytes(protowire.AppendTag(nil, 1, protowire.BytesType), banner))
	lang, err := proto.Marshal(&pb.LangPackageTableEnusData{Units: []*pb.LangPackageTableEnus{{Id: 42, Content: "Official tab title"}}})
	if err != nil {
		t.Fatal(err)
	}
	writePullTable(t, user, "LangPackageTableEnusData", lang)

	itemIDs := []int64{21101, 9010, 1015, 21105, 1015, 9010, 21106, 9010}
	records := make([]model.Record, 0, len(itemIDs))
	for i, id := range itemIDs {
		records = append(records, model.Record{Id: uint64(i + 1), UserId: user.Id, PoolType: 3, PoolId: 10, ItemId: id, Timestamp: 100})
	}
	if _, err := engine.Insert(&records); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	info, err := app.GetPoolInfo(user.Id, 3)
	if err != nil || info.TotalCount != 8 || info.Rank5Count != 4 || info.Rank4Count != 1 || info.Rank3Count != 0 || info.UnknownRankCount != 3 || info.StoredCount != 1 || !info.PityEstimated || info.MissingCount != 2 {
		t.Fatalf("pool stats: %+v, %v", info, err)
	}
	featured := info.RecordList[2]
	if featured.ID != "4" || featured.BannerName != "Official tab title" || !featured.TargetKnown || featured.IsMissing || featured.SequenceEstimated || featured.Count != 1 {
		t.Fatalf("featured membership and reset: %+v", featured)
	}
	history, err := app.GetItemHistory(user.Id, 21105)
	if err != nil || len(history) != 1 || history[0].CostBasis != "unknownRarity" || history[0].AcquisitionCount != 4 || history[0].PreviousLoss == nil {
		t.Fatalf("estimated loss cost: %+v, %v", history, err)
	}
	history, err = app.GetItemHistory(user.Id, 21106)
	if err != nil || len(history) != 1 || history[0].CostBasis != "unknownRarity" || history[0].AcquisitionCount != 2 || history[0].PreviousLoss != nil || !history[0].SequenceEstimated {
		t.Fatalf("unknown intervening pull: %+v, %v", history, err)
	}
	page, err := app.GetRecordedPulls(user.Id, 3, "9010", 1)
	if err != nil || page.Total != 3 || page.Records[0].Rank != 0 || page.Records[0].BannerName != featured.BannerName {
		t.Fatalf("missing metadata search: %+v, %v", page, err)
	}
}

func TestSelectorUnknownRarityIsolatedByBanner(t *testing.T) {
	engine, user := newPullTestUser(t)
	fixtures := []struct{ banner, item int64 }{
		{10, 9010}, {11, 1015}, {10, 1021}, {10, 1025}, {11, 9010},
		{10, 1027}, {12, 9010},
	}
	records := make([]model.Record, 0, len(fixtures))
	for i, fixture := range fixtures {
		records = append(records, model.Record{Id: uint64(i + 1), UserId: user.Id, PoolType: 6, PoolId: fixture.banner, ItemId: fixture.item, Timestamp: 100})
	}
	if _, err := engine.Insert(&records); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	if err := app.SetSelectorOutcome(user.Id, "2", "loss"); err != nil {
		t.Fatal(err)
	}
	// The loss on banner 11 is followed by an unidentified pull before its next five-star.
	if _, err := engine.Insert(&model.Record{Id: 8, UserId: user.Id, PoolType: 6, PoolId: 11, ItemId: 1028, Timestamp: 101}); err != nil {
		t.Fatal(err)
	}
	info, err := app.GetPoolInfo(user.Id, 6)
	if err != nil || info.TotalCount != 8 || info.UnknownRankCount != 3 || info.PendingPity != 1 || !info.PityEstimated || len(info.BannerPeriods) != 3 {
		t.Fatalf("selector stats: %+v, %v", info, err)
	}
	byID := make(map[string]DisplayRecord)
	for _, row := range info.RecordList {
		byID[row.ID] = row
	}
	for _, id := range []string{"3", "8"} {
		if got := byID[id]; got.Outcome != "unknown" || !got.SequenceEstimated || got.Count != 2 {
			t.Fatalf("selector assumed a guarantee over unknown rarity: %+v", got)
		}
	}
	if got := byID["6"]; got.SequenceEstimated || got.Count != 1 {
		t.Fatalf("unrelated uncertainty leaked into a completed sequence: %+v", got)
	}
	for _, p := range info.BannerPeriods {
		if p.UnknownRankCount != 1 || p.PityEstimated != (p.ID == 12) {
			t.Fatalf("banner pity: %+v", p)
		}
	}
}
