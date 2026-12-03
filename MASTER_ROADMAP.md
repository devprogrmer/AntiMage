# Anti-Mage Network Intelligence

## NEXT SESSION CONTINUATION — concurrent overlapping-node history, 2026-12-03

Pushed281db705d48cc2618db0ea09fd2a4a922ce4c237 now has green check rollup.
Actual Isolation47070636010 job144128839142 log retained as
artifacts/ni-cpu-pressure-linux.log: new pinned-core pressure test passes1.11s,
real node JSON reports Core0 execution100% over1.1s, classifier emits observed
90% advisory and explicitly not proof of cause of lag. No skip. Both isolation
jobs pass; all other current-head checks were SUCCESS/SKIPPED at inspection.
Older security-source PR Build retry is not substituted for this head's result.

Next missing integration is now test-only local: extend existing actual2node
WireGuard/overlapping-IP fixture, not a second implementation. Both client
processes run concurrently; UDP reply barrier ensures both real paths are
active simultaneously. All previous strict ownership/protocol/handshake checks
remain. Real mTLS controller collects both nodes into migrated SQLite twice;
after database close/reopen, each correct node/user must have one measured
positive TCP RTT row, cross-account queries empty, total cardinality exactly2.
This is durable scope/restart integration, not multi-user resource benchmarking
or a claim that arbitrary UDP echo yields loss/RTT quality.

Linux test-binary compilation passes. Actual guest execution is PENDING.
NEXT_ACTION: after reviewing/pushing this test batch inspect actual Isolation
TestNetworkIntelligenceRealWireGuardOverlappingAddressAcrossNodes result; fix
any failure without weakening positive RTT/cardinality/scope assertions. Keep
working on combined SQL/TCP multi-user forwarding/load, representative full
tunnel recovery and final security/release acceptance while CI runs. Keep
PR147 Draft; not all16stage criteria are complete. No Merge or Production action.
## NEXT SESSION CONTINUATION — measured CPU diagnostics, 2026-12-03

Security batch pushed6b1d2479f1f6f2ce47c02ba559f87603a93553a3. DB47068715026
and Binary47068715006 pass. PR Build47068715061 failed during npm ci on registry
yargs EIDLETIMEOUT; backend tests were not run in that attempt. Exact log:
artifacts/ni-security-pr-build-failure.log. Failed job rerun requested, same
assertions and source. Native47068715095 and Isolation47068714997 were running.
Do not describe the initial failed PR Build as green or a backend regression.

New CPU diagnostics joins existing actual per-core telemetry to manual and
bounded automatic node findings. Shared JSON-compatible type, max128cores,
finite/consistent percentages, strict<60s evidence, advisory thresholds only;
never labels CPU as the proven cause of lag. No worker, network change or RPC.
Full local NI/API/node suites2.771/26.260/28.129s pass; independent source review
clean. Linux test binary compiles. See cpu-diagnostic-plan doc for thresholds.

New real-pressure test only runs in marked disposable guest: bounded7s pinned
shell child killed/joined; production node JSON after1.1s must carry real CPU
pressure with correct observed/not-proof evidence. Actual execution is PENDING
until CI; do not mark this criterion Complete from compilation/unit tests.
NEXT_ACTION: push this reviewed CPU batch for actual guest execution; inspect
Isolation TestNetworkInfrastructureCPUActualPressureDiagnostic result and fix
any actual failure without weakening thresholds or assertions. Continue combined
SQL/TCP multi-user forwarding/load, full tunnel recovery and release acceptance
while CI runs. Keep Draft; no all-Complete/Ready/Merge/Production claim.
## NEXT SESSION CONTINUATION — verified TCP path and dependency audit, 2026-12-03

Pushed df8e3547db69d3cc8ae536337c648663aff75add has fully green check rollup.
Actual Isolation47012658121 job143934189085 log was downloaded to
artifacts/ni-tcp-distribution-wireguard-linux.log: strengthened real WireGuard
publication/browser test passes17.07s, overlapping-node test1.00s, systemd
recovery3.95s. This is actual execution, not a skipped opt-in claim. The
separate unpaced/paced resource tests also ran3.08s/41.37s; earlier generic
invocations skip them as designed and are not the benchmark evidence.
PR Build47012658170, Native47012658315, Binary47012658255 and both three-engine
DB runs47012658239/47012651380 succeeded. Acceptance across all16 stages is
not yet complete.

Independent Stage12 runtime dependency audit: four compatible transitive fixes
only (ajv6.15.0, brace-expansion1.1.22, minimatch3.1.5, yaml1.10.3). Eight
runtime affected packages reduced to four,3moderate/1high/0critical. Remaining
major-update advisories and two development criticals are NOT waived. See
docs/network-intelligence-dependency-security.md. Clean npm ci,128 frontend tests, production build2252 modules and11 browser
cases25.8s pass. Existing Chakra CLI theme-type path lookup prints an error
despite successful install. An explicit --out experiment emitted generic
types, so its script change was rejected/reverted rather than weakening
type validation. Theme tool issue remains open. Actual node/browser integration
with patched dependencies passes22.25s. Final-head CI remains required.

Reinstalled original vendor types after the rejected experiment; final TypeScript
check passes. Source review confirms all four updates meet existing ranges.
NEXT_ACTION: commit/push this validated lock-only security batch and inspect
new-head CI. Continue combined SQL/TCP multi-user forwarding/load, full tunnel
recovery and remaining release acceptance. Do not repeat passing TCP fixtures.
Keep Draft; no all-Complete/Ready/Merge/Production claim. Preserve outbox.
## NEXT SESSION CONTINUATION — encrypted TCP distribution acceptance, 2026-12-03

Timing presentation/freshness batch pushed as d2a9cbc8b63fd54a49d25708ab1c99f49ba8bb22.
Its automatic CI is running: Isolation47011163672, PR Build47011163586,
Native47011163542, Binary47011163569, DB47011163541/47011157688. Installer
and backup-restore jobs passed at inspection; do not infer whole-run success.

Independent acceptance work strengthens the existing real WireGuard fixture,
without new infrastructure or replacing prior assertions. Wait under the
original2s deadline for both actual TCP ACK legs, then assert complete measured
distributions in the mTLS response. The actual browser compares all six values
and each measurement timestamp against that response and requires null loss /
not-in-game-ping label. Endpoint/interface scoped row selection avoids matching
a combined destination+protocol cell as a standalone TCP cell. Source review
found two initial readiness/selector issues, both fixed; final review clean.

Local JavaScript syntax and Linux test-binary compilation are checked; actual
Linux execution MUST succeed before counting this strengthened criterion done.
NEXT_ACTION: inspect automatic Isolation for this test-only batch, obtain exact
failure logs if needed, fix real failures without weakening the two-leg or
browser oracles. Continue combined SQL/TCP multi-user forwarding/load and full
tunnel/system recovery while long CI/race jobs run. Previous UDP socket/browser
and API successes remain documented below; do not repeat them as new evidence.
Keep PR147 Draft; all16 stages not yet complete. No Merge or Production action.
## NEXT SESSION CONTINUATION — timing UI and diagnostic freshness, 2026-12-03

Previous pushed ccca4819800cd3511a92a75587b933aaab7b80a2 is verified green:
PR Build47004078014, Native47004077942, Isolation47004077949,
Binary47004078000 and Database47004077983/47004070028 (SQLite/MySQL/MariaDB).
Publishing jobs intentionally skipped; this is not final release acceptance.

Current batch completes lazy per-leg Min/Mean/P50/P95/P99/Max, real sample
count/timestamp and explicit TCP ACK/UDP transaction/not-in-game-ping labels.
Main cells and details reject stale/missing/future/invalid timing from older
agents without mutating retained snapshots. Manual diagnostics also validates
ACK measurement time; flow activity cannot refresh RTT and one sample has no
jitter. No worker/schema/network configuration changes. Source review clean.

Actual local sockets→session adapter→agent→mTLS→API→production-browser passes
18.96s, with all displayed distribution values checked against real API data,
2 accounts/3 sessions and restricted access. This is not a WireGuard/game-client
fixture. Full API suite27.229s passes. During implementation128 frontend unit
cases,11 page browser cases, TypeScript/lint passed. See timing freshness doc.

Final production build succeeds (2252 modules). Timing-helper-only changes now trigger isolation CI. NEXT_ACTION: inspect
new-head CI while continuing combined SQL/TCP multi-user forwarding/load and
representative full tunnel/system recovery acceptance. Remaining application,
infrastructure, diagnostics and release/runbook gates are not all complete.
Do not repeat passing account/CPU/TTL fixtures as new work. Keep PR147 Draft,
no Merge or Production operations; preserve unrelated native-session-outbox.
## NEXT SESSION CONTINUATION — idle ACK freshness, 2026-12-03

Per-core CPU batch pushed as d5752d734ff8b0570d407a10d032d97a95a3768d.
Automatic Isolation47000948722 succeeds on both jobs. Its log proves actual
procfs CPU interval test ran (not skipped):2 cores,1.101447s window, test1.10s;
parser bounds/guest-accounting test also passes. Evidence: artifacts/ni-cpu-linux-ci.log.
Inspect PR Build47000948415, Native47000948314, Binary47000948700 and both
DB runs47000948726/47000941197 before final source-specific acceptance.

Independent Stage3 audit found and reproduced stale live ACK timing: quality
summaries update only on packets, while a flow may remain observable after the
last ACK expires. Actual node snapshot test failed with61s-old40ms RTT on a
flow last active30s ago. Publication now expires each leg independently using
its real ACK timestamp, not activity time; missing/zero/future/>=60s samples
become unavailable. Fresh legs, immutable retained state and observed counters
are preserved. No new worker, configuration, migration or packet operation.
See docs/network-intelligence-tcp-freshness.md.

Focused regression and full local node/controller/API suites pass
28.757/47.033/28.203s. Independent source review found no actionable issue.
This guard does not recompute the full distribution at polling time; it rejects
wholly stale summaries. Full UI presentation of min/max/P50/P99 and timing
timestamps is still an explicit next Stage3/8 task, not declared implemented.

NEXT_ACTION after this TTL batch is committed/pushed: inspect the actual PR
head/all automatic CI, especially real Linux TCP/capture, race and browser
recovery; verify no genuine failure. Do not repeat the successful CPU procfs or
account-scope fixtures as new work. Continue latency distribution/timestamp UI,
combined SQL/TCP multi-user forwarding/load, full tunnel/system recovery,
remaining application/infrastructure/diagnostics and release/runbook acceptance.
Keep PR147 Draft; all16 stages are not yet acceptance-complete. No Merge or
Production operations. Preserve unrelated native-session-outbox and artifacts.

## NEXT SESSION CONTINUATION — per-core CPU intervals, 2026-12-03

Account-scope batch pushed as a6023649eff3371f149b1a9f4d6d21856eff19cb.
Both automatic DB runs46996628167/46996623511 pass all three engines. Isolation
46996628171 succeeds on both jobs. Its actual browser log confirms new account
selection20.42s and actual pinned old-node additive-field/version rollback9.49s;
panel binary rollback6.30s, browser recovery20.90s, backup/flags8.10s. No skip
or mock substitution. Evidence: artifacts/ni-user-scope-browser-linux.log.
Inspect still-running PR Build46996628116, Native46996628069 and Binary46996628146.
GitHub connector log tool returned Unknown tool; direct authenticated job-log
download succeeded. No Production access or merge.

Independent Stage6 improvement now local: per-core execution, Steal, SoftIRQ
and approximate kernel I/O-wait percentages reuse the existing infrastructure
sampler. Optional bounded procfs input,128-core cap, no new worker/packet work.
First/reset/missing/overflow/unchanged/backward/>60s intervals are unavailable;
private CPU ticks are excluded from network event rates. Backwards Sample no
longer returns cached future evidence. Guest time is not double counted.
Panel shows explicit interval, N/A, bounded rows and no CPU-caused-lag claim.
See docs/network-intelligence-cpu-intervals.md. No database or protocol change.

Full local node suite26.138s, TS/lint,10 existing/new page E2E cases26.2s and Linux
cross-build pass. Final production build also passes,2250 modules. Compiled JS
and both en/fa locale files were compared to the final source. An earlier build
had started before the final accounting-help update and was rejected by the
artifact-content check; it was rebuilt, not accepted as current. Source review
found no actionable issue; actual procfs guest
test and current-source resource comparison are not yet executed and are not
counted passed. Initial in-development build reported missing CPU definitions;
completed source compiles and local tests pass.

NEXT_ACTION after committing/pushing the validated CPU batch: inspect automatic
new-head CI, especially actual procfs CPU interval test in the
marked2-vCPU/2-GiB VM, real forwarding benchmark, user scope/old-node compatibility,
database and installer/Native tests. Do not duplicate passing local work or
declare all stages complete from these subsets. Continue combined SQL/TCP
multi-user forwarding load, representative full tunnel/system recovery,
application/infrastructure and release/runbook acceptance. Keep PR147 Draft;
no Merge before actual acceptance and no Production operations. Preserve outbox.

## NEXT SESSION CONTINUATION — account flow selection, 2026-12-02

All five explicit workflows on pushed28206142 are now successful: PR Build46946877148,
Native46947106342, Database46947124472, Isolation46947115761,
Binary46947132524. This is verified previous-head evidence, not proof that all
Stage0–15 acceptance is complete. Node artifact hash verified; panel artifact
download ended in Windows TCP timeout, so only its build-log hash is known.
An additional automatic pull_request PR Build46948681043 is still running;
its pending status prevents claiming the complete PR check rollup is green.
No Production operation or merge performed.

