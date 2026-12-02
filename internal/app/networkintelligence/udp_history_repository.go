package networkintelligence

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Endpoint-free, protocol-distinct measurements. This is transaction timing,
// not ACK timing, packet loss, or a claim about a game executable.
type DurableUDPQualityPoint struct {
	NodeID, UserID                                 int64
	Leg                                            string
	ObservedAt                                     time.Time
	TransactionRTTMilliseconds, JitterMilliseconds *float64
	Samples                                        int64
}

type historyExecutor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func (r *HistoryRepository) pruneHistory(ctx context.Context, executor historyExecutor, now time.Time) error {
	cutoff := now.Add(-7 * 24 * time.Hour).UnixMilli()
	if _, err := executor.ExecContext(ctx, "DELETE FROM network_quality_history WHERE observed_at < ?", cutoff); err != nil {
		return err
	}
	if r.IncludeUDP {
		_, err := executor.ExecContext(ctx, "DELETE FROM network_udp_quality_history WHERE observed_at < ?", cutoff)
		return err
	}
	return nil
}

func (r *HistoryRepository) historyCount(ctx context.Context, tx *sql.Tx) (int, error) {
	query := "SELECT COUNT(*) FROM network_quality_history"
	if r.IncludeUDP {
		query = "SELECT (SELECT COUNT(*) FROM network_quality_history)+(SELECT COUNT(*) FROM network_udp_quality_history)"
	}
	var count int
	err := tx.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}

func validUDPHistoryPoint(p DurableUDPQualityPoint, now time.Time) bool {
	return p.NodeID > 0 && p.UserID > 0 && (p.Leg == "upload" || p.Leg == "download") && !p.ObservedAt.IsZero() && !p.ObservedAt.After(now) && !p.ObservedAt.Before(now.Add(-7*24*time.Hour)) && p.TransactionRTTMilliseconds != nil && validMilliseconds(p.TransactionRTTMilliseconds) && *p.TransactionRTTMilliseconds > 0 && *p.TransactionRTTMilliseconds <= 10000 && validMilliseconds(p.JitterMilliseconds) && (p.JitterMilliseconds == nil || *p.JitterMilliseconds <= 10000) && p.Samples >= 1 && p.Samples <= 131072 && (p.Samples > 1 || p.JitterMilliseconds == nil)
}

func (r *HistoryRepository) AddUDP(ctx context.Context, p DurableUDPQualityPoint, now time.Time) error {
	if r.DB == nil || !r.IncludeUDP || !validUDPHistoryPoint(p, now) {
		return errors.New("invalid durable UDP quality point")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	tx, err := r.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := r.pruneHistory(ctx, tx, now); err != nil {
		return err
	}
	var found int
	err = tx.QueryRowContext(ctx, "SELECT 1 FROM network_udp_quality_history WHERE node_id=? AND user_id=? AND leg=? AND observed_at=?", p.NodeID, p.UserID, p.Leg, p.ObservedAt.UnixMilli()).Scan(&found)
	if err == nil {
		return tx.Commit()
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	count, err := r.historyCount(ctx, tx)
	if err != nil {
		return err
	}
	if count >= 100000 {
		return errors.New("quality history capacity reached")
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO network_udp_quality_history (node_id,user_id,leg,observed_at,transaction_rtt_ms,jitter_ms,samples) VALUES (?,?,?,?,?,?,?)", p.NodeID, p.UserID, p.Leg, p.ObservedAt.UnixMilli(), p.TransactionRTTMilliseconds, p.JitterMilliseconds, p.Samples); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *HistoryRepository) ListUDP(ctx context.Context, nodeID, userID int64, since time.Time) ([]DurableUDPQualityPoint, error) {
	if r.DB == nil || nodeID <= 0 || userID <= 0 {
		return nil, errors.New("valid history scope required")
	}
	result := []DurableUDPQualityPoint{}
	if !r.IncludeUDP {
		return result, nil
	}
	// The primary key is (node,user,leg,time). Bound each indexed leg before
	// sorting across them, rather than scanning/sorting an account's full seven
	// days. No omitted row can enter the final 500 when its own leg has 500
	// newer rows. One statement preserves the database read-snapshot contract.
	rows, err := r.DB.QueryContext(ctx, `SELECT leg,observed_at,transaction_rtt_ms,jitter_ms,samples FROM
		(SELECT leg,observed_at,transaction_rtt_ms,jitter_ms,samples FROM network_udp_quality_history
		 WHERE node_id=? AND user_id=? AND leg='upload' AND observed_at>=? ORDER BY observed_at DESC LIMIT 500) AS upload_history
		UNION ALL
		SELECT leg,observed_at,transaction_rtt_ms,jitter_ms,samples FROM
		(SELECT leg,observed_at,transaction_rtt_ms,jitter_ms,samples FROM network_udp_quality_history
		 WHERE node_id=? AND user_id=? AND leg='download' AND observed_at>=? ORDER BY observed_at DESC LIMIT 500) AS download_history
		ORDER BY observed_at DESC,leg LIMIT 500`, nodeID, userID, since.UnixMilli(), nodeID, userID, since.UnixMilli())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		p := DurableUDPQualityPoint{NodeID: nodeID, UserID: userID}
		var at int64
		if err := rows.Scan(&p.Leg, &at, &p.TransactionRTTMilliseconds, &p.JitterMilliseconds, &p.Samples); err != nil {
			return nil, err
		}
		p.ObservedAt = time.UnixMilli(at).UTC()
		result = append(result, p)
	}
	return result, rows.Err()
}
