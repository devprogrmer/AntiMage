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
