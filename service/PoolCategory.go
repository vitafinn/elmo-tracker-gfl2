package service

// Negative IDs are display-only categories, never remote API type IDs.
const (
	Exclusive      int64 = -5
	ReunionDolls   int64 = -6
	ReunionWeapons int64 = -7
)

const (
	BeginnerBannerID  int64 = 4001
	ExclusiveBannerID int64 = 4101
)

func APIPoolType(displayType int64) int64 {
	switch displayType {
	case Exclusive:
		return 5
	case ReunionDolls:
		return 6
	case ReunionWeapons:
		return 7
	default:
		return displayType
	}
}

// Exclusive shares API type 5 with Beginner, and Reunion shares types 6/7
// with Custom. Known banner IDs keep historical records separate when the
// installed client tables omit those banners.
func DisplayPoolType(apiType, bannerID int64, pools map[int64]GachaPoolInfo) int64 {
	if apiType == 5 && bannerID == ExclusiveBannerID {
		return Exclusive
	}
	info, known := pools[bannerID]
	if apiType == 6 && ((known && info.NameID == 559138) || bannerID == 252001) {
		return ReunionDolls
	}
	if apiType == 7 && ((known && info.NameID == 559139) || bannerID == 253001) {
		return ReunionWeapons
	}
	return apiType
}

func DisplayPoolTypes(apiTypes []int64, pools map[int64]GachaPoolInfo) []int64 {
	result := NormalizePoolTypes(apiTypes)
	seen := make(map[int64]bool)
	for bannerID, info := range pools {
		seen[DisplayPoolType(info.PoolType, bannerID, pools)] = true
	}
	for _, typ := range []int64{Exclusive, ReunionDolls, ReunionWeapons} {
		if seen[typ] {
			result = append(result, typ)
		}
	}
	return result
}
