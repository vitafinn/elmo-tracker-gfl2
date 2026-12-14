package service

import (
	"ElmoBeacon/model"
	"ElmoBeacon/pb"
	"ElmoBeacon/request"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
	"xorm.io/xorm"
	"xorm.io/xorm/names"
)

func TestNormalizePoolTypes(t *testing.T) {
	got := NormalizePoolTypes([]int64{7, 6, 42, 0, -1, 6}, []int64{1, 42, 99})
	if !reflect.DeepEqual(got, []int64{1, 6, 7, 42, 99}) {
		t.Fatal(got)
	}
}

func gachaFixture(typ uint64, fields map[protowire.Number]string) []byte {
	row := protowire.AppendTag(nil, 1, protowire.VarintType)
	row = protowire.AppendVarint(row, 100)
	row = protowire.AppendTag(row, 4, protowire.VarintType)
	row = protowire.AppendVarint(row, typ)
	for field, text := range fields {
		row = protowire.AppendTag(row, field, protowire.BytesType)
		row = protowire.AppendString(row, text)
	}
	return protowire.AppendBytes(protowire.AppendTag(nil, 1, protowire.BytesType), row)
}

func TestGachaLayouts(t *testing.T) {
	for name, fields := range map[string]map[protowire.Number]string{
		"current": {21: "5:0.0189", 22: "5:1039:1015,4:1009", 27: "5:1039:1040", 35: "new artwork", 99: "future field"},
		"legacy":  {21: "5:1039:1015,4:1009", 29: "5:1039:1040"},
	} {
		t.Run(name, func(t *testing.T) {
			pools, ranks, err := parseGachaPools(gachaFixture(3, fields))
			if err != nil {
				t.Fatal(err)
			}
			if len(pools[100].UpItem) != 2 {
				t.Fatal(pools)
			}
			if _, ok := pools[100].UpItem[1015]; ok {
				t.Fatal("standard item counted as featured")
			}
			if ranks[1039] != 5 || ranks[1009] != 4 {
				t.Fatal(ranks)
			}
		})
	}
}

func TestLegacyBareFeaturedID(t *testing.T) {
	for _, tc := range []struct {
		name   string
		typ    uint64
		fields map[protowire.Number]string
		want   map[int64]struct{}
	}{
		{"doll", 3, map[protowire.Number]string{21: "5:1039:1015", 29: "1039"}, map[int64]struct{}{1039: {}}},
		{"weapon", 4, map[protowire.Number]string{21: "4:1009", 22: "5:10393:11016", 28: "10393"}, map[int64]struct{}{10393: {}}},
		{"already featured", 3, map[protowire.Number]string{21: "5:1039:1015", 28: "5:10393", 29: "1039"}, map[int64]struct{}{10393: {}}},
		{"current layout", 3, map[protowire.Number]string{21: "5:0.0189", 22: "5:1039", 29: "1039"}, map[int64]struct{}{}},
		{"lower rank", 4, map[protowire.Number]string{21: "4:1009", 22: "4:10393", 28: "10393"}, map[int64]struct{}{}},
		{"wrong roster", 3, map[protowire.Number]string{21: "5:1015", 22: "5:1039", 29: "1039"}, map[int64]struct{}{}},
		{"roster only", 4, map[protowire.Number]string{21: "4:1009", 22: "5:10393"}, map[int64]struct{}{}},
		{"selector", 6, map[protowire.Number]string{21: "5:1039", 29: "1039"}, map[int64]struct{}{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pools, _, err := parseGachaPools(gachaFixture(tc.typ, tc.fields))
			if got := pools[100].UpItem; err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("featured items = %v, want %v (error: %v)", got, tc.want, err)
			}
		})
	}
}