Independent Stage2/8 gap fixed locally: select an account before the250-flow
publication cap. Additive protobuf MetricsRequest field3, same mTLS Metrics RPC,
full-access API optional user_id, backend filtering even for old agents and
explicit partial-coverage warning when an old node cannot filter before its
global cap. Node-wide history/resource contracts and sampling remain intact.
Panel input/account buttons cancel prior polling/diagnostics and clear rate baselines. No
packet-path, accounting, TC, configuration or worker change. See
docs/network-intelligence-user-scope.md.

Tests: cap fixture red→green (302 flows), real mTLS selection, invalid API query,
legacy response filtering/coverage and full node/controller/API regressions
pass. All127 frontend tests, TypeScript, lint, production build and Linux amd64
cross-build pass. Final account-button build and actual local full-stack browser
scope42/43/99 pass18.53s (earlier input-only validation34.30s),
retaining rate/history/UDP/diagnostic/permission assertions. Buf breaking versus
1c1dd80f passes. Initial root Buf command scanned ignored old fixture schemas
and correctly failed duplicate declarations; scoped generation from
internal/proto/schema succeeds without deleting/moving any old artifacts.
Pinned baseline process recovery now explicitly sends the additive field3;
its actual Linux binary execution must be verified in CI, not inferred.
All9 existing Network Intelligence Playwright regressions pass35.1s. Independent
read-only source review found no actionable issue (snapshot copy ownership,
history isolation, cancellation, legacy coverage and additive protocol field).
Review is not a substitute for the pending actual final-head Linux tests.

NEXT_ACTION after committing/pushing this validated account-scope batch: read
the actual PR head/statusCheckRollup and inspect all new-head workflows.
Updated service request test and final build/browser checks already pass;
do not repeat completed local work or re-commit an already clean branch.
PR workflows can appear late; prefer their actual automatic runs to duplicate
manual dispatches. Dispatch only a genuinely missing workflow after checking.
Especially verify actual old-node field3 compatibility and browser account
selection under Linux race/real WireGuard. Continue all remaining acceptance
gates (combined multi-user SQL/TCP forwarding load, representative full tunnel/
system recovery, application/infrastructure and release/runbooks). Keep Draft;
no Ready/Merge until actual criteria pass and no Production operations. Preserve
unrelated untracked native-session-outbox and ignored fixture artifacts.

## NEXT SESSION CONTINUATION — release candidate28206142, 2026-12-02

Latest pushed code is2820614242eb56402387995ef64f54ea13537349 (recovery-copy
protection and early installer checks). This continuation note is intentionally
local until the outstanding CI results are known, avoiding a docs-only change
invalidating the source identity of the candidate currently being verified.

Verified on that exact head:
- PR Build46946877148 installer-contracts succeeds (existing installer suite,
  panel CLI dispatch and all12 rollback file scenarios). Main Go race remains
  in progress at last inspection, started19:09:50UTC; not a pass/failure claim.
- Database46947124472 succeeds on SQLite/MySQL/MariaDB, including100000-row
  concurrent reads and native backup/restore/failed-restore rollback.
- Isolation46947115761 succeeds on both actual WireGuard and browser jobs.
  Actual systemd flag recovery4.12s, overlapping-node WireGuard0.90s,
  actual WireGuard publication11.45s, panel binary rollback5.98s.100000-row
  guest read scenario has32 reads1.378s under race in2-vCPU/2-GiB VM.
- Binary Build46947132524 succeeds. Downloaded Linux amd64 node SHA256 matches
  build log:35ecef8b1a0336341c8a193408816eece764ab71b9add62669868e1f9368228f.
  Panel tar expected hash from build log only:
  15b2f8eb05ad8fddbe10bd13d651534230a84f4042dfaac328beb7df29867337.
  Its33MB artifact download is still pending, not locally hash-verified.
- Native46947106342 has passed native-race and all individual protocols;
  combined protocol-lifecycle-exact-once is still running at last inspection.
- Full local cmd/internal Go Regression passed (Linux race/CGO remain distinct).

Latest actual unpaced OFF/ON865.472/868.005Mbps (+0.293%, not a proven improvement;
prior runs varied), ON CPU5.125ms/trial, RSS21.86–22.32MB. Sustained paced
OFF/ON13.6742/13.6743Mbps, ON CPU63.365ms/~6s, RSS21.75–23.20MB. Zero echo,
capture and NIC drops in the fixtures. This does not measure integrated
multi-user SQL/TCP forwarding load or production capacity.
Evidence: artifacts/ni-release-28206142-linux.log,
artifacts/ni-release-28206142-build.log,
artifacts/ni-release-28206142/verification.json (explicit candidate status).

EXACT NEXT_ACTION: inspect PR Build46946877148 and Native46947106342 to actual
completion. Fix any genuine failing test without weakening assertions. Verify
the pending panel artifact against the expected SHA (exec session9936, if still
alive, or retry a bounded download to a new ignored artifact directory). Keep
the same candidate code until these results are known. Then complete remaining
combined multi-user SQL/TCP load, representative full live-tunnel/system recovery,
application/infrastructure acceptance and verified release/update/rollback
runbooks. Actual game-client staging is unavailable; query protocol signatures
do not establish a running game. Do not mark all16 stages Complete or merge
based only on these passing isolated fixtures. Keep PR147 Draft/no Production.
Preserve unrelated untracked internal/app/nodeagent/native-session-outbox/.

## NEXT SESSION CONTINUATION — verified service recovery, 2026-12-02

Pushed035758625522f5a7b7a863446cb69c81f137e01c has successful Isolation
46944684301, including actual TestNetworkIntelligenceSystemdNodeFlagRecovery
4.47s (not skipped), both WireGuard/browser jobs, and the100000-row UDP read
test under race in the2-vCPU/2-GiB guest19.51s (32 reads1.751s). New unpaced
OFF/ON547.662/520.339Mbps (-4.989%), node CPU ON5.926ms; paced history ON13.6738Mbps,
CPU53.703ms. This is measured isolated evidence, not peak production capacity.
Logs: artifacts/ni-systemd-linux-ci.log. All three database engines succeed in
46944993608. Local complete `go test -p 1 -buildvcs=false ./cmd/... ./internal/...`
passes; Linux CGO/race/native validation remains separate.
Latest-head PR Build46944973890, Native46944985815 and Binary46945000755 still
need final inspection. Older superseded in-progress CI was cancelled explicitly
to free capacity, never counted passed.

Current follow-up reproduced another rollback flaw in both installers: a failed
restore write was ignored and the only recovery copy deleted. A write-refusal
test was red for both. The installer now retains its private recovery directory,
reports it, and does not start the un-restored release. All12 private-file tests
pass1.921s; existing success/start/stop/health/prerequisite checks remain.
Installer checks are moved intact to a short independent PR Build job; build
depends on it. No assertion removed or test substituted. Shell syntax passes.

NEXT_ACTION: review/commit/push recovery-copy protection and early installer CI;
inspect the Linux installer job (jq is absent locally), then all checks on that
new head. Preserve source-specific evidence above. Remaining release gates are
combined multi-user SQL/TCP forwarding load, representative live-tunnel/system
recovery, application/infrastructure completeness and final artifacts/runbooks.
No real game-client environment exists; query signatures do not prove gameplay.
Keep Draft/no Merge until actual acceptance; no Production operations.

## NEXT SESSION CONTINUATION — actual systemd fixture, 2026-12-02

Installer guard batch pushed as b9666ea1a4634c065596acebf81fb72f60322a65.
Explicit workflows: PR Build46943837197, Native46943842957,
Isolation46943848907, Database46943854309, Binary46943860445; inspect each on
that exact SHA. Previous4f2f059b database matrix and isolated WireGuard/browser
passed; source hashes are not interchangeable with final-head evidence.

Independent staging addition: TestNetworkIntelligenceSystemdNodeFlagRecovery
runs the actual separately built cmd/antimage_node binary in unique transient
systemd units inside the marked disposable guest. It requires root, systemd
PID1, the explicit marker and opt-in binary; refuses existing unit names;
uses private temporary certificate/data paths and loopback mTLS only. It tests
on/off/on flags across three actual service starts/stops, authenticated Hello,
valid empty telemetry versus disabled absence, real service MainPID, stopped
RPC rejection and transient-unit collection. No permanent unit, enablement,
host link changes or VPN rules. Node.js is packaged separately for the browser;
the agent gets a distinct antimage-node artifact/environment variable.
Linux amd64 test cross-build and guest shell syntax pass. Actual execution is
mandatory before accepting this new test; this does not prove live tunnel
forwarding continuity or whole-system rollback under load.

NEXT_ACTION: review/push the systemd fixture and run the actual Isolation
workflow on its SHA; diagnose any genuine systemd/agent readiness failure
without replacing services with mocks. Inspect all b9666ea1 workflows in parallel,
including native quota/race and actual installer ten-case check. Then complete
remaining combined SQL/TCP multi-user forwarding/load, full tunnel recovery,
application/infrastructure and release acceptance. Keep PR Draft/no Production.

## NEXT SESSION CONTINUATION — update rollback guard, 2026-12-02

Head4f2f059ba3b2f126104575c3c400c998aeb512d6 was pushed. Explicit final-head
workflows: PR Build46942613149, Native46942620676, Isolation46942628012,
Database46942634763, Binary46942641457. Database is successful on all three
engines, including the actual100000-row UDP concurrent read test and native
backup/restore. Native Xray now succeeds with immutable-image pull retry.
Remaining workflows are not yet all completed and are not counted passed.

Independent release review reproduced a genuine installer rollback gap:
set-e exited immediately when systemctl start returned nonzero, bypassing
the existing inactive-service restore branch. Both node installer variants
now route stop/start failures into that same restore path. Xray installer
refresh runs before any binary replacement, so its failure leaves old binary
and metadata intact without touching services. Ten tests execute the actual
update dispatch functions against real private temporary files: successful
upgrade, inactive health, failed start, failed stop, failed prerequisite refresh,
for both variants. Initial failed-start test was red, all ten now pass (1.597s).
No real systemd/Docker/network operations in these tests: they validate dispatch
and file rollback, not service-manager/tunnel continuity. Shell syntax and
diff checks pass. Existing installer shell suite cannot complete locally
because jq is unavailable; its CI check remains required and is not waived.

NEXT_ACTION: review/commit/push installer rollback batch; finish full CI on
that exact SHA. Database verbose test output is enabled to retain actual
capacity/concurrency timing evidence. Continue remaining combined SQL/TCP
multi-user forwarding load, representative systemd/tunnel staging recovery,
application/infrastructure and release gates. Do not mark Ready/Merge solely
from green unit tests or isolated fixtures. No Production access or changes.

## NEXT SESSION CONTINUATION — final-head validation, 2026-12-02

Pushed head f94b92c487a9725567bacfd5eeffdcb167631031 has successful
Network Intelligence46939401750 (both actual Linux WireGuard and browser jobs),
Binary Build46939401759 and all SQLite/MySQL/MariaDB jobs46939401762 and
46939660694. Actual flow/account rate browser passed18.76s, node version recovery
9.25s, panel binary rollback5.84s, browser failure recovery21.73s and four-process
backup/flag rollback7.72s. Raw evidence: artifacts/ni-rates-linux-ci.log.
Unpaced WireGuard OFF/ON medians600.201/543.591Mbps (-9.432%), node CPU
0.839/6.502ms; separate paced history workload13.6736/13.6735Mbps, CPU ON48.934ms.
Both workloads had zero echo/capture/NIC drops. These are isolated fixtures,
not production capacity or completed SQL/TCP multi-user performance acceptance.

Previous quota correction is now validated: actual combined lifecycle job
143655824514 on6847a0d9 succeeded in run46935467541. On f94b92c4 PR Build
46939401801 and native-xray143669559125 failed before executing Xray tests:
the same immutable GHCR blob download terminated with EOF in both logs.
Current follow-up adds three bounded identical-digest pull attempts, retaining
failure after exhaustion; four no-network tests verify success, retries, hard
failure and mutable-image rejection. Restricted Git Bash launch was denied;
the identical authorized tests passed. No TLS/digest/check/test bypass.

Independent follow-up bounds UDP reads to500 rows per indexed leg before the
final500-row merge in one SQL statement. New100000-row test performs32 reads
across8 concurrent callers, asserting every scope/measurement/timestamp/tie order,
inclusive cutoff, absent account and one-leg dominance. Local SQLite baseline
2.194s versus34.291ms after optimization for32 reads; not a2-vCPU production
benchmark. Existing three-engine durable repository CI selector includes this
test; external MySQL/MariaDB execution is required before accepting compatibility.
No schema/retention/cap/API change. Isolation workflow now includes utility,
locale, config, migration and backup-history dependency changes.
Full local collector suite initially hit a restricted UDP loopback timeout;
the identical authorized full suite passed2.924s, flow-identity tests0.209s.
All durable history tests passed, including the capacity/concurrency scenario.

NEXT_ACTION: finish local repository validation, review/commit/push this bounded
SQL and registry-retry batch. Verify actual MySQL/MariaDB capacity/read tests,
PR Build/race, Native and isolation on that new SHA; do not reuse old-head passes.
Continue outstanding combined SQL/TCP multi-user load, representative full
service/tunnel recovery, application/infrastructure and release acceptance.
Real game-client staging remains unavailable; query protocol evidence does not
prove gameplay. Keep PR Draft until all gates pass; no Production operations.

