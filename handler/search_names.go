package handler

import (
	"ElmoBeacon/pb"
	"ElmoBeacon/service"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Missing optional language files must not prevent history from loading.
func searchLanguages(dir, server string, current map[int64]string, currentLocales ...string) []map[int64]string {
	currentLocale := ""
	if len(currentLocales) > 0 {
		currentLocale = currentLocales[0]
		switch currentLocale {
		case "", "en":
			currentLocale = "en"
		case "zh-CN":
			currentLocale = "zh-TW"
		}
	}
	cn := string(service.GameServerCN)
	languages := []map[int64]string{current}
	for _, alias := range []struct{ server, locale string }{{"", "en"}, {"", "zh-TW"}, {cn, ""}} {
		if (alias.server == cn && server == cn) || (alias.server != cn && server != cn && alias.locale == currentLocale) {
			continue
		}
		if names, err := service.GetLangDataMap(dir, alias.server, alias.locale); err == nil {
			languages = append(languages, names)
		}
	}
	return languages
}

func itemSearchNames(id int64, items map[int64]*pb.Item, languages []map[int64]string) []string {
	names := make([]string, 0, len(languages))
	item := items[id]
	if item == nil || item.Name == nil {
		return names
	}
	for _, language := range languages {
		name := strings.TrimSpace(language[item.Name.Id])
		if name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

func (metadata pullMetadata) bannerName(banner service.GachaPoolInfo) string {
	if banner.PoolType == 3 || banner.PoolType == 4 {
		if name := metadata.featuredItemNames(banner); name != "" {
			return name + banner.DisplaySuffix
		}
		if name := localizedPullName(banner.TabNameID, metadata.languages); name != "" {
			return name + banner.DisplaySuffix
		}
	}
	return localizedPullName(banner.NameID, metadata.languages)
}

func (metadata pullMetadata) featuredItemNames(banner service.GachaPoolInfo) string {
	ids := make([]int64, 0, len(banner.UpItem))
	for id := range banner.UpItem {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		name := localizedPullName(metadata.items[id].GetName().GetId(), metadata.languages)
		if name == "" {
			return ""
		}
		names = append(names, name)
	}
	return strings.Join(names, " / ")
}

func localizedPullName(nameID int64, languages []map[int64]string) string {
	if nameID <= 0 {
		return ""
	}
	for _, language := range languages {
		if name := strings.TrimSpace(language[nameID]); name != "" {
			return name
		}
	}
	return ""
}

func pullRewardName(itemID int64, names []string) string {
	if len(names) > 0 {
		return names[0]
	}
	return "Unknown #" + strconv.FormatInt(itemID, 10)
}

// Normalize compatibility characters, case, spacing, and punctuation as in
// record search. Decompose accents so plain keyboard input also matches them.
func normalizePullQuery(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsPunct(r) || unicode.IsMark(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFKD.String(value))
}