func TestGachaBannerMetadata(t *testing.T) {
	langID := func(id uint64) string {
		return string(protowire.AppendVarint(protowire.AppendTag(nil, 1, protowire.VarintType), id))
	}
	for _, tc := range []struct {
		title string
		want  int64
	}{{langID(81), 81}, {"legacy text", 0}, {"", 0}} {
		fixture := gachaFixture(3, map[protowire.Number]string{9: langID(42), 31: tc.title})
		_, _, tagSize := protowire.ConsumeTag(fixture)
		row, _ := protowire.ConsumeBytes(fixture[tagSize:])
		row = protowire.AppendVarint(protowire.AppendTag(row, 2, protowire.VarintType), 585)
		data := protowire.AppendBytes(protowire.AppendTag(nil, 1, protowire.BytesType), row)
		pools, _, err := parseGachaPools(data)
		if p := pools[100]; err != nil || p.Priority != 585 || p.NameID != 42 || p.TabNameID != tc.want {
			t.Fatalf("banner metadata = %+v, %v", p, err)
		}
	}
}

func TestBoxRewardTiers(t *testing.T) {
	for name, fields := range map[string]map[protowire.Number]string{
		"current": {21: "5:0.0189", 22: "5:1021,3:2:25:8301,2:1,4:0:-2:0.0189", 23: "4:11007", 27: "5:1039"},
		"legacy":  {21: "3:2:25:8301,2:1", 22: "5:1021,4:11007", 28: "5:1039"},
	} {
		t.Run(name, func(t *testing.T) {
			pools, ranks, err := parseGachaPools(gachaFixture(8, fields))
			want := map[int64]int{1: 2, 2: 3, 25: 3, 8301: 3, 1021: 5, 11007: 4}
			if err != nil || !reflect.DeepEqual(pools[100].BoxTiers, want) || ranks[2] != 0 {
				t.Fatalf("box tiers %v, fallback ranks %v, err %v", pools[100].BoxTiers, ranks, err)
			}
			pools, _, err = parseGachaPools(gachaFixture(3, fields))
			if err != nil || pools[100].BoxTiers != nil {
				t.Fatalf("normal pool metadata: %+v, %v", pools[100], err)
			}
		})
	}
}

func TestSelectorDefaultIsNotHistoricalChoice(t *testing.T) {
	for _, typ := range []uint64{6, 7} {
		pools, _, err := parseGachaPools(gachaFixture(typ, map[protowire.Number]string{27: "5:1039", 29: "5:10393"}))
		if err != nil || len(pools[100].UpItem) != 0 {
			t.Fatalf("%v %v", pools, err)
		}
	}
}

func TestGachaUnknownTypeAndMalformedData(t *testing.T) {
	pools, _, err := parseGachaPools(gachaFixture(42, map[protowire.Number]string{99: "future"}))
	if err != nil || pools[100].PoolType != 42 {
		t.Fatalf("%v %v", pools, err)
	}
	for _, data := range [][]byte{{0xff}, {0x0a, 0x7f, 0x01}, {0x0a, 0x01, 0xff}} {
		if _, _, err := parseGachaPools(data); err == nil {
			t.Fatalf("accepted malformed data %x", data)
		}
	}
}

func TestRankItems(t *testing.T) {
	got := rankItems("5：1039：1040, 4: 1009,3:11022,5:0.5:bad:-1234")
	want := map[int64]int{1039: 5, 1040: 5, 1009: 4, 11022: 3}
	if !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}

