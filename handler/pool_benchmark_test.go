package handler

import (
	"strconv"
	"testing"
)

// Exercise the entire Standard overview, including sorting and rate-up history,
// with a disposable SQLite database and no installed game tables.
func BenchmarkStandardPoolSummary(b *testing.B) {
	for _, size := range []int{10000, 50000, 100000} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			engine, account := newPullTestUser(b)
			if _, err := engine.Exec(`WITH RECURSIVE series(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM series WHERE i < ?)
				INSERT INTO record(id,user_id,pool_type,pool_id,item_id,timestamp)
				SELECT i, ?, 1, 1001, CASE WHEN i%60=0 THEN 1003 ELSE 7002 END, 1700000000 + i / 10 FROM series`, size, account.Id); err != nil {
				b.Fatal(err)
			}
			if _, err := engine.Exec("CREATE INDEX IDX_record_user_pool_time_id ON record(user_id,pool_type,timestamp,id)"); err != nil {
				b.Fatal(err)
			}
			app := NewApp()
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				info, err := app.GetPoolInfo(account.Id, 1)
				if err != nil || info.TotalCount != int64(size) {
					b.Fatalf("expected %d rows, got %d, error %v", size, info.TotalCount, err)
				}
			}
		})
	}
}
