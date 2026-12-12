package service

import (
	"ElmoBeacon/pb"
	"ElmoBeacon/util"
	"strconv"

	"google.golang.org/protobuf/encoding/protowire"
)

// GetOutfitDollMap maps outfit item IDs to their owner doll item IDs.
func GetOutfitDollMap(dir, server string, items map[int64]*pb.Item) (map[int64]int64, error) {
	if len(items) == 0 {
		return nil, nil
	}
	if server == string(GameServerCN) {
		server = ""
	}
	data, err := util.ReadTableData(dir, server, "ClothesData")
	if err != nil {
		return nil, err
	}
	return parseOutfitDolls(data, items)
}

func parseOutfitDolls(data []byte, items map[int64]*pb.Item) (map[int64]int64, error) {
	owners := make(map[int64]int64)
	for len(data) > 0 {
		field, kind, size := protowire.ConsumeField(data)
		if size < 0 {
			return nil, protowire.ParseError(size)
		}
		if field == 1 && kind == protowire.BytesType {
			_, _, tagSize := protowire.ConsumeTag(data)
			row, _ := protowire.ConsumeBytes(data[tagSize:size])
			numbers, _, err := gachaFields(row)
			if err != nil {
				return nil, err
			}
			clothesID, dollID := numbers[1], numbers[21]
			if clothesID > 0 && dollID > 0 && items[dollID].GetType() == 10 {
				owners[clothesID] = dollID
			}
		}
		data = data[size:]
	}

	result := make(map[int64]int64)
	for id, item := range items {
		if item.GetType() != 13 {
			continue
		}
		_, texts, err := gachaFields(item.ProtoReflect().GetUnknown())
		if err != nil {
			continue
		}
		// ItemData stores the ClothesData row ID as a decimal string in field 18.
		clothesID, err := strconv.ParseInt(texts[18], 10, 64)
		if err == nil && owners[clothesID] > 0 {
			result[id] = owners[clothesID]
		}
	}
	return result, nil
}
