package handler

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"
	"ElmoBeacon/service"
	"encoding/csv"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"xorm.io/xorm"
)

func TestReviewPullTargetsStandardRange(t *testing.T) {
	engine, user := newPullTestUser(t)
	user.Uid = 123
	if _, err := engine.ID(user.Id).Cols("uid").Update(&user); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	const doll, weapon = 1015, 11016
	const at = standardSelectorUSStart + 60
	const firstID = 9007199254740993
	ids := []string{"9007199254740993", "9007199254740995", "9007199254740996", "9007199254740997"}
	writePullTable(t, user, "GachaData", targetBannerFixture(1001, 1, 41, 0, 0, doll, weapon))
	pulls := []model.Record{
		{Id: firstID + 3, UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: weapon, Timestamp: at},
		{Id: firstID + 1, UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: 1001, Timestamp: at},
		{Id: firstID + 2, UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: doll, Timestamp: at},
		{Id: firstID, UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: weapon, Timestamp: at},
	}
	if _, err := engine.Insert(&pulls); err != nil {
		t.Fatal(err)
	}
	insertLegacyBannerTargets(t, engine, user.Id, 1001, BannerTargetChange{at, weapon})
	get := func() BannerTargets {
		t.Helper()
		result, err := app.GetBannerTargets(user.Id, 1, "en")
		if err != nil || len(result) != 1 {
			t.Fatalf("readouts = %+v, %v", result, err)
		}
		return result[0]
	}
	before := get()
	preview, err := app.ReviewPullTargets(user.Id, 1, 1001, ids[:2], doll, false)
	if err != nil || len(preview) != 2 || preview[0].RecordID != ids[0] || preview[1].RecordID != ids[1] ||
		preview[0].ItemID != weapon || preview[0].Outcome != "loss" || preview[1].Outcome != "guaranteed" {
		t.Fatalf("preview = %+v, %v", preview, err)
	}
	for _, row := range preview {
		if !row.Reviewed || !row.Eligible || row.TargetID != doll {
			t.Fatalf("preview target = %+v", row)
		}
	}
	encoded, err := json.Marshal(preview[0])
	if err != nil || !strings.Contains(string(encoded), `"recordId":"9007199254740993"`) {
		t.Fatalf("review wire fields = %s, %v", encoded, err)
	}
	if !slices.Equal(before.Results, get().Results) {
		t.Fatal("preview changed saved rows")
	}
	saved, err := app.ReviewPullTargets(user.Id, 1, 1001, ids[:2], doll, true)
	if err != nil || !slices.Equal(saved, preview) {
		t.Fatalf("save = %+v, %v, preview = %+v", saved, err, preview)
	}
	archiveBeforeNewPull(t, engine, model.Record{Id: firstID + 4, UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: weapon, Timestamp: at})
	readout := get()
	if !slices.Equal(readout.Results[:2], saved) ||
		!slices.Equal(readout.Changes, before.Changes) || readout.Wins != 0 || readout.Losses != 1 || readout.Guaranteed != 1 || readout.Unknown != 2 {
		t.Fatalf("review summary = %+v", readout)
	}
	for i, row := range readout.Results[2:] {
		if row.RecordID != ids[2+i] || row.Reviewed || row.TargetID != []int64{weapon, unknownBannerTarget}[i] || row.Outcome != "unknown" {
			t.Fatalf("review leaked to another pull: %+v", row)
		}
	}
	pool, err := app.GetPoolInfo(user.Id, 1)
	if err != nil || pool.TargetAttempts != 1 || pool.TargetWins != 0 || pool.UnknownOutcomes != 2 || pool.Rank5Count != 4 || pool.StoredCount != 0 {
		t.Fatalf("pool stats = %+v, %v", pool, err)
	}
	for i, row := range pool.RecordList {
		if want := readout.Results[len(readout.Results)-1-i].Outcome; row.Outcome != want {
			t.Fatalf("pool result = %+v, want %s", row, want)
		}
	}
	copies, err := app.GetItemHistory(user.Id, doll)
	if err != nil || len(copies) != 1 || copies[0].Outcome != "guaranteed" {
		t.Fatalf("item history = %+v, %v", copies, err)
	}
	filter := HistoryFilter{PoolType: 1, ItemID: doll, Rank: 5, Outcome: "guaranteed", StartInclusive: at}
	for _, pageNumber := range []int{0, 1} {
		page, err := app.filteredHistory(user.Id, filter, pageNumber)
		if err != nil || page.Total != 1 || page.Records[0].ID != ids[1] || page.Records[0].TargetID != doll || page.Records[0].TargetName == "" {
			t.Fatalf("filtered history = %+v, %v", page, err)
		}
		if pageNumber == 0 {
			var output strings.Builder
			if err := writeHistoryCSV(&output, page.Records); err != nil {
				t.Fatal(err)
			}
			rows, err := csv.NewReader(strings.NewReader(output.String())).ReadAll()
			if err != nil || len(rows) != 2 || rows[1][9] != "guaranteed" || rows[1][11] != "1015" || rows[1][12] != page.Records[0].TargetName {
				t.Fatalf("reviewed CSV = %v, %v", rows, err)
			}
		}
	}
	for _, target := range []int64{0, -1, -2} {
		rows, err := app.ReviewPullTargets(user.Id, 1, 1001, ids[:1], target, true)
		want := target
		if target == -2 {
			want = weapon
		}
		if err != nil || len(rows) != 1 || rows[0].Reviewed != (target != -2) || rows[0].TargetID != want {
			t.Fatalf("target %d = %+v, %v", target, rows, err)
		}
	}
	if got := get(); !slices.Equal(got.Changes, before.Changes) || got.Results[1].Outcome != "unknown" {
		t.Fatalf("removal did not restore dated target or reset different-target evidence: %+v", got)
	}
}