func TestPoolTypeServerDirectory(t *testing.T) {
	dir := t.TempDir()
	tableDir := filepath.Join(dir, "Table", "us")
	if err := os.MkdirAll(tableDir, 0755); err != nil {
		t.Fatal(err)
	}
	body, err := proto.Marshal(&pb.GachaTypeListData{Units: []*pb.GachaTypeList{{Id: 7}, {Id: 6}, {Id: 42}, {Id: 6}, {Id: 0}}})
	if err != nil {
		t.Fatal(err)
	}
	header := make([]byte, 4)
	binary.LittleEndian.PutUint32(header, 0)
	if err := os.WriteFile(filepath.Join(tableDir, "GachaTypeListData.bytes"), append(header, body...), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := GetGachaPoolTypeList(dir, "us")
	if err != nil || !reflect.DeepEqual(got, []int64{6, 7, 42}) {
		t.Fatalf("%v %v", got, err)
	}
}

// Optional read-only check against a local client; no account or network required.
func TestInstalledGachaTables(t *testing.T) {
	dir := os.Getenv("ELMOBEACON_TEST_GAME_DATA")
	if dir == "" {
		t.Skip("set ELMOBEACON_TEST_GAME_DATA to check local client tables")
	}
	ids, err := GetGachaPoolTypeList(dir, "us")
	if err != nil || len(ids) == 0 {
		t.Fatalf("types: %v %v", ids, err)
	}
	pools, ranks, err := GetGachaPoolMap(dir, "us")
	if err != nil || len(pools) == 0 || len(ranks) == 0 {
		t.Fatalf("pools=%d ranks=%d err=%v", len(pools), len(ranks), err)
	}
	t.Logf("Parsed %d categories, %d banners, %d item ranks", len(ids), len(pools), len(ranks))
}

func TestLegacyWeaponLayout(t *testing.T) {
	pools, ranks, err := parseGachaPools(gachaFixture(4, map[protowire.Number]string{22: "5:10393:11016,4:11015", 28: "5:10393"}))
	if err != nil {
		t.Fatal(err)
	}
	if len(pools[100].UpItem) != 1 || ranks[11015] != 4 {
		t.Fatalf("%v %v", pools, ranks)
	}
	if _, ok := pools[100].UpItem[10393]; !ok {
		t.Fatal("missing featured weapon")
	}
}

func importTestDB(t *testing.T) *xorm.Engine {
	t.Helper()
	engine, err := xorm.NewEngine("sqlite", filepath.Join(t.TempDir(), "import.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { engine.Close() })
	engine.SetMapper(names.GonicMapper{})
	if err := engine.Sync(new(model.User), new(model.Setting)); err != nil {
		t.Fatal(err)
	}
	// Production histories can contain duplicate legacy IDs across accounts
	// and categories. Exercise that schema explicitly.
	if _, err := engine.Exec(`CREATE TABLE record (id INTEGER, user_id INTEGER, pool_type INTEGER, pool_id INTEGER, item_id INTEGER, timestamp INTEGER)`); err != nil {
		t.Fatal(err)
	}
	return engine
}

func TestReviewedImportStopsIfAccountAppearsDuringFetch(t *testing.T) {
	engine := importTestDB(t)
	account := model.User{Uid: 321, GameServer: "us"}
	expected := int64(0)
	fetch := func(_ context.Context, _ string, _ int64) (request.GachaRecordListData, error) {
		if _, err := engine.Insert(&account); err != nil {
			t.Fatal(err)
		}
		return request.GachaRecordListData{RecordList: []request.GachaRecord{{PoolId: 201, ItemId: 1074, GachaTimestamp: 1700000000}}}, nil
	}
	if _, err := syncAccountHistory(t.Context(), engine, account, &expected, []int64{3}, nil, fetch); !errors.Is(err, ErrImportAccountChanged) {
		t.Fatalf("import with a changed destination = %v", err)
	}
	if count, err := engine.Count(new(model.Record)); err != nil || count != 0 {
		t.Fatalf("changed account saved %d pulls: %v", count, err)
	}
}

func TestImportReconcilesSameSecondAcrossPages(t *testing.T) {
	engine := importTestDB(t)
	user := model.User{Uid: 123, GameServer: "us", GameDataDir: "synthetic", LastBBSToken: "retained"}
	other := model.User{Uid: 456, GameServer: "us"}
	if _, err := engine.Insert(&user, &other); err != nil {
		t.Fatal(err)
	}
	const second = 1700000000
	const base = second * pullIDsPerSecond
	legacy := []model.Record{
		{Id: base, UserId: user.Id, PoolType: 6, PoolId: 200, ItemId: 20, Timestamp: second},
		{Id: base + 1, UserId: user.Id, PoolType: 6, PoolId: 200, ItemId: 10, Timestamp: second},
		{Id: base + 1, UserId: other.Id, PoolType: 9, PoolId: 300, ItemId: 40, Timestamp: second},
		{Id: base + 2, UserId: other.Id, PoolType: 9, PoolId: 300, ItemId: 40, Timestamp: second},
		{Id: base + 3, UserId: user.Id, PoolType: 7, PoolId: 300, ItemId: 40, Timestamp: second},
		{Id: base + 4, UserId: other.Id, PoolType: 9, PoolId: 300, ItemId: 40, Timestamp: second + 1},
	}
	annotationKey := "selector.outcome/" + strconv.FormatInt(user.Id, 10) + "/" + strconv.FormatUint(base+1, 10)
	if _, err := engine.Insert(&legacy, &model.Setting{Key: annotationKey, Value: "win"}); err != nil {
		t.Fatal(err)
	}
	pull := func(banner, item, stamp int64) request.GachaRecord {
		return request.GachaRecord{PoolId: banner, ItemId: item, GachaTimestamp: stamp}
	}
	a, b := pull(200, 10, second), pull(200, 20, second)
	c, newSecond, older := pull(252001, 10, second), pull(200, 30, second+1), pull(200, 99, second-1)
	pages := map[string]request.GachaRecordListData{
		"":        {RecordList: []request.GachaRecord{newSecond, a, a}, Next: "middle"},
		"middle":  {RecordList: []request.GachaRecord{b, c, a}, Next: "overlap"},
		"overlap": {RecordList: []request.GachaRecord{b, older}, Next: "older"},
	}
	var cursors []string
	fetch := func(_ context.Context, next string, poolType int64) (request.GachaRecordListData, error) {
		cursors = append(cursors, next)
		page, ok := pages[next]
		if poolType != 6 || !ok {
			t.Fatalf("unexpected fetch for pool %d cursor %q", poolType, next)
		}
		return page, nil
	}
	account := model.User{Uid: user.Uid, GameServer: user.GameServer, GameDataDir: "updated"}
	result, err := syncHistory(t.Context(), engine, account, []int64{6}, nil, fetch)
	if err != nil || !reflect.DeepEqual(result.DiffList, []SyncDiff{{ReunionDolls, 1}, {6, 4}}) {
		t.Fatalf("first sync = %+v, %v", result, err)
	}
	if !slices.Equal(cursors, []string{"", "middle", "overlap"}) {
		t.Fatalf("requested cursors = %q", cursors)
	}
	var saved []model.Record
	if err := engine.Where("user_id = ? AND pool_type = ?", user.Id, 6).Asc("id").Find(&saved); err != nil {
		t.Fatal(err)
	}
	want := append(slices.Clone(legacy[:2]),
		model.Record{Id: base + 5, UserId: user.Id, PoolType: 6, PoolId: 252001, ItemId: 10, Timestamp: second},
		model.Record{Id: base + 6, UserId: user.Id, PoolType: 6, PoolId: 200, ItemId: 20, Timestamp: second},
		model.Record{Id: base + 7, UserId: user.Id, PoolType: 6, PoolId: 200, ItemId: 10, Timestamp: second},
		model.Record{Id: base + 8, UserId: user.Id, PoolType: 6, PoolId: 200, ItemId: 10, Timestamp: second},
		model.Record{Id: base + 1000, UserId: user.Id, PoolType: 6, PoolId: 200, ItemId: 30, Timestamp: second + 1},
	)
	if !slices.Equal(saved, want) {
		t.Fatalf("saved pulls = %+v, want %+v", saved, want)
	}

	// On a retry, use a history whose newest saved second spans pages and
	// whose order and page boundaries differ from the first response.
	pages[""] = request.GachaRecordListData{RecordList: []request.GachaRecord{newSecond}, Next: "middle"}
	pages["middle"] = request.GachaRecordListData{RecordList: []request.GachaRecord{newSecond, b, c, a}, Next: "overlap"}
	pages["overlap"] = request.GachaRecordListData{RecordList: []request.GachaRecord{b, a, a, older}}
	result, err = syncHistory(t.Context(), engine, account, []int64{6}, nil, fetch)
	if err != nil || !reflect.DeepEqual(result.DiffList, []SyncDiff{{6, 1}}) {
		t.Fatalf("partially overlapping sync = %+v, %v", result, err)
	}
	pages[""] = request.GachaRecordListData{Next: "middle"}
	pages["middle"] = request.GachaRecordListData{RecordList: []request.GachaRecord{newSecond}, Next: "overlap"}
	pages["overlap"] = request.GachaRecordListData{RecordList: []request.GachaRecord{newSecond, a, b, c, a, b, a, older}}
	result, err = syncHistory(t.Context(), engine, account, []int64{6}, nil, fetch)
	if err != nil || len(result.DiffList) != 0 {
		t.Fatalf("reordered sync = %+v, %v", result, err)
	}
	var savedUser model.User
	if found, err := engine.ID(user.Id).Get(&savedUser); err != nil || !found || savedUser.GameDataDir != "updated" || savedUser.LastBBSToken != "retained" {
		t.Fatalf("saved account = %+v, %v", savedUser, err)
	}
	setting := model.Setting{Key: annotationKey}
	if found, err := engine.Get(&setting); err != nil || !found || setting.Value != "win" {
		t.Fatalf("saved annotation = %+v, %v", setting, err)
	}
}

type syntheticHistoryTransport func(*http.Request) (*http.Response, error)

func (fetch syntheticHistoryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return fetch(req)
}

func TestImportPageResponseBoundAndSafeErrors(t *testing.T) {
	const privateText = "synthetic-private-history-detail"
	for _, tc := range []struct {
		name, body, wantError string
		status                int
		wantAuthError         bool
	}{
		{name: "valid", body: `{"code":0,"data":{"list":[{"pool_id":6,"item":10,"time":100}],"next":"cursor"}}`, status: 200},
		{name: "HTTP unauthorized", body: privateText, wantError: "HTTP 401", status: http.StatusUnauthorized, wantAuthError: true},
		{name: "HTTP forbidden", body: privateText, wantError: "HTTP 403", status: http.StatusForbidden, wantAuthError: true},
		{name: "HTTP failure", body: privateText, wantError: "HTTP 502", status: 502},
		{name: "unclassified body code", body: `{"code":401}`, wantError: "code 401", status: 200},
		{name: "upstream failure", body: `{"code":1,"message":"` + privateText + `"}`, wantError: "code 1", status: 200},
		{name: "malformed", body: privateText, wantError: "invalid history response", status: 200},
		{name: "oversized", body: strings.Repeat(privateText, 60000), wantError: "exceeded the size limit", status: 200},
		{name: "missing page", body: `{"code":0,"data":null}`, wantError: "invalid history page", status: 200},
		{name: "oversized cursor", body: `{"code":0,"data":{"next":"` + strings.Repeat("x", 4097) + `"}}`, wantError: "cursor exceeded the size limit", status: 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			type contextKey struct{}
			ctx := context.WithValue(t.Context(), contextKey{}, "request context")
			client := &http.Client{Transport: syntheticHistoryTransport(func(r *http.Request) (*http.Response, error) {
				if r.URL.Scheme != "https" || r.Method != http.MethodPost || r.Header.Get("Authorization") != "synthetic-token" || r.Context().Value(contextKey{}) != "request context" {
					t.Fatal("history request lost method, authorization, HTTPS, or context")
				}
				if err := r.ParseForm(); err != nil || r.Form.Get("type_id") != "6" || r.Form.Get("next") != "cursor" {
					t.Fatalf("history request form = %v, %v", r.Form, err)
				}
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			})}
			page, err := request.FetchGachaRecordList(ctx, client, "http://history.invalid/", "synthetic-token", "cursor", 6)
			if errors.Is(err, request.ErrHistoryCredentialsRejected) != tc.wantAuthError {
				t.Fatalf("unexpected credentials classification: %v", err)
			}
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) || strings.Contains(err.Error(), privateText) {
					t.Fatalf("unexpected error: %v", err)
				}
			} else if err != nil || page.Next != "cursor" || !slices.Equal(page.RecordList, []request.GachaRecord{{GachaTimestamp: 100, PoolId: 6, ItemId: 10}}) {
				t.Fatalf("history page = %+v, %v", page, err)
			}
		})
	}
}

