package service

import (
	"testing"

	"ElmoBeacon/pb"

	"google.golang.org/protobuf/encoding/protowire"
	"google.golang.org/protobuf/proto"
)

func TestItemTableLayouts(t *testing.T) {
	wireNumber := func(row []byte, field protowire.Number, value uint64) []byte {
		return protowire.AppendVarint(protowire.AppendTag(row, field, protowire.VarintType), value)
	}
	addRow := func(table []byte, item *pb.Item, extra []byte) []byte {
		t.Helper()
		row, err := proto.Marshal(item)
		if err != nil {
			t.Fatal(err)
		}
		return protowire.AppendBytes(protowire.AppendTag(table, 1, protowire.BytesType), append(row, extra...))
	}

	legacy := protowire.AppendString(protowire.AppendTag(nil, 6, protowire.BytesType), "legacy_icon")
	legacy = wireNumber(legacy, 9, 3)
	data := addRow(nil, &pb.Item{Id: 1028, Type: 10, Rank: 5}, legacy)

	current := protowire.AppendString(protowire.AppendTag(nil, 5, protowire.BytesType), "doll category")
	current = wireNumber(current, 6, 10)
	current = wireNumber(current, 9, 5)
	data = addRow(data, &pb.Item{Id: 1080, Name: &pb.LanguageStringData{Id: 123}}, current)

	current = wireNumber(nil, 6, 20)
	current = wireNumber(current, 9, 5)
	data = addRow(data, &pb.Item{Id: 10803, Rank: 3}, current)
	data = addRow(data, &pb.Item{Id: 300, Rank: 3}, wireNumber(nil, 6, 37))

	items, err := parseItemData(data)
	if err != nil {
		t.Fatal(err)
	}
	for id, expected := range map[int64][2]int64{1028: {10, 5}, 1080: {10, 5}, 10803: {20, 5}, 300: {37, 0}} {
		if item := items[id]; [2]int64{item.GetType(), item.GetRank()} != expected {
			t.Errorf("item %d has type %d and rank %d, want %v", id, item.GetType(), item.GetRank(), expected)
		}
	}
	if items[1080].GetName().GetId() != 123 {
		t.Fatal("current doll name was lost")
	}
}