## Current continuation — durable UDP history and alerts, 2026-12-02

Current local work after pushed6847a0d9: live observed transfer rates are now
wired to flow rows and account/node totals. Lease-scoped opaque IDs include the
random tracker epoch/account/node/interface/session/generation/tuple; monotonic
node uptime provides the interval. No IP-only/legacy fallback, extra worker,
RPC, packet-path work, billing or TC change. First/invalid/stale/reset samples
remain unavailable; account totals deduplicate and explicitly label partial
coverage. New Go identity and six frontend tests pass; full node/collector Go
suites pass and all127 frontend tests pass. Initial real local socket→mTLS→API→
browser per-flow rate equality passed; final monotonic/account-total browser
validation also passed (17.875s), with exact rate/counter comparison, two users,
three sessions, authenticated permissions and real subsequent UDP exchanges.
Updated production dashboard build and Linux amd64 node test cross-build pass. See
docs/network-intelligence-observed-rates.md. Final review/push follows; Linux
race/real WireGuard validation on the new source is still mandatory.

CI note: on6847a0d9 only the push-triggered database suite appeared, passed all
engines (run46934245720); no missing PR workflow is counted successful. Manually
dispatched the unchanged Native workflow46935467541 on that exact head to
validate the quota fix while independent work continues. It remains running at
inspection. PR Build gains workflow_dispatch with local-only image-tag fallback;
all checks and push:false remain unchanged. After the next validated push,
explicitly dispatch missing workflows against the feature branch if necessary.
NEXT SESSION CONTINUATION (latest): finish current build and actual rate browser
checks, review and push the live-rates/manual-CI batch. Inspect Native46935467541
and all final-head workflows, especially combined OpenVPN quota. Then complete
remaining SQL/TCP multi-user load, representative full staging/service/tunnel
recovery, infrastructure/application and release acceptance. Keep PR Draft;
no Merge before actual acceptance and no Production operations.

Latest runtime evidence on fb78e118: PR Build, Binary Build, all three database
engines and Network Intelligence run 46904413671 passed. Logs confirm 21/21 real
Linux capture iterations kept their 100ms deadlines; the new sustained history
fixture passed in 41.27s, retaining one real UDP history row in each ON trial,
zero echo/capture/NIC drops, median node CPU81.269ms over ~6s and RSS22.34–23.67MB.
Its ~13.673Mbps is pacing-limited, not peak capacity. Separate unpaced OFF/ON
469.239/407.675Mbps shows -13.120% throughput in that run; performance variability
and remaining SQL/multi-user/TCP load gates are not waived.

Only failed workflow on fb78e118 was Native Protocol E2E run46904413793,
job143542531671: existing OpenVPN quota watch never reached exhaustion. Actual
receiver bytes22,806,528 versus remaining raw quota111,690,364; final raw usage
181,690,393 < limit268,435,456, with a ping-restart/reconnect during transfer.
Thus this run cannot establish an enforcement failure at quota. Its unpaced
dd→nc producer used a five-second idle timeout behind a shaped encrypted link.
Local fixture correction reuses the bounded Python sender, pacing application
writes at8Mbps beneath the unchanged12Mbps encrypted link, retaining the512MiB
offer, three-minute watch, five-second stable disconnect, admission-denial and
2MiB overshoot assertions. Three real loopback producer tests pass; actual
OpenVPN revalidation remains mandatory. Failure diagnostics now record actual
raw usage/limit and join the test worker. No production accounting/TC changed.
Fixture-only private key/PEM files are now excluded from combined CI evidence.
The OpenVPN/quota Go suite initially failed because restricted local execution
denied loopback sockets; the identical authorized local suite passed in3.219s.
Security review also pinned the compatible React Router patch7.18.7 (from7.18.1)
and its resolved set-cookie-parser2.7.3. All121 frontend tests passed unchanged;
production build and real full-stack browser validation passed. Runtime audit
fell from10 findings (5high) to8 (3high), zero runtime critical findings; existing
baseline advisories remain to triage. No forced major upgrade or clean-audit claim.
NEXT SESSION CONTINUATION (authoritative): review/test/push this fixture batch;
inspect the real combined OpenVPN lifecycle job and every latest-head workflow.
Then continue outstanding SQL/TCP multi-user load, representative full Linux
service/tunnel recovery, application/infrastructure and release acceptance.
PR remains Draft; do not Merge while any gate remains unverified.

Newest verified/code state: e33e6a05 contains the separate history-load fixture.
Its guest job 143530090724 (run 46900964034) failed before reaching that fixture:
existing TestCaptureLoopbackRealTCPUDP timed out on its 100ms TCP dial. Browser
job passed. Do not label the new load test passed or blame its unexecuted code.
Local follow-up synchronizes this capture test on the existing post-bind/ring
ready callback instead of racing kernel setup. All original 100ms dial, packet,
statistics and cancellation assertions remain; CI now repeats that real Linux
test 20 times before the full suite. Runtime success still needs CI evidence.

An independent missing UI connection is complete locally: existing SystemMetrics
CPU percent/core count now reaches the dashboard over the same mTLS request;
no second sampler/RPC or Node Agent metrics rewrite. Invalid/absent CPU stays
unavailable. Real mTLS and full local node→authenticated browser tests pass,
including exact CPU text, permission restrictions and UDP/history diagnostics.
Dashboard production build passes. This is aggregate reported CPU, not per-core
steal/SoftIRQ or a CPU-caused-lag diagnosis.

200bc9d2 passed database, Binary Build and both Network Intelligence jobs;
Linux logs confirm all timestamp/rotation regressions passed. Its unchanged
forwarding median OFF/ON was 562.797/543.413 Mbps (-3.444%), CPU 1.481/5.424ms,
zero loss delta. Old PR Build/native runs 46898316694/46898317085 were cancelled
after the next source was pushed, not accepted as final-head successful checks.
NEXT SESSION CONTINUATION (latest): validate/push the current readiness/CPU
batch, inspect 20x Linux capture regression and reach the actual new sustained
history-load fixture; fix failures without weakening deadlines/assertions.
Then inspect every latest-head CI job and continue SQL/TCP multi-user load,
full staging/service/tunnel recovery, remaining infrastructure/app/release
acceptance. Keep PR Draft; no Merge or Production actions.

New independent load validation: a separate six-second paced STUN/WireGuard
OFF/ON fixture now forces the production five-second node history timer to run
under real traffic. The original unpaced 5000-packet workload, 50ms deadline and
exact-count/zero-loss assertions remain intact. The additional fixture requires
retained measured UDP rows after sampling stops and all live flows are omitted
from the history read; no final read can manufacture that evidence. It reports
CPU/RSS/heap, history sample/telemetry counts, packet rate and capture/NIC drops.
Linux amd64 cross-build and fixture Python syntax/1024-byte protocol layout
checks pass locally. Actual execution is pending; see
docs/network-intelligence-history-load-fixture.md. This measures node sampling,
not panel SQL load or peak throughput; those gates remain distinct.
CI obsolete PR Build/native runs 46894705579/46894705644 and
46897452912/46897452481 were explicitly cancelled to free capacity for current
head validation, not counted as passes. Completed evidence is retained.

Latest follow-up: publication rotation was pushed as 63749c55. Another
red→green regression found that new TCP activity/retransmissions could also
re-publish an already observed ACK timing window. Local correction now requires
a fresh per-leg measurement timestamp newer than the previous account sample
before including RTT/jitter; counter-only observations retain their true
retransmission delta with unavailable timing. Full Node Agent tests pass.
NEXT_ACTION (most recent): review/push this TCP-timing correction; inspect
63749c55 and final-head CI, especially real WireGuard/browser history and the
unchanged forwarding benchmark. Then add/validate a sustained combined
history-worker + encrypted forwarding load fixture (existing short OFF/ON
capture benchmark does not include that worker), reconcile full Linux
service/tunnel recovery, remaining infrastructure/app criteria and release
runbook/artifacts. Real game-client field validation remains unavailable.
Do not Merge or mark Ready; no Production operations.

Delivery/evidence update: batch committed/pushed as 41adf2e6. Database matrix
46894705629 passed all three engines; inspected actual MySQL/MariaDB native
backup logs confirming post-SQL restore failure rollback with seeded UDP rows.
Binary Build passed. Network Intelligence run 46894705477 passed both jobs.
Inspected logs confirm Linux sampler/join tests, actual UDP-history/alerts browser
(11.47s), panel binary rollback (7.06s), four-process recovery (8.86s) passed.
The 2-vCPU/2-GiB guest sampler benchmark measured 0.719/1.153/4.082 ms for
8/128/4096 flows; 20060/60232/1336371 bytes allocated per operation. The unchanged
forwarding fixture measured median OFF/ON 345.637/316.111 Mbps (-8.542%), CPU
1.698/9.834 ms, zero echo-loss delta, exact 10000 captured/published packets,
zero capture/NIC drops and ON RSS 22.60–23.42 MB. This variability/regression
versus earlier runs is not waived by green CI; Stage 13 remains open pending
repeatable acceptance and combined background/history load evidence.
Other workflows were still running at this inspection.
Remote dev remains c1a35e44; the feature head is 123 commits ahead, zero behind.
PR metadata now describes current functionality/evidence instead of old gates.

Independent review reproduced publication starvation: two reads of 200 stable
UDP account samples exposed only the same 128 accounts. Red→green regression
now requires coverage of all 200 over two polls for both TCP and UDP, including
interleaved background samples. Publication rotates without increasing the
128-point budget, and background collection does not consume its cursor or
serialize/copy unused response history. This follow-up is local pending final
tests/push; it has no final-head CI evidence yet.

This entry supersedes older NEXT_ACTION entries below. User has no real
game-client staging environment and authorized Merge only if all work is done;
this is not a waiver of acceptance criteria. PR must remain Draft until verified.

Implemented locally: additive migration 96, separate endpoint-free UDP
transaction history, independent per-leg measurement timestamps, a both-flags
gated/joined node background sampler, combined TCP+UDP 100000-row admission and
seven-day retention, eight-account rotating collector, scoped history API,
separate UDP chart/table, and bounded automatic evidence alerts on existing
polling (no extra RPC or external message). No loss/in-game ping is invented.

Verified locally: full networkintelligence, nodecontroller, nodeagent, API and
backup suites; migration suite after registering version 96 (rerun also covers
legacy schema-95 without Goose metadata); real sockets→mTLS→API→database→browser
with persisted UDP and two automatic diagnostic findings; four-process SQLite
backup/restore/flag rollback; actual current→baseline→current panel binary
rollback preserves TCP/UDP/accounting; dashboard production build and lint.
Frontend parallel run timed out in unchanged Router.session test (120/121
passed); sequential run passed all 121 with the same assertions/default timeout.
Two existing lint warnings and build CSS/chunk warnings remain.

Sampler microbenchmark on Windows i5-13400F: 8/128/4096 UDP flows measured
0.421/1.050/3.900 ms per sample, 20032/60165/1336144 B allocated per operation.
This is not 2-vCPU forwarding/RSS evidence. CI now runs the same benchmark in
the disposable 2-vCPU/2-GiB guest, along with new node worker/race tests and
unchanged WireGuard forwarding workload. Linux guest-owner Python test was
attempted on Windows and failed on unavailable os.killpg; Linux CI is required.
Native MySQL/MariaDB backup test now seeds and checks UDP rows across success
and post-SQL file-failure automatic rollback; not yet executed on this new code.

NEXT SESSION CONTINUATION: finish publication-rotation regression/review and
push that follow-up excluding native-session-outbox and ignored artifacts.
Inspect ongoing 41adf2e6 CI and then every final-head job, especially Linux race,
recovery browser and sampler/forwarding benchmarks. Migration 96 + concurrent
TCP/UDP admission and native UDP backup recovery already passed all applicable
database matrix jobs on 41adf2e6; preserve those checks on the new head.
Fix actual failures. Reconcile all Stage 0–15
acceptance including bounded-history coverage, full staging and final release
artifacts/runbooks; no real-game-client pass is available. Do not mark any
unverified gate Complete, make PR Ready, Merge or deploy based on local tests.
See docs/network-intelligence-udp-history.md for limits and rollback semantics.

## Native database recovery and history correction — 2026-12-02

Native backup/restore test passed under race detection on both engines in run
46866283251: MariaDB 7.98s, MySQL 18.24s. The deliberate file-type mismatch
occurs after SQL import and env restoration; the test requires the automatic
rollback result and verifies exact prior scoped history, accounting, file/env
contents and removal of the restore journal. SQLite matrix also passed. This
supersedes the previous pending-native-backup note.

Review then reproduced a real timestamp defect: UDP activity for an account
advanced the TCP-only history aggregate time and emitted an old TCP RTT as a
fresh sample. A failing regression demonstrated two samples after TCP was idle.
The sampler now excludes non-TCP flows from TCP-series time/membership; the
regression passes and also verifies a UDP-only account creates no TCP history.
Unavailable TCP observations remain supported. No schema or accounting change.
NEXT_ACTION: validate this correction on the final CI head and reconcile the
remaining functional/release acceptance before Ready/Merge. UDP transaction
history is still separate/unimplemented; never label it as TCP ACK history.

## Continuation — 2026-12-02

