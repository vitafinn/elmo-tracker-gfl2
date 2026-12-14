package db

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"ElmoBeacon/model"
	"xorm.io/xorm"
	"xorm.io/xorm/names"
)

// Mirror the ordered read used by the ordinary history browser, including the
// rowid tie breaker required by older installations with repeated IDs.
func historyPageFixture(t testing.TB, count int) *xorm.Engine {
	t.Helper()
	engine, err := openDatabase(filepath.Join(t.TempDir(), "history browse (sample).db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { engine.Close() })
	_, err = engine.Exec(`WITH RECURSIVE numbers(n) AS (
		SELECT 1 UNION ALL SELECT n + 1 FROM numbers WHERE n < ?
	) INSERT INTO record (id,user_id,pool_type,pool_id,item_id,timestamp)
	SELECT n, 1, CASE WHEN n % 4 = 0 THEN 4 ELSE 3 END, 201, 1021 + (n % 75), 1700000000 + n / 10 FROM numbers`, count)
	if err != nil {
		t.Fatal(err)
	}
	return engine
}

func readFirstHistoryPage(engine *xorm.Engine) ([]model.Record, error) {
	var rows []model.Record
	err := engine.Where("user_id = ? AND pool_type = ?", 1, 3).Desc("timestamp", "id", "rowid").Limit(50).Find(&rows)
	return rows, err
}

func TestReopenWithHistoryIndex(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history #1.db")
	for i := 0; i < 3; i++ {
		engine, err := openDatabase(path)
		if err != nil {
			t.Fatalf("open %d: %v", i, err)
		}
		if i == 0 {
			_, err = engine.Exec(`INSERT INTO record(id,user_id,pool_type,pool_id,item_id,timestamp) VALUES(1,1,3,201,1021,1700000000)`)
			if err != nil {
				engine.Close()
				t.Fatal(err)
			}
		}
		rows, err := readFirstHistoryPage(engine)
		engine.Close()
		if err != nil || len(rows) != 1 || rows[0].Id != 1 {
			t.Fatalf("history changed on open %d: %v", i, err)
		}
	}
}

func TestExistingTrackerCanReopenHistory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "existing.db")
	current, err := openDatabase(path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = current.Exec(`INSERT INTO record (id,user_id,pool_type,pool_id,item_id,timestamp) VALUES(13,1,3,201,1021,1700000000)`)
	current.Close()
	if err != nil {
		t.Fatal(err)
	}
	// v0.2.6 uses Sync with its default index reconciliation settings.
	previous, err := xorm.NewEngine("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	previous.SetMapper(names.GonicMapper{})
	err = previous.Sync(new(model.User), new(model.Record), new(model.Setting))
	previous.Close()
	if err != nil {
		t.Fatalf("legacy startup: %v", err)
	}
	reopened, err := openDatabase(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	rows, err := readFirstHistoryPage(reopened)
	if err != nil || len(rows) != 1 || rows[0].Id != 13 {
		t.Fatalf("round trip changed history: %v", err)
	}
}

func TestOrderedHistoryPaging(t *testing.T) {
	engine := historyPageFixture(t, 1000)
	indexed, err := readFirstHistoryPage(engine)
	if err != nil || len(indexed) != 50 || indexed[0].Id != 999 || indexed[49].Id != 934 {
		t.Fatalf("unexpected indexed page size %d, error %v", len(indexed), err)
	}
	if _, err := engine.Exec(`DROP INDEX IDX_record_user_pool_time_id`); err != nil {
		t.Fatal(err)
	}
	baseline, err := readFirstHistoryPage(engine)
	if err != nil || !slices.Equal(indexed, baseline) {
		t.Fatalf("index changed the first page, error %v", err)
	}
}

func BenchmarkHistoryFirstPage(b *testing.B) {
	for _, count := range []int{10000, 50000, 100000} {
		for _, indexed := range []bool{false, true} {
			b.Run(fmt.Sprintf("rows=%d/index=%t", count, indexed), func(b *testing.B) {
				engine := historyPageFixture(b, count)
				if !indexed {
					if _, err := engine.Exec(`DROP INDEX IDX_record_user_pool_time_id`); err != nil {
						b.Fatal(err)
					}
				}
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					rows, err := readFirstHistoryPage(engine)
					if err != nil || len(rows) != 50 || rows[0].Id != uint64(count-1) {
						b.Fatalf("invalid page, error %v", err)
					}
				}
			})
		}
	}
}