func TestOverlappingImportsReconcileAtCommit(t *testing.T) {
	engine := importTestDB(t)
	account := model.User{Uid: 123, GameServer: "us"}
	page := request.GachaRecordListData{RecordList: []request.GachaRecord{
		{GachaTimestamp: 101, PoolId: 600, ItemId: 2},
		{GachaTimestamp: 100, PoolId: 600, ItemId: 1},
		{GachaTimestamp: 100, PoolId: 600, ItemId: 1},
	}}
	fetch := func(context.Context, string, int64) (request.GachaRecordListData, error) { return page, nil }
	var first *SyncResult
	second, err := syncHistory(t.Context(), engine, account, []int64{6}, nil,
		func(ctx context.Context, _ string, _ int64) (request.GachaRecordListData, error) {
			// Interleave after the outer import reads the account, before it
			// acquires the writer guard. Both snapshots start with zero pulls.
			var err error
			first, err = syncHistory(ctx, engine, account, []int64{6}, nil, fetch)
			return page, err
		},
	)
	if err != nil || !reflect.DeepEqual(first.DiffList, []SyncDiff{{6, 3}}) || len(second.DiffList) != 0 {
		t.Fatalf("overlapping results = %+v and %+v, %v", first, second, err)
	}
	if users, err := engine.Count(&model.User{}); err != nil || users != 1 {
		t.Fatalf("account count = %d, %v", users, err)
	}
	if pulls, err := engine.Count(&model.Record{}); err != nil || pulls != 3 {
		t.Fatalf("pull count = %d, %v", pulls, err)
	}
}

