package service

import (
	"ElmoBeacon/util"
	"strconv"
	"strings"

	"google.golang.org/protobuf/encoding/protowire"
)

// GetMysteryBoxPayouts returns quantities keyed by banner ID and reward ID.
// A Mystery Box uses the DropPackageData row whose ID equals its banner ID.
func GetMysteryBoxPayouts(gameDataDir, gameServer string, pools map[int64]GachaPoolInfo) (map[int64]map[int64]int64, error) {
	if gameServer == string(GameServerCN) {
		gameServer = ""
	}
	data, err := util.ReadTableData(gameDataDir, gameServer, "DropPackageData")
	if err != nil {
		return nil, err
	}
	return parseMysteryBoxPayouts(data, pools)
}

func parseMysteryBoxPayouts(data []byte, pools map[int64]GachaPoolInfo) (map[int64]map[int64]int64, error) {
	payouts := make(map[int64]map[int64]int64)
	for len(data) > 0 {
		field, kind, n := protowire.ConsumeTag(data)
		if n < 0 {
			return nil, protowire.ParseError(n)
		}
		data = data[n:]
		size := protowire.ConsumeFieldValue(field, kind, data)
		if size < 0 {
			return nil, protowire.ParseError(size)
		}
		if field == 1 && kind == protowire.BytesType {
			row, _ := protowire.ConsumeBytes(data)
			id, amounts, err := mysteryBoxPackage(row)
			if err != nil {
				return nil, err
			}
			if pool := pools[id]; pool.PoolType == 8 {
				for itemID := range amounts {
					if pool.BoxTiers[itemID] == 0 {
						delete(amounts, itemID)
					}
				}
				if _, duplicate := payouts[id]; duplicate {
					// Multiple rows with the same ID cannot identify a unique package.
					amounts = nil
				}
				payouts[id] = amounts
			}
		}
		data = data[size:]
	}
	return payouts, nil
}

func mysteryBoxPackage(data []byte) (int64, map[int64]int64, error) {
	var id int64
	var amounts map[int64]int64
	for len(data) > 0 {
		field, kind, n := protowire.ConsumeTag(data)
		if n < 0 {
			return 0, nil, protowire.ParseError(n)
		}
		data = data[n:]
		size := protowire.ConsumeFieldValue(field, kind, data)
		if size < 0 {
			return 0, nil, protowire.ParseError(size)
		}
		switch {
		case field == 1 && kind == protowire.VarintType:
			value, _ := protowire.ConsumeVarint(data)
			id = int64(value)
		case field == 2 && kind == protowire.BytesType:
			entry, _ := protowire.ConsumeString(data)
			// A reward entry stores item ID, quantity, and draw weight.
			item, rest, ok := strings.Cut(entry, ":")
			quantity, weight, weighted := strings.Cut(rest, ":")
			itemID, itemErr := strconv.ParseInt(item, 10, 64)
			amount, amountErr := strconv.ParseInt(quantity, 10, 64)
			if ok && itemErr == nil && itemID > 0 {
				if amounts == nil {
					amounts = make(map[int64]int64)
				}
				value, weightErr := strconv.ParseInt(weight, 10, 64)
				if !weighted || weightErr != nil || value <= 0 || amountErr != nil || amount <= 0 {
					amount = 0
				}
				if previous, found := amounts[itemID]; found && previous != amount {
					amount = 0
				}
				amounts[itemID] = amount
			}
		}
		data = data[size:]
	}
	return id, amounts, nil
}
