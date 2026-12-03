# Publishing TCP timing on idle flows

Capture quality windows are summarized at packet time. An idle flow may remain
in the bounded tracker after its last valid ACK measurement has expired.
Live publication now validates each ACK leg independently: nonpositive sample
count, missing/zero/future measurement time or age at least60s clears that leg's
timing summary. It never uses the newer flow activity time to refresh an ACK.
Fresh summaries and the other leg remain intact. Observed transport counters
are preserved; they still do not establish packet loss. Copies affect the
publication, not retained collector/history state. No worker or packet-path
operation is added.

A regression of the actual node snapshot first reproduced a61s-old40ms ACK
being published on a flow last active30s ago. It now publishes unavailable
timing while retaining the flow and seven observed retransmissions. Boundary,
missing/future timestamps, independent legs and pointer/value isolation tests
pass. Full local node/controller/API suites pass28.757/47.033/28.203s. Independent
source review found no actionable issue. Final-head Linux/race/capture and real
TCP/browser validation remain required; source review is not test execution.

This expires wholly stale summaries; it does not rebuild individual sample
distributions during polling. Summaries remain observations from the last
packet-time window and are not continuous network or in-game ping measurements.

## Dashboard and manual diagnostics validation (2026-12-03)

The flow table now offers lazy RTT details for each independently observed
node-to-destination/client leg: Min, Mean, P50, P95, P99, Max, sample count and
measurement timestamp. It labels TCP ACK versus UDP transaction observations
and explicitly distinguishes these from in-game ping. Missing, invalid, future
or at-least-60s-old timing is unavailable, including in the main table when
older agents return cached summaries. Publication time is the reference clock;
new traffic never refreshes an older timing observation. Raw snapshots and
transport counters are preserved. No endpoint payloads are persisted.

Manual TCP diagnostics now apply the same measurement-time rule instead of
using recent flow activity as proof of recent RTT. One sample cannot provide
jitter. Lifetime retransmission evidence remains separate from measured loss.

The real local socket/session adapter/Node Agent/mTLS/API/production-browser
integration passes18.96s, checking every displayed percentile against actual
API output. It includes two accounts/three sessions, restricted access and
high/variable UDP transaction diagnostics. This test uses real UDP traffic but
is NOT a WireGuard/raw-capture or real-game-client test. Full API regression
passes27.229s. All11 page browser cases,128 frontend unit cases and type/lint
checks passed during this batch. The previous pushed ccca4819 CI rollup is
verified: PR Build, Native Protocol E2E, Isolation, all three database engines
and platform Binary Builds succeeded; release publishing was intentionally
skipped on the feature branch. New-head CI is still required after push.
