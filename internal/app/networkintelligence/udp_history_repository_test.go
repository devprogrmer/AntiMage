package networkintelligence

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/antimage/antimage/internal/app/migrations"
	_ "modernc.org/sqlite"
)

func openUDPHistoryTestDB(t *testing.T) *sql.DB {
	t.Helper()
	if os.Getenv("ANTIMAGE_HISTORY_TEST_DATABASE_URL") != "" {
		db := openDurableHistoryTestDB(t)
		var count int
		if err := db.QueryRow("SELECT COUNT(*) FROM network_udp_quality_history").Scan(&count); err != nil || count != 0 {
			t.Fatalf("expected empty migrated UDP table: %d %v", count, err)
		}
		t.Cleanup(func() {
			if _, err := db.Exec("DELETE FROM network_udp_quality_history WHERE node_id IN (1,2,7)"); err != nil {
				t.Error(err)
			}
		})
		return db
	}
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	db.SetMaxOpenConns(1)
	ctx := context.Background()
	if err := migrations.RunMigrations(ctx, db, "sqlite"); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestDurableHistoryUDPSeparateMethodRetentionAndScope(t *testing.T) {
	db := openUDPHistoryTestDB(t)
	ctx := context.Background()
	repo := &HistoryRepository{DB: db, IncludeUDP: true}
	now := time.Now().UTC().Truncate(time.Millisecond)
	rtt, jitter := 42.5, 2.0
	p := DurableUDPQualityPoint{NodeID: 7, UserID: 42, Leg: "upload", ObservedAt: now, TransactionRTTMilliseconds: &rtt, JitterMilliseconds: &jitter, Samples: 2}
	for i := 0; i < 2; i++ {
		if err := repo.AddUDP(ctx, p, now); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := repo.ListUDP(ctx, 7, 42, now.Add(-time.Hour))
	if err != nil || len(rows) != 1 || rows[0].Samples != 2 || rows[0].TransactionRTTMilliseconds == nil || *rows[0].TransactionRTTMilliseconds != rtt {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	if old, err := repo.List(ctx, 7, 42, now.Add(-time.Hour)); err != nil || len(old) != 0 {
		t.Fatal("UDP leaked into TCP ACK storage", err)
	}
	if wrong, err := repo.ListUDP(ctx, 8, 42, now.Add(-time.Hour)); err != nil || len(wrong) != 0 {
		t.Fatal("cross-node history", err)
	}
	for _, change := range []func(*DurableUDPQualityPoint){
		func(p *DurableUDPQualityPoint) { p.Leg = "unknown" }, func(p *DurableUDPQualityPoint) { p.Samples = 0 },
		func(p *DurableUDPQualityPoint) { p.ObservedAt = now.Add(time.Second) }, func(p *DurableUDPQualityPoint) { p.ObservedAt = now.Add(-8 * 24 * time.Hour) },
		func(p *DurableUDPQualityPoint) { v := math.NaN(); p.TransactionRTTMilliseconds = &v }, func(p *DurableUDPQualityPoint) { p.TransactionRTTMilliseconds = nil },
	} {
		copy := p
		change(&copy)
		if err := repo.AddUDP(ctx, copy, now); err == nil {
			t.Fatal("invalid UDP sample admitted")
		}
	}
	if err := repo.Prune(ctx, now.Add(8*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if rows, err := repo.ListUDP(ctx, 7, 42, now.Add(-time.Hour)); err != nil || len(rows) != 0 {
		t.Fatal("idle retention missed UDP history", err)
	}
}

func TestDurableHistoryUDPAndTCPShareConcurrentCapacity(t *testing.T) {
	db := openUDPHistoryTestDB(t)
	ctx := context.Background()
	now := time.Now().UTC()
	if _, err := db.Exec("INSERT INTO network_quality_history (node_id,user_id,observed_at) VALUES (1,1,?)", now.UnixMilli()); err != nil {
		t.Fatal(err)
	}
	for seeded := 1; seeded < 99999; {
		count := min(seeded, 99999-seeded)
		if _, err := db.Exec(`INSERT INTO network_quality_history (node_id,user_id,observed_at) SELECT node_id,user_id+?,observed_at FROM network_quality_history WHERE node_id=1 AND user_id<=?`, seeded, count); err != nil {
			t.Fatal(err)
		}
		seeded += count
	}
	repo := &HistoryRepository{DB: db, IncludeUDP: true}
	results := make(chan error, 4)
	var wg sync.WaitGroup
	for i := range 4 {
		wg.Go(func() {
			if i%2 == 0 {
				results <- repo.Add(ctx, DurableQualityPoint{NodeID: 2, UserID: int64(i + 1), ObservedAt: now}, now)
			} else {
				value := 20.0
				results <- repo.AddUDP(ctx, DurableUDPQualityPoint{NodeID: 2, UserID: int64(i + 1), Leg: "upload", ObservedAt: now, TransactionRTTMilliseconds: &value, Samples: 1}, now)
			}
		})
	}
	wg.Wait()
	close(results)
	success := 0
	for err := range results {
		if err == nil {
			success++
		} else if err.Error() != "quality history capacity reached" {
			t.Fatal(err)
		}
	}
	var count int
	if err := db.QueryRow("SELECT (SELECT COUNT(*) FROM network_quality_history)+(SELECT COUNT(*) FROM network_udp_quality_history)").Scan(&count); err != nil || count != 100000 || success != 1 {
		t.Fatalf("combined cap: count=%d success=%d error=%v", count, success, err)
	}
	if err := repo.Prune(ctx, now.Add(8*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
}

func TestDurableHistoryUDPConcurrentReadsAtCapacity(t *testing.T) {
	db := openUDPHistoryTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	start := time.Now().UTC().Truncate(time.Millisecond).Add(-time.Minute)
	for _, leg := range []string{"upload", "download"} {
		if _, err := db.ExecContext(ctx, `INSERT INTO network_udp_quality_history
			(node_id,user_id,leg,observed_at,transaction_rtt_ms,samples) VALUES (7,42,?,?,20,1)`, leg, start.UnixMilli()); err != nil {
			t.Fatal(err)
		}
	}
	// 50000 observations per leg, created in bounded logarithmic insert batches.
	for seeded := 1; seeded < 50000; {
		add := min(seeded, 50000-seeded)
		if _, err := db.ExecContext(ctx, `INSERT INTO network_udp_quality_history
			(node_id,user_id,leg,observed_at,transaction_rtt_ms,samples)
			SELECT node_id,user_id,leg,observed_at+?,transaction_rtt_ms,samples
			FROM network_udp_quality_history WHERE node_id=7 AND user_id=42 AND observed_at<?`, seeded, start.UnixMilli()+int64(add)); err != nil {
			t.Fatal(err)
		}
		seeded += add
	}
	var count int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM network_udp_quality_history").Scan(&count); err != nil || count != 100000 {
		t.Fatalf("capacity fixture: rows=%d error=%v", count, err)
	}
	repo := &HistoryRepository{DB: db, IncludeUDP: true}
	began := time.Now()
	var wg sync.WaitGroup
	results := make(chan error, 8)
	for range 8 {
		wg.Go(func() {
			for range 4 {
				rows, err := repo.ListUDP(ctx, 7, 42, start)
				if err != nil {
					results <- err
					return
				}
				if len(rows) != 500 {
					results <- fmt.Errorf("bounded read: got %d rows", len(rows))
					return
				}
				for i, row := range rows {
					leg := "download"
					if i%2 == 1 {
						leg = "upload"
					}
					want := start.Add(time.Duration(49999-i/2) * time.Millisecond)
					if row.NodeID != 7 || row.UserID != 42 || row.Leg != leg || !row.ObservedAt.Equal(want) || row.Samples != 1 || row.TransactionRTTMilliseconds == nil || *row.TransactionRTTMilliseconds != 20 {
						results <- fmt.Errorf("row %d lost scope/order/measurement: %+v", i, row)
						return
					}
				}
			}
			results <- nil
		})
	}
	wg.Wait()
	close(results)
	for err := range results {
		if err != nil {
			t.Error(err)
		}
	}
	t.Logf("100000-row UDP history: 32 reads across 8 concurrent callers took %s", time.Since(began))
	rows, err := repo.ListUDP(ctx, 7, 42, start.Add(49999*time.Millisecond))
	if err != nil || len(rows) != 2 {
		t.Fatalf("inclusive cutoff: rows=%d error=%v", len(rows), err)
	}
	rows, err = repo.ListUDP(ctx, 7, 43, start)
	if err != nil || len(rows) != 0 {
		t.Fatalf("other account leaked rows=%d error=%v", len(rows), err)
	}
	if _, err := db.ExecContext(ctx, "DELETE FROM network_udp_quality_history WHERE node_id=7 AND user_id=42 AND leg='upload'"); err != nil {
		t.Fatal(err)
	}
	rows, err = repo.ListUDP(ctx, 7, 42, start)
	if err != nil || len(rows) != 500 {
		t.Fatalf("one-leg history: rows=%d error=%v", len(rows), err)
	}
	for i, row := range rows {
		if row.Leg != "download" || !row.ObservedAt.Equal(start.Add(time.Duration(49999-i)*time.Millisecond)) {
			t.Fatalf("one-leg row %d has wrong order: %+v", i, row)
		}
	}
}