Verified dc0a15e0: all five PR workflows passed. Network Intelligence run
46167232041 passed both isolated-wireguard and dashboard-browser. The latter
actually ran the new race-enabled Linux process/binary/browser recovery tests:
local traffic 9.40s, node process/version rollback 8.78s, panel binary rollback
6.40s, real browser recovery 20.53s and four-process panel backup/restore 8.29s.
No step was merely inferred from green color; logs were read. PR remained Draft,
OPEN/CLEAN, targeting dev. No Merge or Production action was performed.

Next independent release gate: native dump/restore of migrated quality history
on both real MySQL and MariaDB. Added an opt-in disposable-loopback test that
owns two generated schemas, verifies successful full restore and deliberately
fails file restoration after SQL import to verify automatic rollback of scoped
history, accounting and owned config. The database matrix now runs it under
race detection on both engines. Compile/skip is not a native database pass.
NEXT_ACTION: inspect the new database jobs, fix real failures, then reconcile
the remaining product/release acceptance criteria before any Ready/Merge claim.

## Merge-gate verification in progress — 2026-11-28

Inspected PR head 12ec9ea1 and its actual Linux logs, not just check colors:
Network Intelligence run 46145078044 passed raw UDP capture, real WireGuard
publication/reassignment, two-node overlapping addresses, GRE fault injection,
real WireGuard-to-browser history and audited optimization rollback. The 2-vCPU/
2-GiB forwarding fixture measured median OFF/ON 570.680/569.177 Mbps (-0.263%),
agent CPU 1.293/7.070 ms, zero echo-loss delta and exact 10000-packet observation
in ON trials. These results supersede earlier uninspected-Linux/benchmark notes.
Database, protocol, build and browser checks were also successful on that head.

The newly added subprocess/binary/browser recovery tests were skipped in that
Linux job because opt-in binaries/env were absent. The dashboard-browser job now
builds pinned baseline/current panel/node binaries and a race-enabled helper,
then explicitly executes those recovery tests on Linux and retains logs and
source/checksum evidence. New workflow scripts are not a pass until CI executes.

Tracked dev workflows publish build images/artifacts/manifests and GitHub Pages;
no direct operational-server SSH/deployment step was found. External deployment
hooks/watchers are outside this source inspection. No Production action is
authorized or performed. Keep the PR Draft until the new-head merge gates pass.
NEXT_ACTION: inspect the new Linux recovery job, fix reproduced failures, and
reconcile remaining acceptance criteria before Ready/Merge. No admin bypass.

## Delivery instruction — 2026-11-28

User explicitly authorized committing/pushing all accumulated Network
Intelligence changes to feature/network-intelligence-dev / PR 147. This
supersedes earlier local-only delivery holds below, but does not authorize
Production deployment or imply release readiness. Final pre-commit module,
API Network and focused Node Agent tests passed. Existing local integration,
browser, backup and binary rollback evidence remains documented below.
NEXT_ACTION after push: validate CI for the new head, retain Draft/release gates,
and complete outstanding disposable Linux WireGuard/full-staging acceptance.
Exclude the unrelated pre-existing native-session-outbox and ignored test
artifacts. No merge or Production operation is included in this delivery.

## Newest continuation: local staging recovery — 2026-11-28

Local-only item 4 work; no commit/push, CI inspection, merge or Production action.
Added and ran real subprocess/RPC/backup/binary/browser recovery tests:

- Node process termination rejects telemetry; reconnect on the same mTLS
  endpoint/client works. Actual stalled RPC returns DeadlineExceeded. Reused IP
  owner/peer and changed IP/peer publish only fresh owner counters/UDP quality;
  old unsolicited replies are rejected. Empty restart does not resurrect flows.
- Actual current node binary → archived HEAD baseline node with flags off →
  current binary passed on the same temporary data directory/mTLS endpoint.
- Full panel backup/restore uses four independent processes (prepare, restore,
  disabled rollback, re-enable); owned config flags, accounting and scoped
  migration-95 history survive. The previous same-process attempt exposed the
  process-scoped closed DB cache; the test now uses actual process restarts,
  without changing DB pool behavior or weakening an assertion.
- Actual current panel binary → baseline flags off → baseline history enabled →
  current passed. HTTP authentication, scoped history and accounting remained
  correct across versions. Baseline is 1c1dd80f693d5ea760a088241e2705e5be49420b,
  built from git archive; no checkout switch. Explicit -buildvcs=false was used
  after automatic VCS metadata lookup failed, with SHA/checksums recorded.
- Real authenticated API/built-dashboard browser recovery passed after owned
  node process death, actual RPC timeout, reconnect, IP reassignment and empty
  restart. Stale flows disappeared on 503; the replacement account was isolated;
  recovery restored fresh rows. No API/Node response mocks or browser page errors.

Tests: ProcessRecoveryAndVersionRollback 8.92s; PanelRestartBackupAndFlagRollback
0.90s; PanelBinaryVersionRollback 2.08s; BrowserRecoversFromNodeFailures 14.82s.
API Network regression, focused agent tests, existing backup interrupted-restore
and DB/file rollback tests passed; Go vet passed. Linux amd64 API/agent test
binaries cross-compiled (runtime execution not implied). Full checksums and local
reproduction: docs/network-intelligence-local-recovery.md. Test binaries/source
archives live under ignored artifacts/ni-recovery-1c1dd80f.

Boundary: portable socket/session adapters and Windows binaries are tested;
live kernel WireGuard ownership changes, routed tunnel continuity, Linux
systemd update/rollback, full multi-node staging and MySQL/MariaDB backup recovery
still need a suitable disposable runtime. No claim that Stage 14 or the entire
item 4 is release-complete. No production configuration or TC rule changed.

NEXT SESSION CONTINUATION (newest): preserve all local changes, await explicit
push approval. Do not repeat verified local process/browser/binary recovery
without a change. Remaining acceptance: disposable Linux WireGuard/kernel/tunnel
recovery and full multi-node staging; then final release/security/database and
update/rollback validation. Preserve unrelated untracked native-session-outbox.

## Latest continuation: local panel/Diagnostics — 2026-11-28

User reports existing remote CI green. Local item 3 was authorized; no remote
CI inspection, commit, push, merge or deployment was performed.

Fixed a missing connection: Diagnostics consumed TCP quality only. It now
consumes fresh supported UDP transaction RTT/variation, rejects invalid, stale,
future, absent and Source-query timing, and reports observations without
inventing loss, in-game ping or a definitive cause. Responses add optional
interface/source/protocol fields; the panel displays them and uses full flow
identity for finding keys so shared destinations do not mix sessions.

Verified `TestNetworkIntelligenceLocalTrafficToAuthenticatedPanel` and child
`TestNetworkLiveBrowserAgainstLocalNode`: actual local UDP/TCP socket I/O feeds
the decoder/session test adapter; the real Node Agent serves mTLS gRPC and the
real SQLite-backed authenticated API serves the built dashboard. No Metrics
response or browser API route is mocked. Four flows, two users and three session
interfaces sharing one UDP destination remained separate. The delayed session
had mean UDP transaction RTT 300.41645 ms and variation 99.6395 ms; only it
produced high_udp_transaction_rtt and variable_udp_transaction_rtt. Browser
assertions verified values, samples, evidence and diagnostic flow identity.
Unknown UDP quality and unobserved TCP ACK timing remained unavailable; UDP
loss stayed null. Anonymous/restricted authenticated requests returned 401/403.
Private bodies/session identifiers were absent; no browser page errors.

Other checks passed: full networkintelligence suite, focused agent tests, API
Network regression (including real mTLS history fixture), Go vet module/API,
production dashboard build, service Vitest and all nine Network Intelligence
Playwright regressions. Lint passed with two existing unrelated warnings;
build retained existing CSS/chunk warnings. UDP Diagnostic tests cover invalid
values/protocols/methods/times/sample counts and both measurement directions.

Boundary: the portable test uses application-socket receive times with test
IP/TCP headers and bindings. It does NOT exercise Linux raw capture, WireGuard
peer publication, actual TCP ACK timing or GRE faults. Docker Linux daemon was
unavailable; WSL inventory showed only docker-desktop. No service was started
or host network changed. Full item 3 kernel/WireGuard-quality/fault-to-dashboard
acceptance remains pending; no stage is declared release-complete from this.

NEXT SESSION CONTINUATION (newest): retain all changes locally until explicit
push approval. Local socket→agent→mTLS→API→browser acceptance has passed; do not
repeat without changes. Remaining: disposable Linux capture/WireGuard quality
and fault-to-dashboard validation, then staging recovery/release gates. Preserve
untracked native-session-outbox. Reproduction/bounds are documented in
docs/network-intelligence-local-panel-validation.md.

## Local-only continuation — 2026-11-28

User explicitly requested application/UDP work locally, with no push until a
later instruction. No commit, push, CI inspection, merge or Production action
was performed in this continuation. Existing remote head remains unchanged.

Stages 4/5: added bounded paired STUN, Valve **direct** GameNetworkingSockets
challenge and Discord Voice discovery parsing/correlation; full Source query
GameIDs use the existing signature engine's versioned v2 catalogue (CS2/Dota 2
server-query scope). Shared transports never establish the game executable.
Port-only/unknown/truncated/conflicting evidence remains Unknown. UDP RTT and
variation require fresh unambiguous transactions; Packet Loss remains null/N/A.
Retries, duplicate replies, reordering, capture gaps and lease replacement are
covered. No extra worker or forwarding/configuration operation was added.
Node telemetry and the existing dashboard expose method, samples, evidence,
revision, timestamps and limitations. TCP ACK history semantics are unchanged.

Verified locally: full networkintelligence tests including real UDP loopback;
Node Agent NetworkIntelligence/NetworkApplication tests; Go vet; dashboard
production build and TypeScript check; service Vitest; lint (two pre-existing
warnings); all nine Network Intelligence Playwright scenarios using installed
Chrome, including UDP evidence/query/Unknown rendering and existing permissions,
history, optimization/rollback and diagnostics UI scenarios. Fuzz parser passed
86,556 executions over 11 seconds. Unknown-header parser benchmark: 3.337 ns/op,
0 B/op, 0 allocs/op on this Windows i5-13400F; this is not a forwarding benchmark.
Linux amd64/arm64 networkintelligence test binaries cross-compiled.

Failures/limits: normal restricted loopback timed out; the same test passed via
authorized local execution. Initial Playwright attempts encountered restricted
loopback, an owned prior test's occupied port, and missing bundled Chromium;
after closing that test and using installed Chrome, all nine scenarios passed.
The new UI test initially selected exact text from a cell that also contained
the sample count; corrected to assert the complete cell RTT AND sample count.
Race could not execute because CGO and a C compiler are unavailable. The added
Linux raw-capture UDP test requires the disposable guest marker and was compiled,
not executed here. Real game clients/SDR, full WireGuard-to-dashboard E2E for
these protocol measurements and OFF/ON forwarding overhead remain unverified.
Neither Stage 4 nor Stage 5 is declared release-complete from local fixtures.

NEXT SESSION CONTINUATION (latest): retain this local working tree; do not push
or inspect CI unless the user explicitly resumes those actions. On authorization,
run the new raw UDP capture test and race/forwarding suites in the disposable
Linux guest; validate supported real-client exchanges and catalogue evidence.
Do not name an encrypted/shared application without proof. See
docs/network-intelligence-udp-evidence.md for supported measurements and limits.
Preserve the unrelated untracked native-session-outbox directory.

Base commit is c1a35e44dd644c2a41bc99a4987d613e4d8b79fc. Development branch is feature/network-intelligence-dev. Previous commits 30541f4d and 008d012e remain on feature/network-intelligence.

| Stage | Verified progress | Release acceptance still required |
| --- | --- | --- |
| 0 Audit | Base and existing runtime contracts reviewed | Check current branch against dev and record final production compatibility risks |
| 1 Presence and flags | Feature-gated API and authorization tests | Verify flags off/on and shutdown in full-stack staging |
| 2 TCP/UDP tracking | Encrypted WireGuard reassignment and multi-interface fixture passed | Real overlapping nodes, delayed packets, and complete panel telemetry path |
| 3 TCP quality | ACK estimator and real capture test passed | Validate live panel quality with induced delay, retransmission and capture gaps |
| 4 Application detection | Signature classifier connected to node telemetry | Verified signature distribution and actual game/application destination scenarios |
| 5 UDP quality | Real UDP flow counters | Protocol-specific RTT/jitter/loss validation, unavailable where unsupported |
| 6 Infrastructure | Kernel counter rates and MTU wired through node and panel | Real tunnel health, GRE and path diagnostics with induced faults |
| 7 Live dashboard | Build and intercepted browser tests passed | Browser with live panel and Node Agent under traffic |
| 8 User details | Account history chart and live flows available | Live multi-session account and persisted history browser validation |
| 9 Diagnostics | Read-only evidence findings available | Validate correct findings and safe probe scope in staging |
| 10 Optimization | Complete: scoped per-user WireGuard TCP MSS, administrator audit and real rollback verified | Keep both feature flags off until an authorized staged rollout |
| 11 Alerts and history | Durable writer and migration matrix tested | Live worker persistence, expiration, alert delivery and restart in staging |
| 12 Security and regression | Targeted authorization and race tests passed | Full final-head compatibility, threat review, regression and CI |
| 13 Performance | Isolated socket-load measurements recorded | Production-shaped forwarding/load comparison including storage, CPU/RAM and loss |
| 14 Staging | Individual traffic and browser fixtures available | Full-stack staging with live traffic, failure recovery and rollback |
| 15 Release | Pending | All stage gates, green final CI, panel/node builds, checksums and tested update/rollback commands |

