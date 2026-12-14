package handler

import (
	"ElmoBeacon/model"
	"ElmoBeacon/pb"
	"encoding/json"
	"errors"
	"math"
	"testing"
	"time"
)

func TestImportSuccessSummaryAndReceiptPages(t *testing.T) {
	const userID = 400
	committed := make([]model.Record, 27)
	for i := range committed {
		committed[i] = model.Record{Id: uint64(i + 1), UserId: userID, Timestamp: int64(100 + i), PoolType: 3, ItemId: 1002}
	}
	committed[0].ItemId = 1001 // Four-star doll.
	committed[1].PoolType = 8  // No item grade available; doll ID alone is insufficient.
	committed[1].ItemId = 1003
	committed[2].PoolType = 9 // Outfit pool, even if an item grade exists.
	committed[3].PoolType = 73
	metadata := pullMetadata{items: map[int64]*pb.Item{1002: {Rank: 5}}}
	summary, rows := summarizeImportedPulls(committed, metadata)
	if summary.AddedCount != 27 || len(summary.Categories) != 4 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	group := summary.Categories[1]
	if group.Category != 3 || group.Count != 24 || group.FourStarCount != 1 || group.FiveStarCount != 23 || len(group.FiveStars) != 5 {
		t.Fatalf("unexpected targeted summary: %+v", group)
	}
	for i, category := range []int64{73, 9, 8, 3} {
		row := rows[23+i]
		if row.Category != category || row.Timestamp != int64(103-i) || (i < 3 && row.Rarity != 0) || (i == 3 && row.Rarity != 4) {
			t.Fatalf("unexpected display row: %+v", row)
		}
	}
	if rows[0].Reward.ItemID != "1002" || rows[0].Reward.Name != "" {
		t.Fatalf("missing ID fallback for synthetic item: %+v", rows[0])
	}

	app := NewApp()
	t.Cleanup(func() { importReceipts.Delete(app) })
	receipt := &importReceipt{token: "synthetic", expires: time.Now().Add(time.Minute), rows: rows}
	importReceipts.Store(app, receipt)
	first, err := app.GetImportPullPage(receipt.token, 0)
	if err != nil || len(first.Rows) != 25 || !first.HasMore || first.Rows[0].Timestamp != 126 {
		t.Fatalf("unexpected first page: %+v, %v", first, err)
	}
	last, err := app.GetImportPullPage(receipt.token, 1)
	if err != nil || len(last.Rows) != 2 || last.HasMore || last.Rows[0].Timestamp != 101 {
		t.Fatalf("unexpected last page: %+v, %v", last, err)
	}
	encoded, err := json.Marshal(last.Rows[0])
	if err != nil || string(encoded) != `{"Timestamp":101,"Reward":{"ItemID":"1003","Name":""},"Category":8,"Rarity":0}` {
		t.Fatalf("unexpected public fields: %s, %v", encoded, err)
	}
	for _, invalid := range []int{-1, 2, math.MaxInt} {
		if _, err := app.GetImportPullPage(receipt.token, invalid); !errors.Is(err, errImportReceiptUnavailable) {
			t.Errorf("page %d: %v", invalid, err)
		}
	}
	if _, err := NewApp().GetImportPullPage(receipt.token, 0); !errors.Is(err, errImportReceiptUnavailable) {
		t.Errorf("another app can read receipt: %v", err)
	}
	app.DismissImportReceipt("other-ticket")
	if _, err := app.GetImportPullPage(receipt.token, 0); err != nil {
		t.Errorf("wrong ticket invalidated the current receipt: %v", err)
	}
	app.DismissImportReceipt(receipt.token)
	if _, err := app.GetImportPullPage(receipt.token, 0); !errors.Is(err, errImportReceiptUnavailable) {
		t.Errorf("dismissed receipt can still be read: %v", err)
	}
	importReceipts.Store(app, &importReceipt{token: receipt.token, expires: time.Now().Add(-time.Minute), rows: rows})
	if _, err := app.GetImportPullPage(receipt.token, 0); !errors.Is(err, errImportReceiptUnavailable) {
		t.Errorf("expired receipt can still be read: %v", err)
	}
}
