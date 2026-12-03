# CPU diagnostic evidence plan

Reuse existing measured per-core intervals; add no worker, probe, command or
packet-path operation. Share a bounded wire-compatible core observation type.
One classifier feeds manual diagnostics and existing deduplicated node alerts.
Only recent (less than60s), finite, internally consistent 0..100 percentages
from a positive interval up to60s are accepted. Inspect at most128 cores;
ignore duplicate/negative IDs. Emit at most one finding per metric, selecting
the highest core deterministically. Execution>=90%, steal>=10%, SoftIRQ>=30%
and approximate I/O-wait>=20% are advisory policy thresholds, not root-cause
proof or measured loss. Recommendations request comparison with concurrent
path observations; no settings are changed.

1. Write tests for thresholds, freshness, invalid distributions, duplicate IDs
   and bounds; observe failure before adding the classifier.
2. Add the shared classifier and reuse the exact existing node JSON shape.
3. Connect both authorized API paths, test alerts and real API transport.
4. Run package/race/browser and real Linux telemetry tests; record actual
   evidence, never mark all Stage9 complete from unit coverage.

Implemented: shared wire-compatible CPUInterval type (node type is an alias),
classifier, both manual diagnostics and bounded node alerts. No protocol,
migration, worker, command endpoint or network configuration is added.
Initial tests failed for missing classifier/type, then pass after implementation.
Full local NI/API/node regressions pass2.771/26.260/28.129s. Freshness exactly60s,
NaN/Inf, invalid sums/SoftIRQ, duplicate/core caps, deterministic selection,
opaque JSON number preservation and absence of user attribution are covered.
Independent source review found no actionable issue.

New actual Linux test is opt-in through the existing disposable-guest marker.
A taskset-pinned shell loop owns no children/network/files; it is bounded by7s,
killed and joined. After1.1s, actual procfs intervals are read from production
node JSON and must produce an observed execution-pressure finding on that
core, with an explicit not-proof-of-lag recommendation. Linux test compilation
passes; actual guest execution is still required and is not declared passed.
