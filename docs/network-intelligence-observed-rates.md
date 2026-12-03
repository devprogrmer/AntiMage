# Observed live transfer rates

Live flow rows and account/node totals show upload/download observed bytes per
second. These use only the difference between two successful snapshots from the
same node and verified lease. They are capture observations, not billed traffic
and not a replacement for existing accounting or rate limiting.

The node adds an opaque `flow_id` derived from its random tracker epoch, node,
account, interface, session, generation, lease start and normalized tuple. Raw
peer/session identities stay local. The digest is computed only for the existing
bounded telemetry response, never per packet, and is not stored in history.
Node restarts, reassignment, interface/session changes and tuple changes produce
different identities. Counter changes alone preserve identity.

`sample_uptime_ms` is the Node Agent's monotonic process clock. Rates use its
elapsed interval, so wall-clock corrections do not create false throughput.
The panel retains at most one previous 250-flow snapshot and a 250-entry rate
map. A missing baseline/identity/clock, interval outside 0.5–15 seconds, reset
counter, unsafe numeric value, invalid scope or stale observation yields N/A.
There is no IP-only or wall-clock fallback for legacy agents. Node errors clear
the baseline. Two fresh compatible observations restore rates after recovery.

Account/node totals sum distinct visible flow identities only. Other users or
nodes never contribute. Missing individual rates and truncated snapshots are
explicitly marked partial; an absent account observation is not a zero-rate or
offline assertion. The total covers observed traffic on the node, not an inferred
per-VPN or per-game allocation. Multiple active games/flows remain separate rows.

No new worker, socket, probe, API request, database table or network rule is
introduced. Both the existing feature flag and full-access permission continue
to protect telemetry. Ordinary node health metrics remain unchanged.

Local validation includes identity/session/restart tests, exact counter/time
calculations, wall-clock changes, old agents, counter resets, invalid scope,
partial/truncated totals and duplicate-flow suppression. The real local browser
fixture starts additional actual UDP exchanges after the first mTLS telemetry
response and verifies displayed rates against successive real API counters.
Its headers are application-socket observation adapters, not a Linux raw-capture
or WireGuard claim. The separate Linux WireGuard/capture CI remains required.