func TestReviewPullTargetsDateOverrides(t *testing.T) {
	engine, user := newPullTestUser(t)
	user.Uid = 123
	if _, err := engine.ID(user.Id).Cols("uid").Update(&user); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	const banner, doll, weapon = 1001, 1015, 11016
	const at = standardSelectorUSStart
	writePullTable(t, user, "GachaData", targetBannerFixture(banner, 1, 41, 0, 0, doll, weapon))
	pulls := []model.Record{
		{Id: 1, UserId: user.Id, PoolType: 1, PoolId: banner, ItemId: doll, Timestamp: at - 1},
		{Id: 2, UserId: user.Id, PoolType: 1, PoolId: banner, ItemId: doll, Timestamp: at},
		{Id: 3, UserId: user.Id, PoolType: 1, PoolId: banner, ItemId: doll, Timestamp: at + 1},
		{Id: 4, UserId: user.Id, PoolType: 1, PoolId: banner, ItemId: weapon, Timestamp: at + 2},
		{Id: 5, UserId: user.Id, PoolType: 1, PoolId: banner, ItemId: doll, Timestamp: at + 3},
	}
	if _, err := engine.Insert(&pulls); err != nil {
		t.Fatal(err)
	}
	insertLegacyBannerTargets(t, engine, user.Id, banner, BannerTargetChange{at, doll}, BannerTargetChange{at + 1, 0}, BannerTargetChange{at + 2, weapon})
	get := func() BannerTargets {
		t.Helper()
		rows, err := app.GetBannerTargets(user.Id, 1, "en")
		if err != nil || len(rows) != 1 {
			t.Fatalf("banner targets = %+v, %v", rows, err)
		}
		return rows[0]
	}
	before := get()
	if len(before.Results) != 5 || before.Results[2].Outcome != "unselected" || before.Results[3].TargetID != weapon {
		t.Fatalf("dated choices = %+v", before.Results)
	}
	for i, target := range []int64{-1, 0} {
		if _, err := app.ReviewPullTargets(user.Id, 1, banner, []string{strconv.Itoa(3 + i)}, target, true); err != nil {
			t.Fatal(err)
		}
	}
	archiveBeforeNewPull(t, engine, model.Record{Id: 6, UserId: user.Id, PoolType: 1, PoolId: banner, ItemId: weapon, Timestamp: at + 4})
	after := get()
	if len(after.Results) != 6 || !slices.Equal(after.Changes, before.Changes) || after.BeforeSelector != 1 ||
		after.Unselected != 1 || after.Unknown != 3 || after.Losses != 1 || after.Guaranteed != 0 {
		t.Fatalf("reviewed banner = %+v", after)
	}
	for _, tc := range []struct {
		id      int
		outcome string
		target  int64
	}{
		{1, "beforeSelector", -1}, {2, "unknown", doll}, {3, "unknown", -1},
		{4, "unselected", 0}, {5, "loss", weapon}, {6, "unknown", -1},
	} {
		row := after.Results[tc.id-1]
		if row.Outcome != tc.outcome || row.TargetID != tc.target || row.Reviewed != (tc.id == 3 || tc.id == 4) || row.Eligible != (tc.id != 1) {
			t.Fatalf("banner row %d = %+v", tc.id, row)
		}
		atPull := row.Timestamp
		page, err := app.GetFilteredHistory(user.Id, HistoryFilter{
			AcrossPools: true, Banner: "1001", StartInclusive: atPull, EndExclusive: atPull + 1,
		}, 1)
		if err != nil || page.Total != 1 || len(page.Records) != 1 || page.Records[0].ID != strconv.Itoa(tc.id) ||
			page.Records[0].Outcome != tc.outcome || page.Records[0].TargetID != tc.target {
			t.Fatalf("date-filtered row %d = %+v, %v", tc.id, page, err)
		}
	}
	for outcome, want := range map[string][]string{
		"beforeSelector": {"1"}, "unknown": {"6", "3", "2"}, "unselected": {"4"}, "loss": {"5"}, "guaranteed": {},
	} {
		page, err := app.GetFilteredHistory(user.Id, HistoryFilter{PoolType: 1, Outcome: outcome}, 1)
		var ids []string
		for _, row := range page.Records {
			ids = append(ids, row.ID)
		}
		if err != nil || page.Total != len(want) || !slices.Equal(ids, want) {
			t.Fatalf("outcome filter %q = %v, total %d, %v, want %v", outcome, ids, page.Total, err, want)
		}
	}
	if _, err := app.ReviewPullTargets(user.Id, 1, banner, []string{"3", "4"}, -2, true); err != nil {
		t.Fatal(err)
	}
	reverted := get()
	if len(reverted.Results) != 6 || !slices.Equal(reverted.Results[:5], before.Results) ||
		!slices.Equal(reverted.Changes, before.Changes) {
		t.Fatalf("removing reviews did not restore dated choices: %+v", reverted)
	}
}

