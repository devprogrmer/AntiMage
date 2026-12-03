package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000096_network_udp_quality_history.go", up000096NetworkUDPQualityHistory, emptyDown)
}

func up000096NetworkUDPQualityHistory(ctx context.Context, tx *sql.Tx) error {
	const schema = `CREATE TABLE network_udp_quality_history (
		node_id BIGINT NOT NULL,
		user_id BIGINT NOT NULL,
		leg VARCHAR(8) NOT NULL,
		observed_at BIGINT NOT NULL,
		transaction_rtt_ms DOUBLE NOT NULL,
		jitter_ms DOUBLE NULL,
		samples BIGINT NOT NULL,
		PRIMARY KEY (node_id,user_id,leg,observed_at)
	)`
	if err := createTable(ctx, tx, activeDialect(), "network_udp_quality_history", schema, schema); err != nil {
		return err
	}
	return createIndex(ctx, tx, activeDialect(), "network_udp_quality_history", "ix_network_udp_quality_history_time", []string{"observed_at"}, false)
}
