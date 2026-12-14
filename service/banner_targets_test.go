package service

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
)

func TestGachaTargetChoicesUseOnlyField36(t *testing.T) {
	fixture := gachaFixture(1, map[protowire.Number]string{
		22: "5:8011", 23: "5:8012", 27: "5:8013", 29: "5:8014",
	})
	_, _, tagSize := protowire.ConsumeTag(fixture)
	row, _ := protowire.ConsumeBytes(fixture[tagSize:])
	row = protowire.AppendVarint(protowire.AppendTag(row, 37, protowire.VarintType), 8110)
	packRow := func(row []byte) []byte {
		return protowire.AppendBytes(protowire.AppendTag(nil, 1, protowire.BytesType), row)
	}
	withoutChoices, ranks, err := parseGachaPools(packRow(row))
	if err != nil || len(withoutChoices[100].TargetIDs) != 0 || ranks[8011] != 5 || ranks[8012] != 5 {
		t.Fatalf("default and reward fields must not become choices: %+v %v %v", withoutChoices, ranks, err)
	}

	row = protowire.AppendVarint(protowire.AppendTag(row, 36, protowire.VarintType), 8301)
	packed := protowire.AppendVarint(nil, 8201)
	packed = protowire.AppendVarint(packed, 8401)
	row = protowire.AppendBytes(protowire.AppendTag(row, 36, protowire.BytesType), packed)
	row = protowire.AppendVarint(protowire.AppendTag(row, 36, protowire.VarintType), 8101)
	pools, _, err := parseGachaPools(packRow(row))
	if err != nil || !slices.Equal(pools[100].TargetIDs, []int64{8301, 8201, 8401, 8101}) {
		t.Fatalf("choices lost wire order: %+v %v", pools, err)
	}
	row = protowire.AppendBytes(protowire.AppendTag(row, 36, protowire.BytesType), []byte{0x80})
	pools, ranks, err = parseGachaPools(packRow(row))
	if err != nil || len(pools[100].TargetIDs) != 0 || ranks[8011] != 5 {
		t.Fatalf("malformed choices must leave other metadata usable: %+v %v %v", pools, ranks, err)
	}
}
