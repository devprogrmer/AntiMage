# UDP history and evidence alerts completion plan

Keep the existing TCP ACK series and API fields unchanged. Never store UDP
transaction RTT as ACK RTT. Reuse the existing feature-gated collector/retention
workers and node RPC; add no per-user goroutine or active probe. Both existing
panel flags remain necessary; defaults remain off. No Production action.

1. Add migration 96 with a separate endpoint-free UDP history table keyed by
   node/user/leg/observed timestamp. Store transaction RTT, within-flow RTT
   variation and sample count; packet loss remains unavailable. Down retains
   data, as with migration 95. MySQL, MariaDB and SQLite must all pass.
2. Extend HistoryRepository with explicit UDP participation. Current workers
   enforce a combined 100000-row TCP+UDP bound with the existing serialized
   writer and transactional admission; legacy TCP-only test/old-schema adapters
   retain their contract. Prune both tables after seven days. Validate duplicate,
   ordering, scope, invalid/future/old values and concurrent boundary admission.
3. Add bounded node UDP aggregation from fresh matched measurements only. Use
   MeasurementAt, never polling/activity timestamps. Two distinct legs, no game
   ping/loss claim. At most 2048 volatile samples/512 scopes; five-second minimum
   interval, thirty-minute volatile retention. Share the 128-point telemetry
   response budget fairly with TCP; preserve old-node compatibility.
4. Extend the existing rotating collector to admit the same eight account IDs
   per node (four nodes/tick), storing bounded TCP/UDP samples for those IDs.
   Empty, stale, malformed, duplicate and disconnected nodes must fail closed.
   Current migrated panel constructors enable the new repository path; manually
   constructed legacy API fixtures must not require a nonexistent new table.
5. Add optional UDP points to the existing authorized history response and a
   separately labelled transaction-history view. Preserve TCP chart semantics.
   Add real node→mTLS→API→database reopen/browser integration and database native
   backup/restore coverage for UDP rows. Verify old baseline binary rollback
   with the additive schema still works.
6. Deliver bounded, deduplicated evidence alerts through the existing polling
   panel flow and persisted quality history. Show observation time/uncertainty;
   do not infer causes, loss, or in-game RTT from unsupported measurements.
   Reuse Diagnostics instead of building a competing classifier.
7. Run migration/database/race/security/worker/browser suites and forwarding
   benchmarks; update roadmap only with actual results and push reviewed work.

Real game-client execution is unavailable per the user. Keep that field-test
criterion unverified; do not turn a Source query or shared transport into proof
of active gameplay. PR readiness/Merge remains conditional on actual acceptance.
