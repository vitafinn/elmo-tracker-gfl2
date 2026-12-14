package handler

import (
	"ElmoBeacon/model"
	"ElmoBeacon/pb"
	"ElmoBeacon/service"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"xorm.io/xorm"
)

func targetBannerFixture(id, poolType, nameID, start, end uint64, choices ...uint64) []byte {
	var row, packed []byte
	for i, value := range []uint64{id, poolType, start, end} {
		field := []protowire.Number{1, 4, 7, 8}[i]
		row = protowire.AppendVarint(protowire.AppendTag(row, field, protowire.VarintType), value)
	}
	name := protowire.AppendVarint(protowire.AppendTag(nil, 1, protowire.VarintType), nameID)
	row = protowire.AppendBytes(protowire.AppendTag(row, 9, protowire.BytesType), name)
	for _, choice := range choices {
		packed = protowire.AppendVarint(packed, choice)
	}
	row = protowire.AppendBytes(protowire.AppendTag(row, 36, protowire.BytesType), packed)
	return protowire.AppendBytes(protowire.AppendTag(nil, 1, protowire.BytesType), row)
}

func insertLegacyBannerTargets(t *testing.T, engine *xorm.Engine, accountID, bannerID int64, changes ...BannerTargetChange) {
	t.Helper()
	for _, change := range changes {
		setting := model.Setting{
			Key:   fmt.Sprintf("bannerTarget:%d:%d:%d", accountID, bannerID, change.Effective),
			Value: fmt.Sprint(change.TargetID),
		}
		if _, err := engine.Insert(&setting); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBannerTargetsAPIAndStandardHistoryAgree(t *testing.T) {
	app, engine := dataSettingsFixture(t)
	user := model.User{Id: 1, GameDataDir: t.TempDir()}
	if _, err := engine.ID(user.Id).Cols("game_data_dir").Update(&user); err != nil {
		t.Fatal(err)
	}
	const base = standardSelectorUSStart
	now := uint64(time.Now().Unix())
	banners := targetBannerFixture(1001, 1, 41, 0, 0, 8201, 8101)
	banners = append(banners, targetBannerFixture(3001, 6, 42, now-300, now+300, 8101)...)
	banners = append(banners, targetBannerFixture(3002, 6, 42, now-400, now-300, 8101)...)
	banners = append(banners, targetBannerFixture(3003, 6, 42, now+300, now+400, 8101)...)
	banners = append(banners, targetBannerFixture(252001, 6, 559138, now-300, now+300, 8101)...)
	banners = append(banners, targetBannerFixture(3101, 7, 42, now-300, now+300, 8201)...)
	banners = append(banners, targetBannerFixture(253001, 7, 559139, now-300, now+300, 8201)...)
	writePullTable(t, user, "GachaData", banners)
	for name, table := range map[string]proto.Message{
		"ItemData": &pb.ItemData{Units: []*pb.Item{
			{Id: 8101, Rank: 5, Type: 10, Name: &pb.LanguageStringData{Id: 51}},
			{Id: 8201, Rank: 5, Type: 20, Name: &pb.LanguageStringData{Id: 52}},
		}},
		"LangPackageTableJajpData": &pb.LangPackageTableJajpData{Units: []*pb.LangPackageTableJajp{
			{Id: 41, Content: "Standard JP"}, {Id: 51, Content: "Doll JP"}, {Id: 52, Content: "Weapon JP"},
		}},
	} {
		data, err := proto.Marshal(table)
		if err != nil {
			t.Fatal(err)
		}
		writePullTable(t, user, name, data)
	}

	records := []model.Record{
		{Id: 1, UserId: 1, PoolType: 1, PoolId: 1001, ItemId: 8101, Timestamp: base + 100},
		{Id: 2, UserId: 1, PoolType: 1, PoolId: 1001, ItemId: 8201, Timestamp: base + 200},
		{Id: 3, UserId: 1, PoolType: 1, PoolId: 1001, ItemId: 8101, Timestamp: base + 300},
		{Id: 4, UserId: 1, PoolType: 1, PoolId: 1001, ItemId: 8201, Timestamp: base + 300},
		{Id: 5, UserId: 1, PoolType: 1, PoolId: 1001, ItemId: 8201, Timestamp: base + 400},
		{Id: 6, UserId: 1, PoolType: 1, PoolId: 1001, ItemId: 8101, Timestamp: base + 500},
		{Id: 7, UserId: 2, PoolType: 1, PoolId: 1001, ItemId: 8101, Timestamp: base + 600},
		{Id: 8, UserId: 1, PoolType: 6, PoolId: 252001, ItemId: 8101, Timestamp: int64(now)},
	}
	if _, err := engine.Insert(&records); err != nil {
		t.Fatal(err)
	}
	if err := app.SetSelectorOutcome(1, "8", "loss"); err != nil {
		t.Fatal(err)
	}
	insertLegacyBannerTargets(t, engine, 1, 1001, BannerTargetChange{base + 200, 0}, BannerTargetChange{base + 300, 8201},
		BannerTargetChange{base + 500, 8101}, BannerTargetChange{base + 501, -1})
	insertLegacyBannerTargets(t, engine, 2, 1001, BannerTargetChange{base + 200, 0})
	want := []string{"unknown", "unselected", "loss", "guaranteed", "win", "unknown"}
	readouts, err := app.GetBannerTargets(1, 1, "ja")
	if err != nil || len(readouts) != 1 {
		t.Fatalf("Standard target readout: %+v, %v", readouts, err)
	}
	standard := readouts[0]
	if standard.Name != "Standard JP" || standard.Status != "active" || standard.EndTime != 0 ||
		standard.Wins != 1 || standard.Losses != 1 || standard.Guaranteed != 1 || standard.Unknown != 2 || standard.Unselected != 1 {
		t.Fatalf("unexpected Standard summary: %+v", standard)
	}
	options := []BannerTargetOption{{8201, "Weapon JP", 3, "weapon"}, {8101, "Doll JP", 3, "doll"}}
	if !reflect.DeepEqual(standard.Options, options) || len(standard.Results) != len(want) {
		t.Fatalf("unexpected options or saved pulls: %+v", standard)
	}
	for i, result := range standard.Results {
		if result.Outcome != want[i] {
			t.Fatalf("result %d = %+v, want %s", i, result, want[i])
		}
	}
	pool, err := app.GetPoolInfo(1, 1)
	if err != nil || len(pool.RecordList) != 6 || pool.Rank5Count != 6 || pool.MissingCount != 0 || pool.StoredCount != 0 || pool.Pity.Cap != 80 {
		t.Fatalf("unexpected pool history or pity: %+v, %v", pool, err)
	}
	page, err := app.GetFilteredHistory(1, HistoryFilter{AcrossPools: true}, 1)
	if err != nil || page.Total != 7 || page.Records[0].Outcome != "loss" {
		t.Fatalf("cross-pool history lost the Custom/Reunion annotation: %+v, %v", page, err)
	}
	for i, outcome := range slices.Backward(want) {
		if pool.RecordList[len(want)-1-i].Outcome != outcome || page.Records[len(want)-i].Outcome != outcome {
			t.Fatalf("history outcomes disagree: %+v %+v", pool.RecordList, page.Records)
		}
	}
	filter := HistoryFilter{PoolType: 1, ItemID: 8201, StartInclusive: base + 300, Outcome: "guaranteed"}
	page, err = app.GetFilteredHistory(1, filter, 1)
	if err != nil || page.Total != 1 || page.Records[0].ID != "4" {
		t.Fatalf("filter lost prior off-target evidence: %+v, %v", page, err)
	}
	filter.Outcome, filter.StartInclusive = "unselected", 0
	page, err = app.GetFilteredHistory(1, filter, 1)
	if err != nil || page.Total != 1 || page.Records[0].ID != "2" {
		t.Fatalf("unselected filter: %+v, %v", page, err)
	}

	custom, err := app.GetBannerTargets(1, 6, "ja")
	if err != nil || len(custom) != 2 || custom[0].BannerID != 3001 || custom[0].Status != "active" ||
		custom[1].BannerID != 3002 || custom[1].Status != "expired" || len(custom[0].Results) != 0 {
		t.Fatalf("unpulled Custom periods: %+v, %v", custom, err)
	}
	encoded, err := json.Marshal(custom[0])
	if err != nil || !strings.Contains(string(encoded), `"changes":[]`) || !strings.Contains(string(encoded), `"results":[]`) {
		t.Fatalf("empty lists on the wire: %s, %v", encoded, err)
	}
	for displayType, bannerID := range map[int64]int64{-6: 252001, -7: 253001, 7: 3101} {
		periods, err := app.GetBannerTargets(1, displayType, "ja")
		if err != nil || len(periods) != 1 || periods[0].BannerID != bannerID {
			t.Fatalf("display type %d: %+v, %v", displayType, periods, err)
		}
	}
	data, err := json.Marshal(standard)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"targetId", "guarantee", "earliestTarget"} {
		if _, exists := fields[field]; exists {
			t.Fatalf("unexpected current target field %s: %s", field, data)
		}
	}
}

func TestStandardTargetHistoryKeepsUncertainEvidence(t *testing.T) {
	const doll, weapon = 8101, 8201
	meta := pullMetadata{
		gameServer: string(service.GameServerUS),
		pools:      map[int64]service.GachaPoolInfo{1001: {PoolType: 1, TargetIDs: []int64{doll, weapon}}},
		ranks:      map[int64]int{doll: 5, weapon: 5},
	}
	pull := func(at, id int64) model.Record {
		if at != 0 {
			at += standardSelectorUSStart
		}
		return model.Record{PoolType: 1, PoolId: 1001, Timestamp: at, ItemId: id}
	}
	for _, test := range []struct {
		name     string
		pulls    []model.Record
		changes  []BannerTargetChange
		outcomes []string
	}{
		{"unknown rarity interrupts guarantee", []model.Record{pull(20, weapon), pull(30, 9999), pull(40, doll)},
			[]BannerTargetChange{{10, doll}}, []string{"loss", "unknown"}},
		{"undated five-star may interrupt any observed sequence", []model.Record{pull(0, weapon), pull(20, weapon), pull(30, doll)},
			[]BannerTargetChange{{10, doll}}, []string{"unknown", "unknown", "unknown"}},
		{"changing and reselecting drops prior certainty", []model.Record{pull(20, weapon), pull(40, doll)},
			[]BannerTargetChange{{10, doll}, {25, weapon}, {30, doll}}, []string{"loss", "unknown"}},
		{"same target restatement preserves guarantee", []model.Record{pull(20, weapon), pull(40, doll)},
			[]BannerTargetChange{{10, doll}, {30, doll}}, []string{"loss", "guaranteed"}},
		{"contradiction exposes a gap", []model.Record{pull(20, weapon), pull(30, weapon), pull(40, doll)},
			[]BannerTargetChange{{10, doll}}, []string{"loss", "unknown", "unknown"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			for i := range test.changes {
				test.changes[i].Effective += standardSelectorUSStart
			}
			got := meta.summarizeBannerTargets(1, standardSelectorUSStart+100, test.pulls, map[int64][]BannerTargetChange{1001: test.changes}, nil, pullTargetOverlay{})[0]
			var outcomes []string
			for _, result := range got.Results {
				outcomes = append(outcomes, result.Outcome)
			}
			if !slices.Equal(outcomes, test.outcomes) {
				t.Fatalf("got %v, want %v", outcomes, test.outcomes)
			}
		})
	}
}

func TestBannerTargetsValidateStoredChangesWithoutInventingMetadata(t *testing.T) {
	engine, user := newPullTestUser(t)
	const base = standardSelectorUSStart
	prefix := fmt.Sprintf("bannerTarget:%d:1001:", user.Id)
	settings := []model.Setting{
		{Key: prefix + fmt.Sprint(base+20), Value: "0"}, {Key: prefix + fmt.Sprint(base+30), Value: "8101"},
		{Key: prefix + fmt.Sprint(base+40), Value: "-1"}, {Key: prefix + fmt.Sprint(base+40), Value: "0"},
		{Key: prefix + fmt.Sprint(base+50), Value: "-2"}, {Key: prefix + "052", Value: "0"},
		{Key: prefix + fmt.Sprint(base+60), Value: "bad"}, {Key: prefix + "70:80", Value: "0"},
		{Key: prefix + "253402300799", Value: "0"},
	}
	if _, err := engine.Insert(&settings); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Insert(&model.Record{UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: 1015, Timestamp: base + 35}); err != nil {
		t.Fatal(err)
	}
	got, err := NewApp().GetBannerTargets(user.Id, 1, "en")
	want := []BannerTargetChange{{base + 20, 0}, {base + 30, -1}, {base + 40, -1}, {base + 50, -1}, {base + 60, -1}}
	if err != nil || len(got) != 1 || !slices.Equal(want, got[0].Changes) || len(got[0].Options) != 0 ||
		got[0].Status != "unknown" || got[0].Results[0].Outcome != "unknown" {
		t.Fatalf("historical banner with missing metadata: %+v, %v", got, err)
	}
}
