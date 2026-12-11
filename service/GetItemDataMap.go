package service

import (
	"ElmoBeacon/pb"
	"ElmoBeacon/util"

	"google.golang.org/protobuf/proto"
)

func GetItemDataMap(gameDataDir, gameServer string) (map[int64]*pb.Item, error) {
	if gameServer == string(GameServerCN) {
		gameServer = ""
	}
	data, err := util.ReadTableData(gameDataDir, gameServer, "ItemData")
	if err != nil {
		return nil, err
	}
	return parseItemData(data)
}

func parseItemData(data []byte) (map[int64]*pb.Item, error) {
	var table pb.ItemData
	if err := proto.Unmarshal(data, &table); err != nil {
		return nil, err
	}
	items := make(map[int64]*pb.Item, len(table.Units))
	for _, item := range table.Units {
		if item.GetId() <= 0 {
			continue
		}
		if item.Type == 0 {
			numbers, _, err := gachaFields(item.ProtoReflect().GetUnknown())
			if err != nil {
				return nil, err
			}
			// The current layout moves type and rank from fields 5/7 to 6/9.
			// Legacy field 6 is an icon string, so a numeric type selects the new layout.
			if numbers[6] > 0 {
				item.Type, item.Rank = numbers[6], numbers[9]
			}
		}
		items[item.Id] = item
	}
	return items, nil
}