func TestImportBoundsRequestsWithUniqueCursors(t *testing.T) {
	calls := 0
	fetch := func(context.Context, string, int64) (request.GachaRecordListData, error) {
		calls++
		return request.GachaRecordListData{Next: strconv.Itoa(calls)}, nil
	}
	_, err := stagePool(t.Context(), 6, 0, maxStagedPulls, fetch, func(string, int64, int, int) {})
	if calls != maxImportPagesPerPool || err == nil || !strings.Contains(err.Error(), "page limit") {
		t.Fatalf("history limit = %d requests, %v", calls, err)
	}
}

func TestImportRollsBackOnPagingOrWriteError(t *testing.T) {
	for _, failure := range []string{"repeated cursor", "second pool fetch", "second pool write", "first import write", "canceled"} {
		t.Run(failure, func(t *testing.T) {
			engine := importTestDB(t)
			account := model.User{Uid: 123, GameServer: "us", GameDataDir: "old"}
			if failure != "first import write" {
				if _, err := engine.Insert(&account); err != nil {
					t.Fatal(err)
				}
			}
			if failure == "second pool write" || failure == "first import write" {
				if _, err := engine.Exec(`CREATE TRIGGER reject_pool BEFORE INSERT ON record WHEN NEW.pool_type = 7 BEGIN SELECT RAISE(ABORT, 'synthetic insert failure'); END`); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			account.GameDataDir = "new"
			var calls int
			fetch := func(ctx context.Context, next string, poolType int64) (request.GachaRecordListData, error) {
				calls++
				page := request.GachaRecordListData{RecordList: []request.GachaRecord{{GachaTimestamp: 100, PoolId: poolType}}}
				if poolType == 7 {
					switch failure {
					case "repeated cursor":
						page.Next = "synthetic-private-cursor"
					case "second pool fetch":
						return page, errors.New("synthetic fetch failure")
					case "canceled":
						cancel()
						return page, ctx.Err()
					}
				}
				return page, nil
			}
			result, err := syncHistory(ctx, engine, account, []int64{6, 7}, nil, fetch, func(event ImportProgress) {
				if event.Stage == "syncDone" || event.Stage == "poolFetched" || event.Count != 0 {
					t.Errorf("reported a commit before the failing import completed: %+v", event)
				}
			})
			if result != nil || err == nil {
				t.Fatalf("got %+v, %v", result, err)
			}
			if failure == "repeated cursor" && (calls != 3 || !strings.Contains(err.Error(), "repeated page cursor") || strings.Contains(err.Error(), "synthetic-private-cursor")) {
				t.Fatalf("repeat handling: %d requests, %v", calls, err)
			}
			if failure == "canceled" && !errors.Is(err, context.Canceled) {
				t.Fatalf("cancellation = %v", err)
			}
			if count, err := engine.Count(&model.Record{}); err != nil || count != 0 {
				t.Fatalf("partial records = %d, %v", count, err)
			}
			var savedUser model.User
			found, err := engine.Where("uid = ? AND game_server = ?", account.Uid, account.GameServer).Get(&savedUser)
			if err != nil || found != (failure != "first import write") || (found && savedUser.GameDataDir != "old") {
				t.Fatalf("partial account write = %+v, found=%t, %v", savedUser, found, err)
			}
		})
	}
}
