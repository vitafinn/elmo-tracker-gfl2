package service

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
)

func TestOutfitDollLinks(t *testing.T) {
	appendNumber := func(row []byte, field protowire.Number, value uint64) []byte {
		return protowire.AppendVarint(protowire.AppendTag(row, field, protowire.VarintType), value)
	}
	appendRow := func(table, row []byte) []byte {
		return protowire.AppendBytes(protowire.AppendTag(table, 1, protowire.BytesType), row)
	}
	var itemData []byte
	for _, item := range []struct {
		id, kind uint64
		clothes  string
	}{
		{101, 13, "201"},
		{102, 13, "202"},
		{103, 13, "203"},
		{104, 13, "missing"},
		{105, 20, "201"},
		{106, 13, "204"},
		{107, 13, "205"},
		{301, 10, ""},
		{302, 20, ""},
	} {
		row := appendNumber(nil, 1, item.id)
		row = appendNumber(row, 6, item.kind)
		if item.clothes != "" {
			row = protowire.AppendString(protowire.AppendTag(row, 18, protowire.BytesType), item.clothes)
		}
		itemData = appendRow(itemData, row)
	}
	items, err := parseItemData(itemData)
	if err != nil {
		t.Fatal(err)
	}

	var clothesData []byte
	for _, link := range []struct{ clothes, doll uint64 }{{201, 301}, {202, 302}, {203, 303}, {204, 0}} {
		row := appendNumber(nil, 1, link.clothes)
		if link.doll != 0 {
			row = appendNumber(row, 21, link.doll)
		}
		// A valid doll in field 40 must not substitute for a missing or invalid field 21.
		row = appendNumber(row, 40, 301)
		clothesData = appendRow(clothesData, row)
	}
	dir := t.TempDir()
	tableDir := filepath.Join(dir, "Table", "us")
	if err := os.MkdirAll(tableDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tableDir, "ClothesData.bytes"), append(make([]byte, 4), clothesData...), 0600); err != nil {
		t.Fatal(err)
	}
	owners, err := GetOutfitDollMap(dir, "us", items)
	if err != nil {
		t.Fatal(err)
	}
	if want := (map[int64]int64{101: 301}); !maps.Equal(owners, want) {
		t.Fatalf("outfit owners = %v, want %v", owners, want)
	}
}