Presence cherry-pick completed as cb205472. Configuration, origin and Presence tests passed. b9395e56 adds explicit opt-in and proxy configuration regression coverage. d5908cad introduces bounded attribution storage. 8fe51d43 adds replay high-water retention and collector epochs. 2b51e248 enforces forwarding header trust at API ingress. Trusted loopback proxies remain supported and must overwrite incoming forwarding headers.

The attribution package tests pass. Windows race execution is unavailable with CGO disabled. High-water entries consume bounded capacity until rebinding, and admission stops when capacity is reached. There is no packet collector or RPC integration yet. No Stage 2 real-traffic or feature off/on performance result exists.

eac6ccfa adds metadata-only IPv4/IPv6 TCP/UDP decoding. c60f1324 adds explicit AF_PACKET capture on one interface and an opt-in real TCP/UDP loopback test. All seven package tests passed with the Go race detector in a Linux container using 2 CPUs and 2 GiB RAM, external networking disabled and CAP_NET_RAW. This validates capture and core tests, not per-user live attribution or performance.

NEXT_ACTION is to establish a capture lifecycle barrier around every WireGuard syncconf, targeted mutation, quota removal and runtime shutdown. Close old sockets before ownership changes, then verify applied kernel AllowedIPs against managed peer identity and publish a fresh generation. Desired policy and usage-helper files are written before runtime activation and cannot independently authorize ownership. Receipt timestamps are userspace timestamps and cannot prove packet capture-time ownership. Resolve duplicate observation points, kernel drop reporting and queued download ambiguity before counting per-user traffic. Keep Xray destination observations Unattributed until a validated authenticated-session source exists. Stages 3 through 15 remain pending. No release artifacts, update commands or production readiness claims are available.

Stage 2 must correlate verified peer ownership with node, interface, address and lifecycle generation. Ambiguous observations remain Unattributed. Xray OnlineMap supplies presence and requires an additional validated source for destination attribution. Production changes require explicit approval.

Stage 2 continuation commits are 3532a82d (session capture adapter), 5fd2190a (bounded socket buffer and observation drop diagnostics), 548eac12 (exact kernel peer snapshot verifier) and fb74e3c0 (real TCP/UDP adapter test). All nine networkintelligence tests passed under Linux race detection in an isolated network namespace with CAP_NET_RAW, 2 CPUs and 2 GiB RAM. The real adapter fixture verifies endpoints and binding identity with supplied bindings. It does not prove live WireGuard lifecycle ownership, precise packet counts or performance. Targeted verifier tests passed on Windows. Actual runtime hooks remain the next integration step. No final release acceptance criteria have been relaxed.

Latest continuation adds 7b7a9371 (synchronous socket readiness), 430ba05c and 59a4f524 (bounded TCP ACK timing estimator, real TCP test and core benchmarks), and fc7a0969 (default-disabled capture lifecycle and WireGuard apply/removal/disconnect hooks). All 16 networkintelligence tests passed with Linux race detection, including real capture. Targeted Linux Node Agent WireGuard and lifecycle regression tests passed in 6.573 seconds. The 2 CPU/2 GiB container measured estimator window cycles at 738 ns for 16 segments, 3506 ns for 64, 26469 ns for 256 and 306168 ns for 1024. These are estimator microbenchmarks and do not establish VPN forwarding overhead or deployment capacity.

NEXT_ACTION now requires initializing the node monitoring manager behind a default-off node flag, obtaining applied interface identity and exact kernel peers after successful runtime application, and publishing verified captures. Lifecycle hooks already revoke before apply/removal/disconnect. Complete real WireGuard reassignment tests, collector telemetry and panel integration before Stage 2 acceptance. TCP ACK timing core is implemented, while per-flow wiring, distributions and user-facing measurement labels remain incomplete. PR 147 remains Draft.

33c704ad implements default-off node activation after verified WireGuard apply and bounded telemetry through additive MetricsResponse field 6. The full-access GET /api/network-intelligence/node?node_id endpoint reads snapshots without runtime reconciliation. Node snapshots omit session identities and cap responses at 250 flows. Targeted node activation, API authorization, configuration and proxy tests passed. The networkintelligence package tests passed. 12877f59 adds bounded RTT distributions and 8bd25afd adds a versioned evidence-based signature engine; both still need capture/panel integration and trusted signature provisioning.

NEXT_ACTION is real WireGuard lifecycle/reassignment validation of activation in Linux, end-to-end telemetry tests with old-agent compatibility, and integration of captured TCP quality into the bounded snapshots. Dashboard, diagnostics, historical storage, optimization, resource benchmarks and final release acceptance remain incomplete. Do not mark PR ready or supply production update commands yet.

Latest verified continuation through d9234272 includes per-flow split-leg TCP quality and capture-gap invalidation (99b6fb9f,12a718f5), evidence-only diagnostics (0b2c8687,b5245ce3), explicit signature loading/classification (1e4ee192), real WireGuard and actual Node Agent same-IP reassignment plus simultaneous multi-interface account tests (6493345a,83266c85,0a519f0c,a877814f), resource fixture report (db9ea3bf), observation-rate circuit breaker (9736d567), and live full-access dashboard (d9234272). All collector tests and targeted WireGuard regressions passed in isolated Linux race runs. The actual Node Agent multi-interface publication fixture passed race detection. Dashboard production build and TypeScript passed; all 121 Vitest tests passed with threads disabled. Three Playwright UI tests passed using intercepted API fixtures, validating rendering/access/error behavior rather than a real full-stack telemetry path.

CI failure diagnosis found TestAdminSessionLoginBehindReverseProxy used httptest's untrusted default peer. 237f5415 explicitly models the trusted loopback reverse proxy and preserves the successful-login assertion and separate untrusted-header rejection tests. Remote CI must be rerun after push. Resource fixture results and limitations are in docs/network-intelligence-resource-fixture.md. The provisional node observation ceiling is 10000 packets/second/interface, with no claim of production capacity. On budget exhaustion capture closes and revokes its flow generation.

NEXT_ACTION is to inspect new CI results, validate real overlapping-node and delayed active-flow reassignment, and connect full-stack telemetry/browser acceptance. History, alerts, infrastructure and tunnel diagnostics, permitted optimization/audit/rollback, trusted application database distribution, protocol-aware UDP timing, full staging and release readiness remain incomplete. The signature engine currently requires an administrator-supplied verified database and cannot claim built-in game coverage. PR 147 remains Draft. No final update commands are validated.

0af5b73a fixes the actual dashboard CI hook-dependency errors. Local lint has zero errors and two existing warnings; all 121 dashboard tests passed again with threads disabled. The failed build/dashboard runs 45944611689 and 45944611755 require a new push to revalidate this fix. 83bbd50d adds bounded volatile per-user quality history/alerts with strict timestamps, retention and reset-safe deltas. It is not yet wired to storage/API/charts and does not persist through restart. 454a4a08 and 44838e66 add cached read-only Linux fragmentation/reassembly/softnet/interface counters as interval rates in node telemetry. Windows delta/targeted activation tests passed; Linux parser execution still remains. First samples and counter resets have no rates.

NEXT_ACTION is to run Linux infrastructure parsers and latest CI, then wire bounded history to actual sample aggregation and authorized charts. Durable history/notification delivery, GRE/path probes, permitted MSS optimization with audit/rollback, overlapping-node and delayed-packet acceptance, full regression/staging and release remain pending. Preserve Draft status.

Linux infrastructure parsers and activation passed race detection in the 2 CPU/2 GiB isolated container (1.040s). The latest dashboard/binary matrix and database CI passed, while full build/native-race remained running at inspection. Isolated WireGuard CI failed specifically at mount --make-shared /run/netns with Permission denied; e2ecaff7 exposes this environment failure without suppressing assertions. Local isolated Docker WireGuard traffic tests remain successful.

7b7546bb wires actual account quality history into node telemetry and full-access GET /api/network-intelligence/history?node_id=&user_id=. It aggregates before live-flow truncation, weights upload ACK samples, rejects stale/duplicate observations, downsamples at five observed seconds, retains4096points globally/60per user for30minutes, and transmits128latest points with truncation flag. Targeted node/API history tests passed. Storage is explicitly volatile and collection is on telemetry reads, so continuous durable history acceptance is not met.

NEXT_ACTION is authorized user-history chart integration, a valid CI namespace fixture execution strategy preserving isolation/security, and durable background sampling/retention with backward-compatible migrations. Remaining production acceptance includes notifications, GRE/path/protocol-aware UDP, safe optimization audit/rollback, overlapping-node/delayed active traffic, full-stack staging and release commands. PR147 remains Draft.

History charts, provisional SQLite-tested durable schema/repository (2fff761d), and VM-based CI isolation (368aff39) are now available for review. Browser fixtures passed four tests, including history gaps and retention labels. The VM run still needs CI validation. Next implement bounded background persistence and validate MySQL/MariaDB migrations and real full-stack staging.

Durable quality history now has a default-off panel worker controlled by ANTIMAGE_NETWORK_HISTORY_PERSISTENCE alongside the main feature flag. It polls up to four nodes per minute in rotation and retains up to eight fresh account observations per node poll. Authorized reads in durable mode use the database even during a node outage. Targeted history/config tests and in-memory SQLite offline-node API coverage passed. Single authoritative panel writer is required. Full worker integration, MySQL/MariaDB CI, retention when there are no fresh inputs, broader sampling coverage, notifications and release validation remain. VM CI run 45982003811 was still running at inspection.

Durable history workers now have independent retention, rotated user selection, and SQLite integration coverage for limits, ordering, restart, and concurrent admission. The WireGuard VM CI passed. Expanded migration 95 assertions run on MySQL and MariaDB in Test Database Migrations. See PROJECT_STATE.md for exact coverage and remaining release work.

Database CI 45982997192 passed on e850e185. MySQL and MariaDB verified the migration 95 history table and retention index through a transactional insert, read and rollback. The SQLite job passed the targeted Race suite. Local tests added in 47ce4442 exercise startup retention with both flags and durable ordering after repository recreation. The full live Node Agent-to-panel history path and persistence load remain staging requirements.

The dashboard now renders sampled interface MTU and interval counter rates. Lint, TypeScript and five intercepted Playwright scenarios passed. NEXT_ACTION is a live full-stack check of node history and interface telemetry, followed by the outstanding tunnel and UDP measurement gates.

Dedicated gRPC Metrics requests now explicitly opt into sensitive Network Intelligence snapshots. Health and ordinary Metrics preserve the existing runtime response and avoid collecting or serializing flow metadata. The real gRPC handler passed the in-memory transport regression. Full live browser-to-node staging and final CI remain acceptance gates.

Stage 6 evidence: the node reads Linux interface operstate and the panel displays it alongside MTU. Real kernel loopback sampling passed under the race detector. Five browser tests passed with API fixtures. Interface operstate is a link indicator. Peer liveness and end-to-end GRE path validation remain separate acceptance criteria.

Stage 12/14 evidence: controller-to-real-Node-Agent metrics over loopback mTLS passed with migrated SQLite state and two agents (enabled and disabled). NEXT_ACTION is staging with live attributed traffic through the same authenticated transport, durable storage, and browser. No stage-completion status changed.

The isolated real WireGuard reassignment fixture now reads live TCP and UDP telemetry through the registered Node Agent gRPC service before and after peer reassignment. It checks both protocols and exact account/node identity. The fixture passed with Linux race detection in 2.337 seconds. Browser-to-panel execution, durable worker staging and the remaining release gates are still open.

Stage 9 now reports node-scope softnet drops and IPv4 fragmentation/reassembly failures using recent measured counter rates. It excludes stale and missing intervals. Targeted Go/API tests and six browser fixture scenarios passed, with dashboard lint and type checking. The browser suite is now included in the isolated Network Intelligence CI workflow. Live induced-fault staging and final CI acceptance remain open.

The Network Intelligence panel now shows valid node memory counters from the same authenticated metrics response. Real controller-to-agent mTLS tests and six browser fixture cases passed. This adds dashboard resource visibility. Forwarding overhead, UDP/tunnel measurements and the integrated release gates remain open.

Stage 13 tracker microbenchmark on Windows: 1, 1024 and 4096 resident flows took 268 ns, 19.9 us and 90.3 us per observation before the change and 233 ns, 270 ns and 290 ns after it, with zero allocations per update. Snapshot still expires flows and replay high-water marks still bound admission. This isolates tracker cost. The Linux forwarding benchmark is still required.

NEXT_ACTION: extend TestNetworkIntelligenceReadsRealNodeMetricsOverMTLS with the real traffic fixture from internal/app/nodeagent/network_intelligence_wireguard_linux_test.go in a disposable Linux VM. Assert attributed TCP/UDP telemetry, worker persistence after restart and live browser rendering without intercepted API responses. Check current PR CI while developing. Then proceed with the remaining acceptance criteria in the table. Keep PR Draft until all gates pass.

## NEXT SESSION CONTINUATION

The existing real encrypted WireGuard reassignment fixture now queries the real Node Agent over loopback mTLS and passed the Linux race test with 2 CPUs, 2 GiB RAM and no external network. Both TCP and UDP must match the new account and node after reassignment. The fixture still bypasses the panel.

