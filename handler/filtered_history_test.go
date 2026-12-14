package handler

import (
	"ElmoBeacon/model"
	"ElmoBeacon/service"
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestFilteredHistoryPagesAndCSVStayAccountScoped(t *testing.T) {
	engine, account := newPullTestUser(t)
	other := account.Id + 1
	const longID uint64 = 9007199254740993
	rows := []model.Record{
		{Id: 1, UserId: account.Id, PoolType: 3, PoolId: 75, ItemId: 1003, Timestamp: 99},
		{Id: 2, UserId: account.Id, PoolType: 3, PoolId: 76, ItemId: 1003, Timestamp: 100},
		{Id: 3, UserId: account.Id, PoolType: 3, PoolId: 75, ItemId: 1003, Timestamp: 200},
		{Id: 4, UserId: account.Id, PoolType: 3, PoolId: 75, ItemId: 7999, Timestamp: 0},
		{Id: 5, UserId: account.Id, PoolType: 9, PoolId: 75, ItemId: 1003, Timestamp: 150},
		{Id: 6, UserId: account.Id, PoolType: 1, PoolId: 75, ItemId: 1003, Timestamp: 150},
		{Id: 7, UserId: other, PoolType: 3, PoolId: 75, ItemId: 1003, Timestamp: 150},
	}
	for i := range 53 {
		rows = append(rows, model.Record{Id: longID + uint64(i), UserId: account.Id, PoolType: 3, PoolId: 75, ItemId: 1003, Timestamp: int64(100 + i)})
	}
	if _, err := engine.Insert(&rows); err != nil {
		t.Fatal(err)
	}
	tx := engine.NewSession()
	defer tx.Close()
	metadata := historyMetadata{pullMetadata: pullMetadata{pools: map[int64]service.GachaPoolInfo{
		75: {PoolType: 3, StartTime: 100, EndTime: 200, UpItem: map[int64]struct{}{1003: {}}},
	}}, now: 300}
	all, err := queryHistory(tx, account.Id, HistoryFilter{PoolType: 3}, 1, metadata)
	if err != nil || all.Total != 57 || len(all.Records) != 50 || all.Coverage.Saved != 57 || all.Coverage.Undated != 1 || len(all.Banners) != 2 {
		t.Fatalf("unexpected indexed page: total=%d rows=%d coverage=%+v banners=%v err=%v", all.Total, len(all.Records), all.Coverage, all.Banners, err)
	}
	if all.Coverage.UnknownRank != 1 || all.Coverage.First != 99 || all.Coverage.Last != 200 {
		t.Fatalf("unexpected history coverage: %+v", all.Coverage)
	}
	filter := HistoryFilter{PoolType: 3, AcrossPools: true, Banner: "75", Query: "１００３", StartInclusive: 100, EndExclusive: 200, Rank: 5, Outcome: "featured"}
	second, err := queryHistory(tx, account.Id, filter, 99, metadata)
	if err != nil || second.Total != 53 || second.Page != 2 || len(second.Records) != 3 || second.Records[2].ID != strconv.FormatUint(longID, 10) {
		t.Fatalf("unexpected filtered page: %+v %v", second, err)
	}
	export, err := queryHistory(tx, account.Id, filter, 0, metadata)
	if err != nil || len(export.Records) != 53 || export.Records[52].ID != second.Records[2].ID {
		t.Fatalf("unexpected export: %d records, %v", len(export.Records), err)
	}
	export.Records[52].Name = " \u200b=2+2,\nquoted \"reward\""
	export.Records[52].BannerName = "\tunsafe"
	path := filepath.Join(t.TempDir(), "history.csv")
	if err := saveHistoryCSV(path, export.Records); err != nil {
		t.Fatal(err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(content), "\ufeffrecord_id,") || strings.Contains(string(content), "user_id") {
		t.Fatalf("unexpected CSV header")
	}
	parsed, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(content), "\ufeff"))).ReadAll()
	if err != nil || len(parsed) != 54 {
		t.Fatalf("CSV should contain a header and all matches: %d lines, %v", len(parsed), err)
	}
	last := parsed[53]
	if last[0] != "'9007199254740993" || last[3] != "'\tunsafe" || last[5] != "' \u200b=2+2,\nquoted \"reward\"" {
		t.Fatalf("CSV lost ID precision or allowed a formula: %q", last)
	}
	filter.Outcome, filter.Rank = "", 0
	cross, err := queryHistory(tx, account.Id, filter, 2, metadata)
	if err != nil || cross.Total != 55 || len(cross.Records) != 5 {
		t.Fatalf("indexed cross-pool results: total=%d rows=%d err=%v", cross.Total, len(cross.Records), err)
	}
}

func TestFilteredHistoryRetainsSelectorEvidenceOutsideFilters(t *testing.T) {
	engine, account := newPullTestUser(t)
	rows := []model.Record{
		{Id: 11, UserId: account.Id, PoolType: 6, PoolId: 252001, ItemId: 1003, Timestamp: 100},
		{Id: 12, UserId: account.Id, PoolType: 6, PoolId: 252001, ItemId: 1004, Timestamp: 200},
		{Id: 13, UserId: account.Id, PoolType: 6, PoolId: 252002, ItemId: 1004, Timestamp: 250},
		{Id: 14, UserId: account.Id, PoolType: 3, PoolId: 252002, ItemId: 1004, Timestamp: 300},
	}
	if _, err := engine.Insert(&rows); err != nil {
		t.Fatal(err)
	}
	tx := engine.NewSession()
	defer tx.Close()
	metadata := historyMetadata{annotations: map[string]string{"11": "loss"}}
	filter := HistoryFilter{PoolType: service.ReunionDolls, Query: "1004", StartInclusive: 150, Rank: 5, Outcome: "guaranteed"}
	result, err := queryHistory(tx, account.Id, filter, 1, metadata)
	if err != nil || result.Total != 1 || len(result.Records) != 1 || result.Records[0].ID != "12" || result.Records[0].Outcome != "guaranteed" {
		t.Fatalf("filtered outcome lost earlier selector evidence: %+v %v", result, err)
	}
	filter = HistoryFilter{AcrossPools: true}
	result, err = queryHistory(tx, account.Id, filter, 1, metadata)
	if err != nil || len(result.Records) != 4 {
		t.Fatalf("missing expected cross-pool records: %+v %v", result, err)
	}
	for i, want := range []string{"unknown", "initial", "guaranteed", "loss"} {
		if got := result.Records[i].Outcome; got != want {
			t.Errorf("row %d outcome %q, want %q", i, got, want)
		}
	}
}
