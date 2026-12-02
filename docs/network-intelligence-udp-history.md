# Durable UDP transaction history and evidence alerts

UDP measurements use migration 96's separate `network_udp_quality_history`
table. They never populate `ack_rtt_ms`. Each row identifies node, account,
request leg and the last actual matched measurement timestamp. No destination,
interface, session identifier, correlation nonce or packet body is persisted.
RTT is a sample-weighted mean; variation is the weighted mean of successive RTT
differences within each flow, not inter-packet arrival jitter. Rolling sample
counts overlap across history windows and must not be added as packet totals.
Packet loss remains unavailable. These are transaction observations, not
in-game ping or proof that a game executable is running.

TCP history also requires a fresh per-leg ACK measurement newer than the last
account sample before including RTT/variation. New packet activity or a real
retransmission alone may create counter evidence, but timing stays unavailable
in that row. This avoids presenting an old timing window as a new measurement.

Both `ANTIMAGE_NETWORK_INTELLIGENCE_ENABLED=true` and
`ANTIMAGE_NETWORK_HISTORY_PERSISTENCE=true` are required on the panel for
collection and retention workers and on the node for its background sampler.
Both default to false. Node construction starts no sampler; node Run owns one
cancellable, joined five-second sampler. Monitoring failure does not modify
forwarding, accounting, TC, WireGuard or Xray. Old nodes omit UDP history and
continue to serve their existing TCP telemetry contract.

The node retains at most 2048 UDP aggregate samples / 512 account-leg scopes
for thirty minutes and publishes at most 128 combined TCP/UDP samples per
response (64 each when both exist). Sampling uses independent per-leg
measurement timestamps and a minimum five-second interval. Stale/future,
ambiguous, unsupported protocol and Source server-query timings are excluded.
Response truncation is explicit. Publication rotates across retained samples
on telemetry reads; background sampling does not consume the publication cursor.
This avoids repeatedly hiding the same accounts behind the response limit.
This is bounded sampled history, not a
complete capture of every transaction or every account at arbitrary load.

The existing panel worker still rotates four nodes and eight account IDs per
tick, with one RPC per node. It admits at most one latest TCP point and two
latest UDP leg points per chosen account. UDP points may arrive from the
node's thirty-minute buffer; TCP freshness retains its previous contract.
The authoritative single panel writer enforces a shared 100000-row TCP+UDP cap.
An independent retention worker prunes both tables after seven days, including
idle periods. Multiple independent panel writers are unsupported. At capacity
new rows are refused until retention creates space; accounting is unaffected.

Live panel polling reuses the existing diagnostic classifiers and node response
to deliver at most 64 deduplicated node/account/finding alerts. Fresh per-leg
timestamps are required. Old nodes lacking measurement timestamps do not acquire
automatic timing alerts. Cumulative TCP retransmission counters are excluded
from active alerts. Node errors/drops use interval rates only. Alerts clear with
unavailable telemetry; historical findings remain separately labelled and are
recomputed from persisted evidence. No external notification is sent.

Migration down intentionally retains the additive table. Binary rollback keeps
both history tables; turn both flags off before returning to older binaries.
Use the existing full backup/restore runbook for data recovery, including its
file-restore failure journal. Never drop history tables as a rollback shortcut.

Local validation on 2026-12-02 passed the real socket→node→mTLS→API→SQLite→browser
history path, mixed concurrent 100000-row admission boundary, scoped collector
rotation, four-process SQLite backup/restore/restart/flag rollback and actual
current→baseline→current panel binary rollback. MySQL/MariaDB migration 96,
native backup recovery, Linux race and updated forwarding-resource validation
must be verified in CI before release. Database run 46894705629 on 41adf2e6
subsequently passed all three engines, including native MySQL/MariaDB UDP history
backup recovery; Linux race/forwarding/recovery results still require inspection.
A real game-client field environment is
unavailable; no game-client acceptance is claimed.