NEXT_ACTION: connect this fixture to the production Node Controller and the panel history worker in the disposable Linux lab. Verify SQLite persistence across a panel restart and use the authenticated dashboard without intercepted responses. Check PR CI alongside this work, then continue the remaining acceptance criteria in the table.

The real WireGuard reassignment fixture now calls the production panel Node Controller, backed by migrated SQLite, to read TCP and UDP flow ownership over mTLS. The isolated Linux race run passed in 6.901 seconds with 2 CPUs and 2 GiB RAM.

NEXT_ACTION: expose the disposable live Node Agent endpoint to an API-package integration fixture so the actual history worker can sample through the production controller. Reopen the panel database and verify authenticated history reads, then run the browser against that live API. Keep PR Draft pending all gates.

The production history collector, controller and history handler now have a loopback mTLS integration test backed by migrated file SQLite. Two polls of the same fixture snapshot yield one point. The test closes the RPC server and database, reopens SQLite, and verifies timestamp, account, node and RTT through the full-access handler. Linux Race and Windows loopback tests passed. The source snapshot is controlled by the test, and the handler is invoked with a supplied authenticated principal.

NEXT_ACTION: feed the existing live WireGuard agent into this history transport test instead of the controlled snapshot. Use the real admin login and browser against the running API, then continue the remaining acceptance gates. Keep PR Draft.

The production history collector now runs in the live WireGuard reassignment fixture through the authenticated Node Controller. It saves one deduplicated sample for the new owner, shuts down the Node Agent RPC server, then reads that sample from reopened file SQLite. The same collector loop remains in use by the panel with its existing configuration and scheduling.

NEXT_ACTION: verify the durable data through the real login and HTTP middleware with the running dashboard. Reuse the existing real WireGuard fixture and follow the login setup in internal/app/api/admin_auth_test.go. Confirm the browser reads live flow and history routes without interception. Continue the remaining stage gates and leave PR Draft.

The durable-history integration now reopens the database through the production panel constructor, starts its real HTTP router, verifies anonymous requests are denied, logs in as a full-access administrator and reads the persisted sample using the issued session cookie. This test uses the controlled gRPC snapshot. The separate Linux WireGuard fixture verifies live capture and storage through the same production collector.

NEXT_ACTION: add and execute a Playwright scenario against a single loopback origin serving the built dashboard and the real panel API, with the WireGuard fixture supplying live node data and presence for node 7/account 42. Assert both flow and history requests reach the real server. Continue the remaining stage gates and keep PR Draft.

Playwright now runs against the built dashboard and real panel routes on a single loopback origin without intercepting HTTP. It logs in with a real session, selects node 7 and account 42, and checks the durable sample returned from the reopened SQLite database and rendered in the history table. The Windows Chrome run passed after rebuilding an outdated dashboard bundle. The isolation workflow now runs this scenario against a fresh production build. The sample originates from the controlled mTLS fixture.

NEXT_ACTION: reuse the Playwright scenario with a panel started from the live Linux WireGuard fixture's SQLite database and Node Agent endpoint. Keep the agent available while the browser asserts TCP/UDP flows and durable history for the new owner. Then perform the remaining Stage 0-15 acceptance, including the forwarding benchmark, outage recovery and release rollback. Keep PR Draft.

SQLite migration CI, PR Build, Binary Build and dashboard-browser failed on the same test setup issue: the temporary panel constructor tried to create /var/lib/antimage/certificates on a non-root runner. The integration test now supplies a temporary CertificateBase. The exact SQLite race test selection passed in isolated Linux as UID 65534, and Windows Chrome passed the real panel browser scenario again.

NEXT_ACTION: inspect CI for the certificate fixture fix, and continue combining the real WireGuard fixture with the authenticated dashboard browser scenario. Preserve the Stage 0-15 acceptance gates above and keep PR Draft.

PR database matrix 46003449308 passed SQLite, MySQL 8.4 and MariaDB 10.6 on c164e01c. The matrix now also runs the production history repository against each migrated disposable database, including the 100000-row boundary under concurrent admission, duplicate suppression, scoped reads, ordering and retention. The expanded tests passed locally on a freshly migrated SQLite file. MySQL and MariaDB results for the expanded tests are pending.

NEXT_ACTION: verify the expanded three-engine CI matrix. Continue combining the live WireGuard fixture with the authenticated browser, then work through the remaining acceptance gates. Keep PR Draft.

Expanded database matrix 46004216171 on 43809939 reported MySQL success, SQLite failure and MariaDB in progress at inspection. The SQLite workflow supplied a relative filename to both the CLI and Go tests. Go runs package tests from their source directory, so the relative URL does not refer to the file migrated at checkout root. The workflow now constructs an absolute URL from GITHUB_WORKSPACE. The local reproduction failed with no such table on the relative URL and both durable repository tests passed on the same migrated database using the absolute URL. Access to the failure log and publication require the GitHub tool review to be available.

NEXT_ACTION: compare the verified local relative-path failure against the GitHub job log. Commit the workflow correction and checkpoint, push to PR 147, and verify all three expanded matrix jobs on that commit. In parallel, continue the live WireGuard-to-browser staging integration. Keep PR Draft.
GitHub confirmed both MySQL and MariaDB passed the expanded repository matrix on 43809939. Both SQLite failures matched the local missing-table reproduction. CI must validate the absolute-path correction.

The SQLite absolute URL fix is published as 1ac0ee2e. The replacement PR database run is 46029983562 and all three jobs were running at inspection. The browser script now has local, syntax-checked assertions for real WireGuard TCP/UDP ownership and durable sample rendering. The Docker Desktop Linux engine pipe was unavailable, so that mode has not been run.

NEXT_ACTION: check run 46029983562. Restore access to a disposable Linux lab, connect the existing WireGuard fixture to the real panel browser harness and execute network-intelligence-live.mjs with --real-wireguard. The script changes are local until that mode passes. Continue the open Stage 0-15 gates and keep PR Draft.

Database compatibility update: corrected PR run 46029983562 passed all three expanded jobs on 1ac0ee2e (SQLite, MySQL 8.4, MariaDB 10.6). This includes migration 95 and the production repository tests for capacity, concurrent admission, idempotency, ordered scoped reads and retention. No re-run on 1ac0ee2e is required.

The local browser integration now has a test-binary handoff. The Linux Node Agent test can keep its mTLS endpoint live after collection and invoke the API test binary with its migrated fixture SQLite file. The API test starts the actual panel and uses the existing Playwright script in real WireGuard mode. The refactored controlled scenario passed in Chrome. The new live mode remains unexecuted.

NEXT_ACTION: in a disposable Linux guest with WireGuard, Node and Chromium, build the API test binary with go test -c ./internal/app/api and point ANTIMAGE_NI_BROWSER_PANEL_TEST to its absolute path. Build dashboard assets and set ANTIMAGE_NI_BROWSER_DASHBOARD to the dashboard directory. Run TestNetworkIntelligenceRealWireGuardPublication with ANTIMAGE_WIREGUARD_NI_E2E=1, then run adjacent regression checks before publishing the local browser integration. The only local WSL distribution is Docker Desktop and is stopped. The existing disposable guest CI route remains available for provisioning the combined test. Continue open Stage 0-15 acceptance and keep the PR Draft.

The disposable guest CI job now packages the Linux API test binary, Node, Playwright and a fresh dashboard build. It installs Chromium inside the guest and invokes the authenticated browser against the real WireGuard Node Agent while its RPC server is still live. The Windows host could not execute the Linux guest cleanup tests because it lacks POSIX process-group operations. The existing guest workflow will execute them on Linux.

NEXT_ACTION: inspect the new Network Intelligence Isolation result. Fix and rerun any guest provisioning, live flow, or history browser failures. The replacement three-engine database matrix is already verified on 1ac0ee2e. Once the combined test passes, continue the open stage acceptance gates. Keep PR Draft.

While combined staging CI 46030755602 ran, the node snapshot was made newest-first before applying its 250-flow API cap. History still aggregates the full bounded set. A 251-flow Node Agent regression verifies that the oldest flow is omitted and the newest appears first. Targeted Node Agent tests passed on Windows.

NEXT_ACTION: keep checking the combined live WireGuard/browser run and address any failures, then finish the open stage gates in the table. The 250-flow ordering fix is independent of guest provisioning. Keep PR Draft.

Combined run 46030755602 reached the real flow API and passed TCP/UDP and account attribution assertions. The browser then failed to locate the protocol badge using a word boundary on concatenated cell text. The locator now matches the actual badge inside the cell. The history assertion still requires successful guest execution.

NEXT_ACTION: inspect the combined guest retry, validate the durable history browser assertion and address any remaining failures. Continue the open stage gates and keep PR Draft.

While the guest retry was queued, Stage 9 gained evidence for measured per-interface RX/TX drops and errors. It reports the highest valid sampled rate per category with interface and interval, and filters unavailable values. Targeted diagnostics and API tests passed. This is interface evidence; path loss and GRE availability still require separate validation.

NEXT_ACTION: check the live browser guest retry, then validate interface evidence with induced faults in staging and continue the open stage gates. Keep PR Draft.

One-click diagnostics now report missing or stale node telemetry even when the node supplies no flows. The loopback mTLS integration verifies the node-scope finding. The live guest retry was still queued at inspection.

NEXT_ACTION: read guest run 46031543178 and resolve any issues in the combined scenario, then proceed with induced-fault staging and the remaining release gates.

Local batch begins with preserving the selected node and account when presence expires so an administrator can continue reading already-selected durable history. Selecting another node clears the old account selection. All seven dashboard Playwright fixture tests and TypeScript passed. Lint passed with two existing warnings. This does not add discovery of accounts that were offline before the page was opened.

NEXT_ACTION: leave this batch uncommitted until the remaining work is ready to commit together. Check guest run 46031543178 (dashboard-browser passed, isolated-wireguard was queued), then continue the combined staging, UDP/tunnel measurements, optimization with tested rollback, benchmarks and release acceptance from the table. Keep PR Draft.

The current isolated-wireguard CI failure occurred before test execution: the QEMU guest had no reachable SSH provisioning path. Its user-mode network was configured inside 127.0.0.0/8, which Linux reserves for loopback. The guest now receives an address from a private 10.31.0.0/24 network; the test discovers the guest interface address and binds its fixture gRPC server on all guest interfaces, while ordinary local tests bind loopback. The current Codex Windows sandbox also blocks local loopback connects (`connectex: ... forbidden by its access permissions`); rerunning the focused API and Node Controller mTLS tests with approved local-network access passed (API 3.383s, Node Controller 1.814s). This Windows sandbox denial is not treated as a product regression.

The private subnet fixed guest SSH provisioning, and selecting the first global IPv4 address fixed Ubuntu's predictable interface naming. The first complete guest run then confirmed real TCP/UDP WireGuard capture and peer reassignment, but browser node telemetry returned 503 because the parent fixture stopped its in-process Node Agent before the panel restart. The test now leaves the Agent running while closing and reopening the panel database. Network Intelligence Isolation run 46039891480 passed on 9f6becb0: real WireGuard TCP/UDP capture, peer reassignment, mTLS telemetry, durable SQLite history after restart, authenticated browser flow rendering, and both guest binaries' race-instrumented suites. Dashboard-browser, expanded database matrix, and binary build also passed on that SHA. PR Build Go race and Native Protocol E2E were still running when this evidence was recorded. Stage completion statuses remain unchanged; PR 147 remains Draft.

NEXT_ACTION: continue the existing unmet Stage 0-15 acceptance criteria and recheck PR Build and Native Protocol E2E for 9f6becb0; do not infer release readiness from the passing Network Intelligence isolation run.

Grouped pending batch verification: preserved selected durable history after user presence disappears, isolated the live mTLS RPC test address inside the disposable guest network, and retained the selected node option when presence records expire. The focused Chrome history test and TypeScript passed. API history mTLS test passed on Windows. Production shaping, full CI and live guest execution remain pending.

The live Linux fixture ordering is now stronger. The WireGuard Node Agent remains active while the browser reads real TCP/UDP flows. The test then stops the agent, reopens SQLite, verifies durable history directly, starts a fresh panel over that database and asks Playwright to read/render the persisted history again.

2026-11-27 verification on `54b36cd0b30da8364e27e2d34926581d3c587020`: GitHub PR checks now report success for the published PR build/race job, isolated Network Intelligence WireGuard scenario, native protocol E2E, SQLite/MySQL/MariaDB migration matrix, dashboard browser checks, and cross-platform binaries. The PR remains Draft. The exact same source address, interface, UDP tuple, and ports bound to two different nodes now have a focused regression test proving separate user/byte counters and isolation after reassignment on only one node. `go test ./internal/app/networkintelligence -count=1` and the focused overlap/reassignment tests pass locally; `git diff --check` passes. Windows race execution cannot run here because CGO is disabled and no C compiler is installed; Linux race coverage is provided by the passing isolated CI job. This focused tracker test is not a substitute for induced multi-node live traffic.

NEXT_ACTION: continue remaining open acceptance gates: run a live two-node overlapping-address WireGuard scenario; integrate/validate real UDP quality and game signatures with evidence; induced GRE/MTU/path faults; validate optimization audit and rollback; production-shaped forwarding benchmarks/resource impact; full-stack staging recovery and tested release rollback/update artifacts. Recheck CI after the pending local test commit. Do not mark any stage complete solely from unit/CI success; keep PR 147 Draft and do not touch Production.

