package service

import (
	"ElmoBeacon/util"
	"fmt"
	"google.golang.org/protobuf/encoding/protowire"
	"strconv"
	"strings"
)

type GachaPoolInfo struct {
	PoolType      int64
	Priority      int64
	NameID        int64
	TabNameID     int64
	DisplaySuffix string // Optional display text on in-memory copies.
	StartTime     int64
	EndTime       int64
	UpItem        map[int64]struct{}
	BoxTiers      map[int64]int
	TargetIDs     []int64 // GachaData field 36, in client display order
}

func rankItems(data string) map[int64]int {
	return parseRankItems(data, 3, 1000)
}

// parseRankItems reads IDs only, ignoring rate decimals and malformed tokens.
func parseRankItems(data string, minRank int, minID int64) map[int64]int {
	result := make(map[int64]int)
	for _, group := range strings.Split(strings.ReplaceAll(data, "：", ":"), ",") {
		parts := strings.Split(strings.TrimSpace(group), ":")
		rank, err := strconv.Atoi(parts[0])
		if err != nil || rank < minRank || rank > 5 {
			continue
		}
		for _, token := range parts[1:] {
			id, err := strconv.ParseInt(strings.TrimSpace(token), 10, 64)
			if err == nil && id >= minID {
				result[id] = rank
			}
		}
	}
	return result
}

// Read only fields needed for statistics. In newer clients field 35 became a
// string, whereas the legacy generated message treats it as packed item IDs.
func gachaFields(data []byte) (map[protowire.Number]int64, map[protowire.Number]string, error) {
	return readGachaFields(data, nil)
}

func readGachaFields(data []byte, targetIDs *[]int64) (map[protowire.Number]int64, map[protowire.Number]string, error) {
	numbers := make(map[protowire.Number]int64)
	validTargets := true
	texts := make(map[protowire.Number]string)
	for len(data) > 0 {
		number, kind, n := protowire.ConsumeTag(data)
		if n < 0 {
			return nil, nil, protowire.ParseError(n)
		}
		data = data[n:]
		size := protowire.ConsumeFieldValue(number, kind, data)
		if size < 0 {
			return nil, nil, protowire.ParseError(size)
		}
		if number == 36 && targetIDs != nil && validTargets {
			switch kind {
			case protowire.VarintType:
				validTargets = appendTargetIDs(targetIDs, data[:size])
			case protowire.BytesType:
				packed, _ := protowire.ConsumeBytes(data)
				validTargets = appendTargetIDs(targetIDs, packed)
			default:
				validTargets = false
			}
			if !validTargets {
				*targetIDs = nil
			}
		}
		switch kind {
		case protowire.VarintType:
			value, _ := protowire.ConsumeVarint(data)
			numbers[number] = int64(value)
		case protowire.BytesType:
			value, _ := protowire.ConsumeBytes(data)
			texts[number] = string(value)
		}
		data = data[size:]
	}
	return numbers, texts, nil
}

func appendTargetIDs(ids *[]int64, data []byte) bool {
	for len(data) > 0 {
		value, n := protowire.ConsumeVarint(data)
		if n < 0 || int64(value) <= 0 {
			return false
		}
		*ids = append(*ids, int64(value))
		data = data[n:]
	}
	return true
}

// Optional names may be absent or use another representation in older tables.
func optionalLangStringID(text string) int64 {
	numbers, _, err := gachaFields([]byte(text))
	if err != nil || numbers[1] <= 0 {
		return 0
	}
	return numbers[1]
}

func parseGachaPools(data []byte) (map[int64]GachaPoolInfo, map[int64]int, error) {
	pools := make(map[int64]GachaPoolInfo)
	ranks := make(map[int64]int)
	for len(data) > 0 {
		field, kind, n := protowire.ConsumeTag(data)
		if n < 0 {
			return nil, nil, protowire.ParseError(n)
		}
		data = data[n:]
		size := protowire.ConsumeFieldValue(field, kind, data)
		if size < 0 {
			return nil, nil, protowire.ParseError(size)
		}
		if field == 1 && kind == protowire.BytesType {
			row, _ := protowire.ConsumeBytes(data)
			var targetIDs []int64
			numbers, texts, err := readGachaFields(row, &targetIDs)
			if err != nil {
				return nil, nil, err
			}
			id, typ := numbers[1], numbers[4]
			if id <= 0 || typ <= 0 {
				return nil, nil, fmt.Errorf("gacha row has no valid ID or type")
			}
			info := GachaPoolInfo{
				PoolType: typ, Priority: numbers[2], TabNameID: optionalLangStringID(texts[31]),
				StartTime: numbers[7], EndTime: numbers[8], UpItem: make(map[int64]struct{}), TargetIDs: targetIDs,
			}
			if name := texts[9]; name != "" {
				nameFields, _, err := gachaFields([]byte(name))
				if err != nil {
					return nil, nil, err
				}
				info.NameID = nameFields[1]
			}
			// Current layout: all items 22/23, featured dolls 27, weapons 29.
			// Legacy layout: all items 21/22, featured dolls 29, weapons 28.
			allFields, upFields := []protowire.Number{22, 23}, []protowire.Number{27, 29}
			legacyLayout := len(rankItems(texts[21])) > 0 || len(rankItems(texts[28])) > 0
			if legacyLayout {
				allFields, upFields = []protowire.Number{21, 22}, []protowire.Number{29, 28}
			}
			for _, f := range allFields {
				for itemID, rank := range rankItems(texts[f]) {
					ranks[itemID] = rank
				}
			}
			if typ == 8 {
				boxFields := allFields
				if len(parseRankItems(texts[21], 2, 1)) > 0 {
					boxFields = []protowire.Number{21, 22}
				}
				info.BoxTiers = make(map[int64]int)
				for _, f := range boxFields {
					for itemID, tier := range parseRankItems(texts[f], 2, 1) {
						info.BoxTiers[itemID] = tier
					}
				}
			}
			// Selector tables contain a default choice, not the player's historical choice.
			// Preserve the existing standard-item fallback for selector pools 6 and 7.
			if typ != 6 && typ != 7 {
				for _, f := range upFields {
					for itemID, rank := range rankItems(texts[f]) {
						if rank == 5 {
							info.UpItem[itemID] = struct{}{}
						}
					}
				}
			}
			if legacyLayout && len(info.UpItem) == 0 && (typ == 3 || typ == 4) {
				// The legacy parser accepted a bare featured ID. Require the
				// corresponding roster in this row to identify it as rank 5.
				featuredField, rosterField := protowire.Number(29), protowire.Number(21)
				if typ == 4 {
					featuredField, rosterField = 28, 22
				}
				itemID, err := strconv.ParseInt(strings.TrimSpace(texts[featuredField]), 10, 64)
				if err == nil && rankItems(texts[rosterField])[itemID] == 5 {
					info.UpItem[itemID] = struct{}{}
				}
			}
			pools[id] = info
		}
		data = data[size:]
	}
	return pools, ranks, nil
}

func GetGachaPoolMap(gameDataDir, gameServer string) (map[int64]GachaPoolInfo, map[int64]int, error) {
	if gameServer == string(GameServerCN) {
		gameServer = ""
	}
	data, err := util.ReadTableData(gameDataDir, gameServer, "GachaData")
	if err != nil {
		return nil, nil, err
	}
	return parseGachaPools(data)
}
