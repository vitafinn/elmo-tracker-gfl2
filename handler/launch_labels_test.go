package handler

import (
	"ElmoBeacon/model"
	"ElmoBeacon/pb"
	"ElmoBeacon/service"
	"testing"
)

func TestInternationalRotationLabels(t *testing.T) {
	labels := map[int64]string{
		103001: " β", 106001: " α", 1019001: " β",
		102001: " β", 105001: " α", 1020001: " β",
	}
	for region, offset := range limitedServerOffset {
		for id, period := range launchPeriods {
			meta := pullMetadata{
				gameServer: region,
				items:      map[int64]*pb.Item{period.featured: {Name: &pb.LanguageStringData{Id: 11}}},
				languages:  []map[int64]string{{11: "装備名"}, {11: "English name"}},
			}
			offBanner := int64(1015)
			if period.poolType == 4 {
				offBanner = 11016
			}
			for _, timestamp := range []int64{period.start - offset, period.end - offset} {
				for _, result := range []struct {
					item    int64
					outcome string
				}{{period.featured, "featured"}, {offBanner, "offBanner"}} {
					pull := model.Record{PoolId: id, PoolType: period.poolType, ItemId: result.item, Timestamp: timestamp}
					banner := meta.recordedBanner(pull)
					if name := meta.bannerName(banner); name != "装備名"+labels[id] {
						t.Errorf("%s #%d at %d (%s): name = %q", region, id, timestamp, result.outcome, name)
					}
					if outcome := limitedOutcome(pull, banner, timestamp); outcome != result.outcome {
						t.Errorf("%s #%d at %d: outcome = %q, want %q", region, id, timestamp, outcome, result.outcome)
					}
				}
			}
			for _, timestamp := range []int64{period.start - offset - 1, period.end - offset + 1, 0} {
				pull := model.Record{PoolId: id, PoolType: period.poolType, Timestamp: timestamp}
				if suffix := meta.bannerForPull(pull).DisplaySuffix; suffix != "" {
					t.Errorf("%s #%d at %d: unexpected suffix %q outside launch window", region, id, timestamp, suffix)
				}
			}
		}
	}
}

func TestInternationalRotationLabelsLaterReuse(t *testing.T) {
	m := pullMetadata{gameServer: "intl"}
	for id, period := range archivedPeriods {
		if suffix := m.bannerForPull(model.Record{PoolId: id, PoolType: period.poolType, Timestamp: period.start}).DisplaySuffix; suffix != "" {
			t.Errorf("rotation %d inherited %q", id, suffix)
		}
	}
	for _, id := range []int64{102001, 105001} {
		// Even a later installed rerun with the original category and item is unlabeled.
		period := launchPeriods[id]
		start := archivedPeriods[id].start
		m.pools = map[int64]service.GachaPoolInfo{id: {
			PoolType:  period.poolType,
			StartTime: start,
			EndTime:   start + 86400,
			UpItem:    map[int64]struct{}{period.featured: {}},
		}}
		pull := model.Record{PoolId: id, PoolType: period.poolType, ItemId: period.featured, Timestamp: start}
		banner := m.bannerForPull(pull)
		if banner.DisplaySuffix != "" || limitedOutcome(pull, banner, start) != "featured" {
			t.Errorf("later rerun of #%d: %+v", id, banner)
		}
	}
}

func TestInternationalRotationLabelsInstalledMetadata(t *testing.T) {
	const id = int64(102001)
	for _, tc := range []struct {
		name, region, suffix       string
		id, recordType, bannerType int64
		featured, timestamp        int64
	}{
		{"exact weapon match", "intl", " β", id, 4, 4, 11038, launchPeriods[id].start},
		{"exact doll match", "intl", " α", 106001, 3, 3, 1032, launchPeriods[106001].start},
		{"wrong category", "intl", "", id, 3, 3, 11038, launchPeriods[id].start},
		{"non-limited record type", "intl", "", id, 5, 4, 11038, launchPeriods[id].start},
		{"conflicting featured item", "intl", "", id, 4, 4, 11053, launchPeriods[id].start},
		{"different full ID", "intl", "", 2001, 4, 4, 11038, launchPeriods[id].start},
		{"China", "cn", "", id, 4, 4, 11038, launchPeriods[id].start},
		{"unknown region", "", "", id, 4, 4, 11038, launchPeriods[id].start},
		{"before launch window", "intl", "", id, 4, 4, 11038, launchPeriods[id].start - 1},
		{"after launch window", "intl", "", id, 4, 4, 11038, launchPeriods[id].end + 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			meta := pullMetadata{gameServer: tc.region, pools: map[int64]service.GachaPoolInfo{tc.id: {
				PoolType:  tc.bannerType,
				StartTime:  tc.timestamp,
				EndTime:    tc.timestamp + 86400,
				UpItem:     map[int64]struct{}{tc.featured: {}},
			}}}
			pull := model.Record{PoolId: tc.id, PoolType: tc.recordType, Timestamp: tc.timestamp}
			if suffix := meta.bannerForPull(pull).DisplaySuffix; suffix != tc.suffix {
				t.Errorf("suffix = %q, want %q", suffix, tc.suffix)
			}
			if meta.pools[tc.id].DisplaySuffix != "" {
				t.Error("label leaked into installed metadata")
			}
		})
	}
}