A repeatable resource run is now wired into the isolated Network Intelligence guest: a separate non-race test binary runs the existing Feature OFF/ON paced UDP echo comparison under the guest's 2 vCPU / 2 GiB limit, and its JSON log is retained as a CI artifact even on failure. It reports elapsed rate/latency, process CPU, Go heap, captured packet/flow counts and collector drops. Scope is explicitly limited to the echo fixture plus collector; this does not measure VPN forwarding impact or production-user capacity. Git Bash shell syntax and diff checks passed locally. The Linux-specific guest cleanup unittest cannot run on this Windows host (`os.killpg` is unavailable), so CI must validate it and the new guest measurement before Stage 13 advances.

NEXT_ACTION: validate the new 2-vCPU/2-GiB resource artifact and remaining checks on the latest head; then use the recorded evidence alongside the still-required production-shaped WireGuard forwarding test. Continue open acceptance gates for real two-node overlapping addresses, verified application signature data, UDP quality, induced GRE/MTU faults, optimization/rollback and full release validation. Keep PR 147 Draft; no Production actions.

The resource workflow now executes successfully in the disposable guest, with no echo timeouts and zero kernel observation drops in the paced trials. However, review of run 46058877330 found its flow-count and serialized-snapshot metrics were sampled after collector shutdown, so all monitoring-on trials incorrectly reported zero flows. Those fields are explicitly rejected as evidence. The measurement now snapshots before teardown and fails when it observes no attributed live flow. CI on the revised test must pass and produce nonempty flow snapshots before considering this part of Stage 13 verified.

Follow-up to Linux run 46060432036: the corrected benchmark advanced through the monitoring-on flow assertion (otherwise it would have failed before teardown), but then failed because `SessionCapture.Stop()` returns `context.Canceled` for ordinary cancellation. Existing capture tests explicitly expect this return value. The resource test now treats only that normal cancellation as success and continues to fail on other stop errors. No completed monitoring-on metrics were emitted in this attempt; rerun remains required.

CI run 46060431914 also exposed a separate native IKEv2 accounting mismatch after CHILD_SA rekey: the test observed 840 bytes where its 1008-byte oracle expected. Three pings succeeded, but the second accounting checkpoint was short by 168 bytes. This is outside Network Intelligence; do not waive the assertion. It requires reproducing and tracing strongSwan/XFRM generation accounting after rekey before the protocol suite can be considered green.

2026-11-27: latest head `52ef85110f3069ba6c35f5a55b8031dc0b3de007` passed isolated run 46061180817. The corrected resource test reports nonzero live flow snapshots for 10-500 clients, zero echo timeouts and zero reported collector kernel drops. At 500 clients OFF/ON throughput was 896.0/907.2 echoes per second, process CPU 737.959/1029.176 ms, and ending Go heap 1,133,120/2,876,856 bytes. SQLite, MySQL, MariaDB, dashboard browser and native IKEv2 passed; the earlier IKEv2 mismatch did not recur. Some cross-platform and native protocol/race jobs were still running at last poll. This fixture is loopback only and not a production-shaped forwarding result.

NEXT_ACTION: verify every CI job on `52ef8511`; then run production-shaped WireGuard forwarding and live two-node overlap tests, evidence-based UDP/game detection, induced GRE/MTU faults, optimization audit/rollback and release rollback. Keep PR Draft and do not access Production.

2026-11-28: added `TestNetworkIntelligenceRealWireGuardOverlappingAddressAcrossNodes`, a disposable Linux E2E with two independent Node Agent instances, two client namespaces, the same WireGuard tunnel source IP on both nodes, distinct account/node identities, and bidirectional TCP and UDP traffic. The test asserts real handshakes, destination tuples, both-direction byte counters, and per-agent isolation. Linux amd64 nodeagent test-binary cross-compilation and focused Windows nodeagent tests passed. The live kernel test has not run on this Windows host; execute it in the disposable guest CI before treating the criterion as passed. PR remains Draft.

NEXT_ACTION: run Network Intelligence Isolation CI on the new two-node fixture. Fix any real guest/test issues, then capture the successful two-node evidence. Do not claim two-node acceptance from cross-compilation or unit tests alone.

The first live guest execution (run 46073124864) reached the new two-node test and failed during fixture setup because a veth interface name exceeded Linux's 15-character limit. This was a test-fixture setup failure before any traffic or ownership assertion. Shortened all generated interface names; rerun in the disposable Linux guest is required.

The next isolated run (46073917634) passed interface creation and began sending actual traffic, but the client timed out waiting for the UDP reply. The two simulated nodes share the disposable host network namespace, so overlapping WireGuard AllowedIPs made the return route ambiguous. The fixture now adds per-destination source-policy routing tables so each test service reply returns through its own WireGuard interface. The run did not pass the ownership assertions; rerun is required.

2026-11-28 live two-node overlap verification on `f03aa841aa9be0ce5b2d028e2a898f552e17bfe5`: Network Intelligence Isolation job 140759867632 in run 46074788377 passed `TestNetworkIntelligenceRealWireGuardOverlappingAddressAcrossNodes` in 0.90s. The fixture used two independent Node Agent instances and encrypted WireGuard tunnels with the same client tunnel address (`10.99.99.2`) but distinct node IDs (701/702) and accounts (41/42). Both carried actual bidirectional TCP and UDP traffic. The test verified handshakes, per-node destination tuples, nonzero upload/download counters, and that each agent's tracker contained only its assigned node/account/interface. This closes the live-overlap test criterion for this fixture. It does not establish production multi-host capacity or cover every multi-node deployment topology. Other PR checks on this SHA were still running at inspection; PR remains Draft.

NEXT_ACTION: finish and verify all remaining CI jobs on this source. The other open acceptance gates remain application signature/UDP quality validation, GRE/MTU induced faults, audited optimization rollback, production-shaped forwarding benchmark, and full release rollback/update validation.

2026-11-28 UDP/signature validation: the Network Intelligence and Node Agent Go packages pass locally. Added a Node Agent snapshot integration test using an explicitly synthetic RFC 5737 UDP destination signature: the exact destination-prefix/protocol/port match is labeled `probable` with revision/evidence, a same-port destination outside the signed prefix remains `Unknown`, and UDP does not acquire TCP quality or fabricated UDP RTT/loss. This verifies signature loading-to-snapshot wiring and fail-closed classification only; it is not evidence of real game recognition. Valve's Steamworks SDR documentation describes relay/fake-IP behavior and does not publish an authoritative exclusive destination range suitable for this classifier, so the sample `162.254.199.170:27051` must remain unclassified absent a verified, current, application-exclusive signature source. UDP RTT/loss remains unavailable without protocol sequence/echo evidence; ordinary flow counters alone cannot validate it. Tests: `go test ./internal/app/networkintelligence -count=1`, focused detector/session tests, focused Node Agent signature/UDP snapshot tests, and `git diff --check` passed on Windows. Linux packet capture and real-game UDP validation remain open.

NEXT_ACTION: obtain an authoritative, versioned signature feed or a protocol-aware isolated game/SDR test source before labeling real destinations; add protocol-level UDP timing/loss only where sequence/response evidence is available. Continue induced GRE/MTU faults, audited optimization rollback, production-shaped forwarding benchmark, full staging/release rollback validation. Keep PR 147 Draft and do not access Production.

2026-11-28 isolated tunnel-fault fixture: added Linux-only `TestNetworkInfrastructureFaultInjectionInDisposableGuest`, gated on the explicit disposable-guest marker and root. It creates only its own namespace, veth and GRE devices; checks healthy GRE reachability and sampled interface MTU; induces a DF/MTU failure and recovery, verifies real IPv4 `FragCreates` counter growth and sampled interval rate after oversized non-DF probes, applies 100% `netem` loss and checks qdisc drop evidence/recovery, then injects/removes a fixture-only blackhole route and checks recovery. The test is included by the existing guest Node Agent test filter. Linux amd64 cross-compilation and local `TestNetworkInfrastructure*` tests passed; this Windows host cannot execute namespace/GRE kernel actions. Await isolated Linux CI execution before treating any induced-fault gate as passed. The fixture does not yet prove diagnostic engine classifications or GRE behavior across production topology.

Verification update: isolated Network Intelligence run `46076988527`, job `140766940327`, passed on `cfbf3df9bd9b43f707213847c456318d9ca829ef`. The guest log confirms `TestNetworkInfrastructureFaultInjectionInDisposableGuest` passed in 5.20s; the same job also passed real two-node overlapping-address WireGuard TCP/UDP, real WireGuard publication/reassignment, and infrastructure parsers. Thus the induced kernel fault/recovery fixture passed in the disposable Ubuntu guest. This does not prove automated diagnostic classification, production GRE topology, or production impact; no Production network was touched. Other PR checks were still running at inspection.

NEXT_ACTION: connect fault evidence to bounded, read-only diagnostic findings and validate on representative GRE topology; continue the outstanding optimization audit/rollback, production-shaped forwarding benchmark, staging/release rollback gates. Keep PR 147 Draft and do not access Production.

2026-11-28 production-shaped WireGuard benchmark harness: added opt-in `TestNetworkIntelligenceWireGuardForwardingResourceComparison` in a dedicated non-race Node Agent test binary, run only inside the marked 2-vCPU/2-GiB disposable guest. It creates a real encrypted WireGuard client-to-node-to-downstream UDP echo/forwarding path, warms and verifies the peer handshake, then alternates three monitoring-OFF and three monitoring-ON trials. Each trial sends 5,000 1-KiB sequence-tagged datagrams, verifies every echoed sequence (measured loss), and logs packet rate, Mbps, bytes, client/server/collector-process CPU, client/server max RSS, collector-process heap/RSS, flow attribution, capture/kernel drops and isolated interface drop deltas. The workflow retains a separate benchmark log artifact; existing loopback figures remain explicitly non-forwarding. Linux amd64 cross-compilation and the network-intelligence package tests pass locally. Actual Guest execution is pending CI and no forwarding benchmark result is claimed yet.

NEXT_ACTION: run and inspect the dedicated WireGuard forwarding benchmark artifact in the disposable guest. Fix only reproduced setup or measurement issues, then document all six raw trials and medians. Compare process and system limits carefully; this fixture is not production capacity validation. Keep PR 147 Draft and do not access Production.

2026-11-28 benchmark result on `1b975410221a38420d3db9491792043c159cc061`: Network Intelligence Isolation job `140777303538` in run `46080247862` succeeded on its marked disposable Ubuntu guest (kernel 5.15, guest RAM 1,958 MiB). The live encrypted WireGuard forwarding fixture passed all six 5,000-datagram trials and attributed the monitoring-on flow: all trials had 0/5,000 echo loss, capture kernel drops and fixture NIC RX/TX drop deltas were zero, and the collector observed 10,000 packets for the one bidirectional flow per monitoring-on trial. Median OFF was 72,887 WireGuard packets/s and 597.09 Mbps; median ON was 39,977 packets/s and 327.49 Mbps, a measured throughput decrease of 45.15%. Median Node Agent process CPU rose from 1.236 ms to 50.521 ms per 5,000-echo trial; median Go heap after the trial was about 0.845 MB OFF versus 2.464 MB ON. Guest available RAM during the trials was about 1.62-1.66 GiB. The aggregate guest CPU percentage readings were noisy and are not used as a comparative claim. This is real encrypted forwarding in an isolated fixture, not a production node or game workload. The zero-loss result does not offset the large throughput regression: Stage 13 performance acceptance is NOT PASSED. Investigate and reduce capture/collector overhead, then rerun under identical guest conditions with retained raw evidence before claiming performance acceptance. PR remains Draft; no Production changes.

NEXT_ACTION: diagnose the reproduced ~45% throughput reduction with Network Intelligence capture enabled. Profile packet capture/collector processing and fixture CPU contention; avoid changing the primary forwarding path. Add a reasonable measured acceptance bound only if already specified by project policy, otherwise report the measured regression without redefining acceptance. Rerun the same 2-vCPU/2-GiB OFF/ON WireGuard benchmark after any fix. Continue unrelated open gates for real game/UDP signature evidence, optimization audit/rollback and full staging/release rollback validation. Keep PR 147 Draft.

2026-11-28 Stage 10 code review: Network Intelligence currently exposes read-only presence, node metrics/diagnostics, and history routes. The node proto/service has no network-optimization mutation or rollback RPC, and the Node Agent has no per-user MSS/network-policy apply path. The existing generic `recent_actions` audit/rollback infrastructure is not connected to Network Intelligence. Therefore there is no Network Intelligence optimization operation that can be practically applied or rolled back yet; Stage 10 remains Pending. On this Windows host `CGO_ENABLED=0`, so `recent_actions_test.go` (build-tagged `cgo`) is excluded; the attempted filtered API command reported `[no tests to run]` and is not counted as a test pass. No operating rules, firewall, TC, routes, or production services were changed.

NEXT_ACTION: implement an additive, fail-closed, feature-flagged admin operation end-to-end: resolve the selected user's current authoritative WireGuard peer/session on the node; scope any supported TCP MSS rule only to that peer and owned interface; reject Xray/unsupported peers and rule conflicts; expose preview/apply/reset via an additive mTLS RPC and full-access API; persist exact before/after state in the existing audit history; and make rollback conditional on the rule still matching the applied state. Prove apply, traffic effect, audit entry, reset and rollback in the marked disposable Linux namespace fixture, then run the cgo audit/API tests in Linux CI and verify older Node Agents fail closed. Keep all flags off by default and PR #147 Draft.