func archiveBeforeNewPull(t *testing.T, engine *xorm.Engine, record model.Record) {
	t.Helper()
	tx := engine.NewSession()
	defer tx.Close()
	if err := tx.Begin(); err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if ids, err := db.ReadLegacyBannerTargetRecords(tx, record.UserId); err != nil || ids != nil {
		t.Fatalf("reading or reviewing history wrote an archive: %v, %v", ids, err)
	}
	if err := db.ArchiveLegacyBannerTargets(tx, record.UserId); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Insert(&record); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func TestReviewPullTargetsValidationAndRollback(t *testing.T) {
	engine, user := newPullTestUser(t)
	user.Uid = 123
	if _, err := engine.ID(user.Id).Cols("uid").Update(&user); err != nil {
		t.Fatal(err)
	}
	other := model.User{Uid: 124, GameServer: user.GameServer, GameDataDir: user.GameDataDir}
	if _, err := engine.Insert(&other); err != nil {
		t.Fatal(err)
	}
	const doll, weapon = 1015, 11016
	const at = standardSelectorUSStart
	banners := targetBannerFixture(1001, 1, 41, 0, 0, doll, weapon)
	banners = append(banners, targetBannerFixture(1002, 1, 41, 0, 0, doll)...)
	writePullTable(t, user, "GachaData", banners)
	pulls := []model.Record{
		{Id: 1, UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: doll, Timestamp: at - 1},
		{Id: 2, UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: doll, Timestamp: at},
		{Id: 3, UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: weapon, Timestamp: at + 1},
		{Id: 4, UserId: other.Id, PoolType: 1, PoolId: 1001, ItemId: doll, Timestamp: at + 2},
		{Id: 5, UserId: user.Id, PoolType: 1, PoolId: 1002, ItemId: doll, Timestamp: at + 2},
		{Id: 6, UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: doll},
		{Id: 7, UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: doll, Timestamp: time.Now().Unix() + 3600},
		{Id: 8, UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: doll, Timestamp: at + 3},
		{Id: 8, UserId: user.Id, PoolType: 3, PoolId: 3001, ItemId: doll, Timestamp: at + 3},
		{Id: 9, UserId: user.Id, PoolType: 1, PoolId: 1001, ItemId: 1014, Timestamp: at + 4}, // Rank fallback without roster evidence.
	}
	if _, err := engine.Insert(&pulls); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	for _, ids := range [][]string{nil, {"1"}, {"4"}, {"5"}, {"6"}, {"7"}, {"8"}, {"9"}, {"02"}, {"2", "2"}, {"3", "2"}, {"2", "8"}, {"2", "999"}} {
		if got, err := app.ReviewPullTargets(user.Id, 1, 1001, ids, doll, true); err == nil {
			t.Fatalf("accepted invalid range %v: %+v", ids, got)
		}
	}
	if _, err := app.ReviewPullTargets(user.Id, 1, 1001, []string{"2"}, 9999, true); err == nil {
		t.Fatal("accepted a target outside the actual roster")
	}
	const validID = "2"
	lock, err := db.LockHistory()
	if err != nil {
		t.Fatal(err)
	}
	_, previewErr := app.ReviewPullTargets(user.Id, 1, 1001, []string{validID}, -1, false)
	_, saveErr := app.ReviewPullTargets(user.Id, 1, 1001, []string{validID}, -1, true)
	lock()
	if previewErr != nil || !errors.Is(saveErr, db.ErrHistoryBusy) {
		t.Fatalf("preview = %v, locked save = %v", previewErr, saveErr)
	}
	if _, err := app.ReviewPullTargets(user.Id, 1, 1001, []string{validID}, 0, true); err != nil {
		t.Fatal(err)
	}
	if _, err := engine.Exec(`CREATE TRIGGER fail_review BEFORE INSERT ON setting WHEN new.key GLOB 'pullTarget:*:3' BEGIN SELECT RAISE(ABORT, 'synthetic failure'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := app.ReviewPullTargets(user.Id, 1, 1001, []string{"2", "3"}, doll, true); err == nil {
		t.Fatal("expected transaction failure")
	}
	var settings []model.Setting
	if err := engine.Where("key GLOB 'pullTarget:*'").Find(&settings); err != nil || len(settings) != 1 ||
		settings[0].Key != db.PullTargetSettingsPrefix(user.Id)+validID || settings[0].Value != "0" {
		t.Fatalf("partial or invalid settings write: %+v, %v", settings, err)
	}
}

func TestReviewPullTargetsExpiredSelectors(t *testing.T) {
	engine, user := newPullTestUser(t)
	user.Uid = 123
	if _, err := engine.ID(user.Id).Cols("uid").Update(&user); err != nil {
		t.Fatal(err)
	}
	app := NewApp()
	const start = standardSelectorUSStart
	for i, banner := range []struct{ pool, id, name, item int64 }{
		{6, 3002, 42, 1015}, {service.ReunionDolls, 252001, 559138, 1015}, {service.ReunionWeapons, 253001, 559139, 11016},
	} {
		apiType := service.APIPoolType(banner.pool)
		writePullTable(t, user, "GachaData", targetBannerFixture(uint64(banner.id), uint64(apiType), uint64(banner.name), start, start+300, uint64(banner.item)))
		var pulls []model.Record
		var ids []string
		for j := range 3 {
			id := uint64(i*10 + j + 1)
			ids = append(ids, strconv.FormatUint(id, 10))
			pulls = append(pulls, model.Record{Id: id, UserId: user.Id, PoolType: apiType, PoolId: banner.id, ItemId: banner.item, Timestamp: start + 100 + int64(j)})
		}
		if _, err := engine.Insert(&pulls); err != nil {
			t.Fatal(err)
		}
		if err := app.SetSelectorOutcome(user.Id, ids[1], "loss"); err != nil {
			t.Fatal(err)
		}
		insertLegacyBannerTargets(t, engine, user.Id, banner.id, BannerTargetChange{start + 100, banner.item})
		if banner.pool < 0 {
			if _, err := app.ReviewPullTargets(user.Id, apiType, banner.id, ids, banner.item, false); err == nil {
				t.Fatal("accepted wrong display category")
			}
		}
		rows, err := app.ReviewPullTargets(user.Id, banner.pool, banner.id, ids, banner.item, true)
		if err != nil || len(rows) != len(ids) {
			t.Fatalf("expired review = %+v, %v", rows, err)
		}
		for j, want := range []string{"initial", "loss", "guaranteed"} {
			if rows[j].Outcome != want || !rows[j].Reviewed || rows[j].TargetID != banner.item {
				t.Fatalf("context changed selector outcome: %+v, want %s", rows[j], want)
			}
		}
		for _, target := range []int64{-1, 0} {
			rows, err := app.ReviewPullTargets(user.Id, banner.pool, banner.id, ids[1:2], target, true)
			if err != nil || len(rows) != 1 || rows[0].Outcome != "loss" || !rows[0].Reviewed || rows[0].TargetID != target {
				t.Fatalf("manual loss with target %d = %+v, %v", target, rows, err)
			}
			for _, want := range []struct {
				id, outcome string
				target      int64
			}{{ids[1], "loss", target}, {ids[2], "guaranteed", banner.item}} {
				filter := HistoryFilter{PoolType: banner.pool, Banner: strconv.FormatInt(banner.id, 10), Outcome: want.outcome}
				page, err := app.GetFilteredHistory(user.Id, filter, 1)
				if err != nil || page.Total != 1 || len(page.Records) != 1 || page.Records[0].ID != want.id ||
					page.Records[0].Outcome != want.outcome || page.Records[0].TargetID != want.target {
					t.Fatalf("expired filtered history = %+v, %v", page, err)
				}
			}
		}
	}
}