2026-11-28 implementation update: added an opt-in admin-only per-user WireGuard TCP MSS operation through an additive Node Runtime gRPC method. Both Network Intelligence and Optimization flags must be enabled to apply; rollback/list remain available for cleanup. The node resolves only its authenticated active account/session/peer/interface bindings, refuses ambiguity and MTU-incompatible MSS, checks existing mangle rules, records a private exact-rule ledger, and supports conditional/idempotent rollback plus reset before WireGuard ownership changes. The panel exposes active users, apply, status and rollback; API mutations use the existing recent-actions audit trail. Added an isolated Linux kernel test that captures the actual SYN MSS for the bound source, checks an unbound control source, unbinds and restarts before rollback, and verifies conflict refusal. Added an idempotent SQLite audit rollback test to the disposable Linux guest CI script. Windows validation: focused Go packages passed; dashboard service test, targeted Biome lint and production dashboard build passed; Linux amd64 Node Agent test-binary cross-compilation and `git diff --check` passed. The build retains existing CSS/chunk warnings. This Stage remains Pending until the disposable Linux kernel apply/traffic/rollback test and CGO audit test pass in CI; no Production network/configuration changed.

NEXT_ACTION: diagnose the measured WireGuard forwarding throughput regression under capture, then complete the outstanding application-signature/UDP, full-stack staging and release gates. Keep PR 147 Draft; do not enable flags or touch Production.

CI result on `9ec36a10496bbdb8cd73467a7d668c79b1274f23`: the isolated Linux job executed the kernel optimization fixture and exposed a stale-generation error when the test attempted to rebind after an explicit unbind; fixed by advancing the authenticated binding generation and timestamp for the conflict-preflight assertion. On the next guest attempt (`4363769548c79718320d1816c64deba6a7521a61`), the kernel Optimization test passed end-to-end: authoritative binding, 1340 MSS observed in a real TCP SYN, unbound control address unchanged, explicit rollback after unbind, restart-idempotent rollback, and terminal-rule conflict refusal. The two-node overlapping-IP and GRE/MTU fault fixtures passed too. The live dashboard returned a valid HTTP 200 history payload but did not render it. Inspection found the two sibling panels used the same React key (`node`); namespaced keys were added so their state reconciliation cannot collide. The mocked E2E now awaits/verifies responses; the live browser logs selected account value/options and page text on failure. The CGO audit test was placed after the failing Node Agent command, so it did not run; moved it earlier so the next guest run executes it independently. No Production change.

2026-11-28 Stage 10 verified complete on PR head `109d051eeeca98282b3ac14782d2ba61817a96ba` (implementation `9ec36a10`, UI Apply/Rollback E2E `61a30d16`, legacy-agent compatibility test `109d051e`). Isolated Linux CI run `46118207923` / job `140896653500` passed `TestNetworkIntelligenceOptimizationApplyRollbackInDisposableGuest`: the active authenticated peer's real TCP SYN carried MSS 1340; a second unbound address retained its default MSS; rollback after peer unbind removed only the recorded rule; retry after Agent restart remained idempotent; conflicting terminal mangle rules were refused. The same run passed `TestNetworkOptimizationAuditRollbackIsIdempotent` under CGO/SQLite. Dashboard-browser job `140896653705` passed all 8 Playwright tests, including full-access admin selection, confirmation and Apply/Rollback interaction through a deterministic API fixture; the authenticated durable-history browser check also passed. Dashboard Go suite `140896653419` passed, including `internal/app/nodecontroller` with the new mTLS compatibility test proving a legacy Runtime service without the additive method returns `UNIMPLEMENTED` and does not apply an operation. Database matrix on this head passed SQLite, MySQL and MariaDB. Both flags remain off by default; no Production setting, route, firewall, TC rule, or service was changed. The same isolated guest's independent forwarding benchmark still shows a separate Stage 13 release blocker: 0/5,000 echo loss in all six trials, but median throughput fell from 463.59 Mbps with capture off to 297.25 Mbps with capture on (-35.88%); median collector CPU rose from 1.37 ms to 54.83 ms per trial. Do not treat Stage 10 completion as overall release readiness.

2026-11-28 performance investigation: retained CPU profile from isolated run `46122235460` / artifact `15254595495` on `78fcf563` shows 1.17 s sampled CPU over 14.68 s: `unix.Recvmsg` accounts for 64.96% cumulative samples, `SessionCapture.Consume` 19.66%, and `Tracker.Observe` 8.55%. This establishes receive/syscall overhead as the primary measured target in the UDP fixture, not a proven production bottleneck. The workload and profile generation passed; the CI profile-summary step failed writing into the root-owned evidence directory. Pending batch fixes write summaries to runner-owned temporary files and replace per-packet receive calls with bounded 8-datagram `recvmmsg(MSG_WAITFORONE)` reads (512 KiB temporary packet buffers per capture, cleared after processing/on exit). The syscall waits only for the first packet and drains queued packets without waiting to fill a batch. Packet-budget, ownership, decode and rejection checks are preserved. Kernel correctness, race checks, ABI compatibility and unchanged OFF/ON benchmark must pass before accepting the change or claiming the throughput regression fixed.

NEXT_ACTION: validate the receive-batch change in the disposable Linux guest, inspect the unchanged six-trial WireGuard benchmark and CPU profiles, fix reproduced failures, and keep Stage 13 unaccepted until performance evidence warrants acceptance. Keep PR Draft and all Production flags off.

2026-11-28 receive batching verified on `78378f558cee6889c10f9ef153cc0685a23c71d9`: Network Intelligence isolated run `46122976569`, job `140911289174`, passed the Linux batch-drain/clear/reuse test, real capture, WireGuard/MTLS publication, overlap, optimization, audit, fault tests, six-trial forwarding benchmark and profile summary. Median OFF/ON throughput was 504.84/408.71 Mbps (-19.04%); all six trials had 0/5,000 echo loss, all three ON trials observed 10,000 packets, and capture/kernel/interface drops were zero. Median agent CPU OFF/ON was 1.509/50.335 ms; ON post-trial heap approximately 1.41 MB. This is an independent CI guest run and cannot establish the full change from the earlier -35.88% as attributable to batching alone. The separate 30-trial CPU profile still places 62.4% cumulative CPU in receive/syscall (1.25 s total samples in 14.93 s), versus 21.6% in SessionCapture.Consume. Stage 13 remains unaccepted: batching is correct but does not eliminate substantial forwarding overhead. Local module tests passed; Linux test binaries compiled for amd64, 386, arm64, arm and s390x. No Production actions.

NEXT SESSION CONTINUATION: current receive batch is correct but the performance gate remains open. Investigate a bounded Linux PACKET_RX_RING/TPACKET approach to remove receive syscalls without busy-spinning or adding batching delay; preserve kernel-drop evidence, packet privacy, ownership barriers, TCP timing limitations and capture failure isolation. Validate kernel ABI/bounds/cleanup/race tests and rerun the unchanged six OFF/ON WireGuard trials plus profiling. Do not claim Stage 13 complete based on green correctness CI. Existing untracked native-session-outbox directory is unrelated and must remain untouched.

2026-11-28 next performance iteration: replace batched receive on the capture path with a bounded TPACKET_V2 receive ring. V2 delivers individual frames without a block-retirement delay; empty rings sleep in poll with a 200 ms cancellation bound. Default mapped kernel memory is 1 MiB per active capture (8 x 128 KiB frames, allowing complete maximum-size IP packets); explicit receive-buffer requests map at least two frames and stay below the existing 4 MiB setting limit. The parser validates native-endian header bounds, full snapshot length, family and interface before decoding. Borrowed bytes are cleared before atomic ownership return; metadata alone escapes the ring. Setup failure fails only observation, and unmap/socket close release resources. Unit fixtures cover bounds, copy independence, clearing and cursor wrap; the existing real capture, cancellation, budget, ownership, TCP quality and WireGuard fixtures must execute in Linux CI before accepting this iteration. Stage 13 remains open pending unchanged OFF/ON benchmark and profiler evidence. No Production actions.

2026-11-28 ring iteration not accepted: run `46124047655` / job `140914554257` passed correctness but median OFF/ON throughput was 326.35/216.57 Mbps (-33.64%); echo loss remained zero, while capture drops were 274/15/80 in the three ON trials. CPU profile attributed 80.41% to Poll. Investigation identified startup ordering that permits classic socket receive-queue packets before RX_RING is installed, which can keep Poll readable after ring frames drain. The follow-up opens the socket with protocol zero and binds/enables reception only after the ring is mapped, so classic queued packets cannot precede ring activation. Added an isolated idle-interface test asserting cancellation and bounded poll wake-ups, plus an additive PollCalls collector counter. Must rerun real traffic, idle/race tests and the unchanged benchmark; this is not yet evidence that the performance problem is fixed.

2026-11-28 V2 ring validation on `7e3681a7`: idle non-spinning test passed but the unchanged forwarding benchmark remained unacceptable (-30.32%, 461.75/321.77 Mbps median OFF/ON), with capture-only drops of 465/1002/66; all echo datagrams still arrived. Follow-up replaces fixed huge per-packet V2 frames with TPACKET_V3 variable records in bounded 256 KiB blocks (default four blocks/1 MiB). A 1 ms block retirement reduces observation wakeups; per-packet software timestamps supplied by the kernel, not block delivery time, feed ACK RTT and jitter. This changes telemetry delivery timing only. Tests now assert timestamp preservation across two records, block ownership/clear/wrap, invalid block/stride/record bounds, and idle waiting. V3 kernel packet/drop statistics use the matching V3 API. No benchmark assertion or workload was weakened. Pending Linux traffic/profile result; Stage 13 remains unaccepted.

2026-11-28 V3 validation on `39562863`: run `46126042939`, job `140920758056`, passed idle/ring bounds/ownership/timestamp tests and the real WireGuard scenarios. Median OFF/ON 544.19/485.71 Mbps (-10.75%); collector CPU 1.296/10.554 ms; all echo loss and kernel/NIC drops zero. CPU profile now totals 270 ms over 14.03 s versus 1.94 s for V2; syscall work is no longer dominant. Flow counters omitted 4/4/12 received packets because kernel timestamps may be reordered across observation directions. Follow-up preserves cumulative counters for same-lease reordered packets while clearing uncertain TCP timing and retaining the monotonic observation watermark; pre-lease packets remain rejected. Added deterministic tests for these cases. Internal block-end publication now publishes each dirty flow cumulatively once per block, reducing global map/lock churn without sampling or altering accounting. Added tests for exact counter preservation, duplicate flush and revoked-owner rejection; local full module suite passes. Must inspect the next unchanged forwarding/CPU/race result before performance acceptance.

2026-11-28 block-publication validation on `2604f82d`: run `46127101433` / job `140924014567` passed strengthened exact-publication assertions: all three ON trials captured/published exactly 10,000 packets with zero capture drops; all six trials had zero echo loss and NIC drop deltas. Median OFF/ON was 573.54/509.59 Mbps (-11.15%); collector CPU fell to 7.738 ms ON versus 1.398 ms OFF. Thus timestamp/counter correctness is verified but the performance gate is still open. Next correction limits socket-local copies to 128 header bytes using classic BPF RET, while independently trusting only the kernel's original wire-length field for payload length/counter validation. No packet sampling or primary-path filter is introduced. Header parsing retains rejection of fragments, extension headers, malformed/truncated transport headers and invalid wire lengths; complete DecodePacket callers retain their original strict full-packet contract. New local tests compare full versus clipped IPv4/IPv6 TCP/UDP metadata and maximum IPv4/TCP options, and reject insufficient snapshots/wire lengths. Await the same exact-count forwarding/CPU/race fixture before acceptance.

2026-11-28 header-only validation on `d73c0751`: run `46128043875` / job `140926904976` passed full kernel/race capture and exact publication. Median OFF/ON 554.35/508.38 Mbps (-8.29%); agent CPU 1.678/6.902 ms; all trials had zero echo loss, and all three ON trials published/captured exactly 10,000 packets with zero kernel/NIC drops. Next tuning increases block retirement from 1 to 32 ms, well below the 2-5 s live UI interval: this delays telemetry delivery only, not packet forwarding, and ACK timing continues to use original per-packet kernel timestamps. It reduces collector wakeups on low/medium packet rates without discarding observations. The unchanged workload, strict packet counts, CPU/RSS and gap metrics must be checked again; no acceptance threshold has been relaxed or invented. Performance gate remains open until results justify acceptance.

2026-11-28 32 ms telemetry-retirement validation on `742da35e`: run `46128913299` / job `140929562237` passed the real traffic suite and exact 10,000-packet publication in all three ON trials; echo loss and kernel/NIC drops were zero. Median OFF/ON throughput 464.48/435.47 Mbps (-6.25%), agent CPU 1.281/8.301 ms; post-trial ON heap approximately 0.89 MB and RSS approximately 21-23 MB, plus the bounded 1 MiB kernel ring. This is measured overhead, not a zero-impact claim. Next removes repeated wall-clock reads within an already-owned immutable kernel block and defers TCP percentile/summary allocations to block publication. Every TCP sequence/ACK still feeds the estimator at its original kernel timestamp. An internal timed-consume hook is available only to the capture implementation; public Consume retains fresh-clock validation. A new deterministic test verifies identical batched versus per-packet RTT summaries, counters and retransmissions; the full local networkintelligence suite passes. Pending final Linux benchmark and CI; Stage 13 and PR release gates are not declared complete from this fixture alone.
