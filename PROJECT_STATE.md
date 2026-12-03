# Anti-Mage Network Intelligence project state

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
d5752d73 CPU source: Isolation47000948722 succeeds, actual procfs test2 cores/
1.101447s passes1.10s (not skipped), parser test passes. Other source workflows
47000948415/47000948314/47000948700/47000948726/47000941197 require inspection.
New local idle-ACK fix reproduces expired61s40ms timing in actual node snapshot,
then clears timing per leg while preserving counters/source/history. Full
node/controller/API regressions pass28.757/47.033/28.203s; source review clean.
NEXT_ACTION after this batch is committed/pushed: validate actual new-head CI,
then complete timing percentile/timestamp UI and remaining load/staging/
application/infrastructure/diagnostic/release gates. Keep Draft; no Merge or
Production claim. Latest roadmap entry is authoritative.

a6023649 pushed; actual automatic isolation46996628171 and three-engine DB
46996628167/46996623511 pass. New account browser20.42s and actual old-binary
compatibility9.49s confirmed in downloaded logs. Remaining workflows
46996628116/46996628069/46996628146 need inspection. Local per-core CPU interval
sampler/UI added with no new worker or packet operation:128-core cap, proper
tick deltas, no guest double counting, N/A on invalid intervals, no raw tick
rates and no cached future samples. Local node suite26.138s, TS/lint,10 browser
cases26.2s, Linux cross-build and source review pass. Actual Linux procfs test
still pending CI. Final production build succeeds and compiled helper plus both
locale hashes match source. An older in-flight build was rejected/rebuilt when
its fallback help differed. NEXT_ACTION after CPU batch is committed/pushed:
inspect actual new-head CI and continue remaining gates.
No Ready/Merge/Production claim; latest roadmap entry is authoritative.

28206142 five explicit workflows pass; additional automatic PR Build46948681043
is still running, so the complete check rollup is not declared green. Panel artifact download
timed out (build hash only); node artifact download/hash verified. No Merge or
Production operations. New local account-flow selection fixes the global250-row
cap hiding another account: additive field3, mTLS/API/UI, legacy post-filter and
partial-coverage warning.302-flow test, real mTLS, full Go node/controller/API,
127 frontend tests/TypeScript/lint/build and Linux cross-build pass. Final
socket→agent→mTLS→API→browser account-button42/43/99 selection passes18.53s.
Buf breaking passes. NEXT_ACTION after this batch is committed/pushed: inspect
actual PR head/all CI, verify baseline-node field3/race/WireGuard/browser;
continue remaining acceptance and keep Draft. Latest roadmap entry authoritative.

Exact pushed candidate2820614242eb56402387995ef64f54ea13537349. Installer job
46946877148 passes; main race still running. All three DB engines46947124472,
actual WG/systemd/browser isolation46947115761 and Binary Build46947132524 pass.
Native46947106342 only combined lifecycle still pending; native-race passed.
Node artifact downloaded and SHA verified35ecef8b1a0336341c8a193408816eece764ab71b9add62669868e1f9368228f.
Panel artifact local hash verification pending; expected hash in MASTER_ROADMAP.
Latest continuation notes are local pending actual CI outcomes; no candidate
source change just to log progress. NEXT_ACTION: finish those two workflows,
panel download/hash, then remaining full load/staging/application/infrastructure/
release acceptance. Keep PR Draft/no Merge/no Production; preserve outbox files.

Verified03575862: actual systemd on/off/on recovery4.47s and full isolation
46944684301 success; all DB engines46944993608 success; full local cmd/internal
Regression passes. PR Build46944973890/Native46944985815/Binary46945000755 pending.
Current follow-up preserves private rollback copies on failed file restoration
and refuses to start the un-restored release. Red→green in both installers;
all12 scenarios pass. Installer CI runs early with the main build depending on
it. NEXT_ACTION: review/push this batch, inspect Linux installer checks and all
new-head CI; continue remaining load/staging/application/infrastructure/release
acceptance. No Ready/Merge/Production claim.

Newest local staging fixture runs the actual agent under unique transient
systemd units in the explicitly marked Linux guest, with loopback mTLS and
on/off/on service restarts. Linux cross-build/shell syntax pass; actual runtime
is pending. Distinct Node.js/browser and Go-agent binaries prevent ambiguity.
No live WireGuard continuity/system rollback claim from this fixture alone.
Pushed b9666ea1 workflows46943837197/46943842957/46943848907/46943854309/
46943860445 need inspection. NEXT_ACTION: review/push and run actual systemd
fixture; continue remaining load/staging/release gates. PR remains Draft.

Latest follow-up: actual node update dispatcher rollback guard fixed for
both installer variants; set-e previously bypassed restore on start failure.
Ten private-file scenarios pass; no actual service-manager coverage claimed.
Prerequisite refresh now precedes binary replacement. Existing shell installer
test remains locally blocked by missing jq, mandatory in CI. On pushed4f2f059b,
all three DB engines46942634763 pass including100000-row concurrent UDP reads;
native Xray passes with registry retries. Other workflows46942613149,
46942620676,46942628012,46942641457 require final inspection. NEXT_ACTION:
review/push current rollback batch and verify full new-head CI, then continue
remaining actual staging/load/release criteria. Keep Draft; no Production.

Latest verified pushed SHA:f94b92c487a9725567bacfd5eeffdcb167631031.
WireGuard/browser isolation46939401750, all binary builds46939401759 and all
three database engines46939401762/46939660694 passed. Current PR Build and Xray
failed on identical pinned-image registry EOF before executing their tests.
Follow-up retains digest and adds bounded pulls with four passing shell tests.
Combined quota lifecycle on previous6847a0d9 now passed143655824514.
New100000-row UDP history concurrent-read regression verifies full order/scope,
ties/cutoff and one-leg behavior. Indexed per-leg SQL bounds merge work to1000
rows; local32-read timing2.194s before/34.291ms after. Three-engine execution
still required. NEXT_ACTION: validate/review/push current batch and verify all
new-head CI including actual external SQL; continue open Stage0–15 acceptance.
No Ready/Merge/Production claim; roadmap's newest entry is authoritative.

Latest local work: observed flow and account/node transfer rates, opaque lease-
scoped flow identity and monotonic sample clock. Safe reset/old-node/missing/
stale behavior is N/A; totals deduplicate and mark partial coverage. Go identity,
full node/collector suites and127 frontend tests pass. Actual final monotonic
flow/account browser validation passes17.875s; updated dashboard production build
and Linux amd64 cross-build pass. No added worker/RPC or accounting/TC change.
Final review/push follows; Linux final-head verification remains. Remote6847a0d9 has successful database run
46934245720; PR-triggered workflows did not appear. Manual Native46935467541 is
running on that exact SHA. PR Build gets a safe manual trigger (push:false).
NEXT_ACTION: finish build/browser/review/push rates batch, dispatch missing
final-head CI explicitly, inspect quota fix and continue remaining Stage0–15
acceptance. No Ready/Merge/Production operations.

Authoritative latest evidence: fb78e118 passes PR Build/race, Binary Build,
SQLite/MySQL/MariaDB and Network Intelligence46904413671. Capture21/21 passes;
actual sustained WireGuard history test passed41.27s, all three ON runs retained
a measured UDP row with zero loss/capture/NIC drops, medianCPU81.269ms/~6s,
RSS22.34–23.67MB. Unpaced throughput in same run -13.120%; not a zero-impact claim.
Native46904413793 alone failed OpenVPN quota fixture: delivered22.8MB vs111.7MB
remaining raw quota, usage181.7MB below268.4MB limit. Test never reached quota.
Local producer fix uses paced8Mbps Python writes under unchanged12Mbps fixture
link; every quota/deadline/overshoot/admission assertion stays unchanged. Three
real loopback tests pass; actual OpenVPN CI execution pending. Production
accounting and TC untouched. NEXT_ACTION: review/test/push fixture fix and verify
all latest-head CI; continue remaining load/staging/release gates. Keep Draft.
OpenVPN/quota tests passed with authorized loopback; restricted execution had
false socket-denial failures, preserved as failed attempts. Compatible router
patch7.18.7 passes all121 frontend tests, production build and actual browser.
Runtime audit10→8 findings/high5→3; zero runtime critical. Baseline advisories
remain; no major upgrades or clean-audit claim. CI evidence excludes fixture
private keys/PEM files. No Production or Merge action performed.

Newest continuation: e33e6a05's guest run 46900964034 failed in the existing
100ms loopback TCP dial before the new history-load fixture ran; browser passed.
Local test now waits for actual capture-ready after ring/bind and CI repeats it
20 times. Original deadlines/assertions unchanged; runtime verification pending.
Existing node CPU/core metrics are independently wired through the same mTLS
response into the dashboard; real local mTLS/browser and production build pass.
No additional metrics worker/RPC. CPU is aggregate reported data, not per-core
steal/SoftIRQ or a root-cause claim. 200bc9d2 Linux timestamp/rotation regressions
passed; unchanged forwarding OFF/ON 562.797/543.413 Mbps (-3.444%), CPU
1.481/5.424ms, loss delta0. Its old PR Build/native runs were cancelled after
new source, never counted as green final-head checks.
NEXT_ACTION: review/push readiness/CPU batch, inspect 20x capture test and new
sustained load fixture on Linux; then all final CI and remaining SQL/TCP load,
full service/tunnel recovery and Stage 0–15 release gates. PR stays Draft.

Independent follow-up: separate paced encrypted-WireGuard/STUN OFF/ON test now
crosses the real five-second history timer, asserts retained timing after join
without live input and preserves all old unpaced loss/count/deadline assertions.
Local Linux amd64 compile and Python syntax/datagram layout pass; actual Linux
run pending. This is node sampling load, not SQL/peak-throughput acceptance.
Old PR Build/native runs for 41adf2e6 and 63749c55 were cancelled, never counted
successful, to free CI capacity. NEXT_ACTION: execute the new guest fixture,
inspect final-head CI and fix real failures; panel SQL/TCP multi-user load and
full Linux service/tunnel recovery plus release gates remain.

Most recent: fair publication pushed as 63749c55; its CI is pending inspection.
Local red→green TCP regression additionally proves that packet activity alone
must not refresh an old ACK RTT/jitter. Correction preserves counter-only
retransmission deltas while returning unavailable timing without a fresh ACK
measurement newer than the previous account sample. Full Node Agent suite
passes. NEXT_ACTION: review/push that correction, inspect final CI, then sustained
combined history/forwarding load, representative Linux service/tunnel recovery
and outstanding Stage 0–15 release gates. No Ready/Merge/Production operations.

Latest delivery/evidence: pushed 41adf2e6; SQLite/MySQL/MariaDB matrix
46894705629 and Binary Build passed. Native database log review confirms UDP
history survived real full restore and post-SQL failure automatic rollback.
Dev base unchanged c1a35e44, behind=0. PR description refreshed, still Draft.
Linux run 46894705477 passed both guest/browser jobs; logs confirm new history
sampler flags/join, UDP persistence/automatic alerts and backup/binary recovery.
Sampler at 4096 flows: 4.082ms/op, 1336371 B/op on 2-vCPU/2-GiB. Forwarding
OFF/ON median 345.637/316.111 Mbps (-8.542%); CPU 1.698/9.834ms, zero loss/drop
delta, exact10000 packets. Green test does not close performance acceptance;
repeatability and combined history/forwarding load remain to verify.
Follow-up found/fixed repeated first-128 publication starvation: independent
background collection no longer consumes publication, and TCP/UDP responses
rotate within the same cap. Both 200-account tests pass locally including
interleaved background samples; Linux/final-head validation remains required.
NEXT_ACTION: test/review/push this follow-up; inspect ongoing and final-head CI,
then remaining staging/resource/release gates. No Ready/Merge/Production action.

2026-12-02 latest: durable UDP history and automatic evidence alerts are now
implemented locally (migration 96), separately from TCP ACK history. Real local
node/mTLS/API/SQLite/browser integration passes, including visible automatic
alerts; four-process backup/restart and actual old-binary rollback preserve UDP,
TCP and accounting. All affected Go package suites pass locally; latest
migration suite passes with schema-95 metadata-loss upgrade regression.
Dashboard builds; 121 frontend tests pass sequentially after one parallel
Router.session timeout. No assertion/timeout was weakened. Windows sampler
microbenchmark: 0.421/1.050/3.900 ms for 8/128/4096 flows per sample; not a Linux
forwarding result. Linux-only guest-owner test fails on Windows os.killpg and
must run in CI. Native MySQL/MariaDB recovery coverage includes new UDP rows but
has not executed on this code yet. Defaults remain off; no Production actions.
NEXT_ACTION: review/commit/push this batch, inspect new database/race/browser/
benchmark CI, fix failures and reconcile remaining Stage 0–15 release gates.
User has no game-client test environment; do not claim that criterion passed.
PR remains Draft; merge authorization remains conditional on actual completion.

2026-12-02 update: actual native history backup/restore and failed-file automatic
rollback passed on MySQL and MariaDB (run 46866283251); SQLite matrix passed too.
Found/fixed a separate history bug with a red→green regression: UDP could advance
the TCP-only aggregate timestamp and refresh old RTT. Non-TCP flows now cannot
advance TCP history membership/time; UDP-only users create no TCP-labelled rows.
Targeted Node History/UDP tests pass. No schema/accounting/default flag changes.
NEXT_ACTION: verify final-head CI, then remaining product/release gates. No
Merge or Production action; actual UDP transaction history remains a gap.

2026-12-02: confirmed every workflow green on dc0a15e0, including actual Linux
process, binary, backup and browser recovery in run 46167232041. PR still Draft
and no Merge/Production operation. Added the next release-validation gate:
native quality-history full backup/restore and failed-file automatic rollback
on both disposable MySQL/MariaDB services, with scope/accounting/config checks.
Await real database execution; do not call compile/skip a successful SQL test.
NEXT_ACTION: inspect those jobs and complete remaining acceptance gaps.

Latest delivery authorization (2026-11-28): user requested all accumulated local
Network Intelligence changes be committed/pushed to the existing feature branch
and PR 147. Earlier local-only holds below are historical. New-head CI and the
remaining Linux/full-staging/release gates still require validation; no release
readiness or merge claim. Existing unrelated native-session-outbox and ignored
binary/source test artifacts are excluded. No Production action authorized.

Newest local item 4 evidence (2026-11-28): actual node subprocess disconnect,
RPC deadline, reconnect, peer/account reassignment, changed IP and empty restart
passed. Real browser/API recovery also passed: 503 clears stale rows, reconnect
restores fresh flows, replacement account stays separate, no browser errors.
Actual current/baseline/current binary rollback passed for both panel and node.
Baseline is archived HEAD 1c1dd80f; test artifact checksums are documented.
Full backup/restore across four fresh panel processes preserved config flags,
accounting and scoped durable history. API/agent regressions, backup rollback/
crash-recovery tests and vet passed; Linux API/agent tests cross-compiled.
No commit/push, Production action, host network change or service-manager change.
NEXT_ACTION: retain local work; await delivery approval and a disposable Linux
runtime for kernel WireGuard, real tunnel recovery, service rollback and full
multi-node staging. Local results do not complete Stage 14/release acceptance.
See docs/network-intelligence-local-recovery.md and newest MASTER_ROADMAP entry.

Newest local item 3 update (2026-11-28): actual local sockets→SessionCapture test
adapter→real Node Agent→mTLS→authenticated API→built dashboard passed. Four flows,
two users, three sessions and a shared UDP destination stayed separate. Delayed
UDP mean 300.41645 ms/variation 99.6395 ms; only that session raised the two
matching observation findings. Diagnostics now consumes validated UDP quality
and includes interface/source/protocol; panel finding keys distinguish sessions.
Unknown UDP/unobserved TCP ACK timing stay unavailable. Real anonymous and
restricted-admin requests returned 401/403; no API/Node response mocks.
Module/agent/API regressions, vet, build, service test, lint (2 existing warnings)
and 9 UI tests passed. This is application-socket integration, not raw Linux,
WireGuard/TCP ACK capture or GRE fault E2E. Docker Linux runtime is unavailable.
NEXT_ACTION: retain changes without commit/push; use a disposable Linux runtime
for remaining kernel/WireGuard/fault-to-dashboard acceptance when available.
No Production action or release-complete claim. See newest MASTER_ROADMAP entry
and docs/network-intelligence-local-panel-validation.md.

Latest local-only update (2026-11-28): application/UDP evidence work is prepared
without commit/push, CI inspection or Production action, as explicitly requested.
Paired STUN, direct GNS and Discord discovery expose transaction RTT/variation;
Source query full AppID supports versioned CS2/Dota 2 server-query labels with
no invented query RTT. Unknown traffic stays Unknown; UDP loss is null/N/A.
Metadata reaches Node Agent snapshots and the existing dashboard, with evidence,
method, samples and limitations. No network setting, worker or migration added.
Local full module and focused agent tests, actual loopback exchange, build,
service test, lint (two existing warnings), 9/9 UI scenarios and bounded fuzz
passed. Linux amd64/arm64 tests compiled. Race remains blocked by absent CGO/C
compiler; raw Linux capture, real-client and forwarding benchmarks for this
change remain pending. Stage 4/5 release acceptance is not declared complete.
NEXT_ACTION: preserve uncommitted local work and wait for explicit push approval;
then execute isolated Linux/raw UDP, race and real-client/forwarding validation.
Do not inspect CI or push automatically. Details: MASTER_ROADMAP.md latest
local-only section and docs/network-intelligence-udp-evidence.md. Older entries
below are historical and do not supersede this delivery boundary.

PR #147 remains Draft. Durable history starts only when both Network Intelligence flags are enabled. The writer polls at most four eligible nodes per tick and selects at most eight users per node in user-ID rotation. A separate worker prunes at startup and hourly. Per-node cursors are volatile and restart from the beginning. Timestamp keys make repeat writes idempotent.

Local tests passed for the collector loop against SQLite with a simulated node transport, API, config, the 100000-row boundary with concurrent requests to one repository, startup retention without traffic, and restart ordering. The worker transport fixture does not exercise a live Node Agent connection. Multiple panel writers are outside the tested storage contract.

CI run 45982003811 passed the isolated WireGuard VM. Database run 45982997192 passed all three jobs at e850e185. MySQL and MariaDB ran the migration 95 table/index and transactional insert/read/rollback checks. SQLite ran the worker, API and repository tests under the race detector. The later startup-retention and restart-ordering tests passed locally at 47ce4442. Their follow-up database run 45983224308 was queued when checked.

NEXT_ACTION is to verify the final-head database matrix, run a full worker-to-node staging test and measure persistence load at the configured bounds.

The dashboard renders measured MTU and counter rates, and the roadmap defines evidence gates for every stage. Dedicated gRPC requests opt into Network Intelligence metadata. The targeted API/node tests and the in-memory gRPC transport regression passed. Five browser scenarios passed with API fixtures. Latest full CI was pending at inspection.

Interface operational state is now carried through the existing node telemetry and rendered in the panel. Real Linux kernel sampling passed under race detection. The browser UI was tested with intercepted responses. PR 147 was confirmed Draft. Full CI, tunnel and UDP quality, staging and release rollback remain unverified.

The production panel controller read Network Intelligence metrics from a real Node Agent gRPC handler over loopback mTLS after applying SQLite migrations. Both enabled and disabled agents were exercised. This verifies the authenticated transport and no-data compatibility path. Full staging with live flow persistence and browser rendering remains open.

Linux race validation now covers real encrypted WireGuard traffic through gRPC serialization and peer reassignment. This fixture uses an in-memory gRPC channel. The separate controller test covers mTLS. NEXT_ACTION is to exercise live flow persistence and browser rendering in one isolated staging run.

The remote dev ref was verified as c1a35e44. One-click diagnostics now report node-scoped infrastructure evidence. The six-case Playwright suite passed locally against intercepted API responses and is wired into PR CI. PR 147 remains Draft pending the full release gates.

Measured node memory used and total are exposed only when valid counters exist. Tested over real Node Agent mTLS and in the dashboard browser fixture. PR remains Draft.

Removed the per-observation full expiry scan. Targeted tests passed and Windows tracker cost at 4096 resident flows decreased from 90.3 us to 290 ns per update. The forwarding benchmark and full-stack gate remain open. See the final NEXT_ACTION in MASTER_ROADMAP.md.

Real encrypted WireGuard reassignment telemetry passed over loopback mTLS with Linux race detection. Panel worker restart and live browser verification remain open.

Live WireGuard flow ownership now passes through the production Node Controller over mTLS using migrated SQLite. Linux race validation passed. Durable worker, panel restart and browser remain open.

The history integration suite now validates duplicate suppression and durable reads after reopening SQLite over the production collector and mTLS controller path with a test snapshot. Linux Race and Windows loopback passed. The combined live WireGuard-to-browser path remains open.

The isolated Linux WireGuard race fixture verified live capture through mTLS, the production collector and reopened SQLite. Browser validation with real admin authentication remains outstanding.

The history transport integration now exercises panel startup after database reopen, real administrator session login and the protected history HTTP route. A combined real-traffic browser run is still required.

The built dashboard passed a real authenticated Playwright history read on loopback with a controlled mTLS fixture. The combined browser run with live WireGuard traffic remains open.

The history integration test uses a temporary certificate directory. The SQLite history worker and storage race selection passed as unprivileged Linux, and the authenticated Chrome history scenario passed.

The migration matrix passed all three engines on c164e01c. The expanded same-matrix repository test passed locally on migrated SQLite. Await expanded MySQL and MariaDB results.

Expanded matrix observation on 43809939: MySQL passed, SQLite failed, and MariaDB was running. An absolute workspace SQLite URL correction is in the worktree. CI failure logs and publication remained pending when automatic approval review hit its usage limit.
Expanded MySQL and MariaDB jobs passed on 43809939. GitHub reproduced the SQLite missing-table error.

Corrected expanded database CI passed SQLite, MySQL 8.4 and MariaDB 10.6 on 1ac0ee2e (run 46029983562). The local WireGuard-to-browser handoff is implemented and awaits an isolated Linux run. The controlled Chrome path passed after refactoring.
The capped live snapshot now prioritizes recent flows. Node Agent regression coverage passed on Windows.
Added measured NIC drop and error evidence to read-only diagnostics. Targeted diagnostics and API tests passed.

CI run 46033759071 passed dashboard-browser and failed isolated-wireguard before guest tests: the QEMU guest network was incorrectly assigned within Linux loopback space (127/8), preventing guest provisioning SSH. Changed the disposable network to private 10.31.0.0/24 and configured the fixture to discover its guest IPv4 address. The API durable-history mTLS integration passed with local-network permission (3.383s); Node Controller mTLS integration passed (1.814s). The current restricted Windows test context blocks loopback sockets, so unprivileged local failures are environmental. Shell cleanup validation is Linux-only and is pending CI rerun. No Production systems were accessed.
After provisioning succeeded on 10.31.0.0/24, the guest test exposed Ubuntu's predictable interface naming (`eth0` was absent). The fixture now selects the first non-loopback global IPv4 interface rather than assuming `eth0`. Next validation is the complete live guest test.
The guest run on 9f6becb0 passed real TCP/UDP capture, peer reassignment, mTLS telemetry, SQLite history across panel restart, and authenticated browser rendering. Its 503 was resolved by keeping the in-process Node Agent online while the panel database is reopened. Network Intelligence Isolation (46039891480), dashboard-browser, database matrix, and binary build passed. PR Build race detection and Native Protocol E2E were still running at this update. PR remains Draft; no Production systems were changed.

Current verification (2026-11-27, head `54b36cd0b30da8364e27e2d34926581d3c587020`): GitHub PR checks queried through the connected account all completed successfully, including PR Build/race, Network Intelligence Isolation, Native Protocol E2E, SQLite/MySQL/MariaDB migration matrix, dashboard browser, and cross-platform builds. Local full package tests and focused overlapping-node tracker test pass; `git diff --check` passes. Windows race test is unavailable because CGO is disabled and no C compiler is installed; the isolated Linux race CI passed. Added a regression test for identical IP/interface/UDP flow tuples on two nodes and reassignment on one node, asserting no counter/owner mixing. This is local tracker isolation evidence, not live two-node traffic proof.

NEXT_ACTION: continue open acceptance gates: live overlapping-address WireGuard on two nodes; evidence-based UDP quality and game signatures; induced GRE/MTU/path faults; audited optimization with exercised rollback; production-shaped forwarding and resource benchmarks; full-stack staging recovery plus tested release rollback/update artifacts. Keep the PR Draft and avoid Production changes.

2026-11-27: the isolated Linux guest workflow now builds and runs the existing Feature OFF/ON socket-load test as a separate non-race binary inside its 2-vCPU/2-GiB disposable VM. It uses paced traffic and retains the measurement log as an always-uploaded CI artifact. Metrics include echo rate/latency, process CPU, Go heap, captured packet/flow counts, and collector drops. This measures the echo fixture and capture adapter together; it does not measure production WireGuard forwarding, per-user capacity, or end-to-end packet loss. Shell syntax and diff checks pass locally. The Linux-only guest-owner Python tests cannot execute on Windows (`os.killpg` is unavailable); the exact test remains in the Linux workflow. Await the new guest run before treating this measurement as verified.

2026-11-27 review of isolated guest run 46058877330: WireGuard/browser and the paced resource test passed; the evidence artifact was uploaded. Inspection of test output exposed that the resource fixture recorded active flows after `Stop()` had revoked them (zero flows / empty serialized snapshot). Treat those specific metrics as invalid. Fixed the sampling order and added a hard assertion that enabled capture must produce an attributed live flow. Linux test binary cross-compilation, Bash syntax and diff checks pass locally. Await CI rerun for live metrics and final acceptance.

Latest isolated Linux attempt 46060432036 advanced past the new nonzero live-flow assertion but failed on the normal `context.Canceled` return from `SessionCapture.Stop()`. Existing capture tests establish that this is the expected shutdown result. The resource fixture now accepts only that expected cancellation and retains failure for other errors. The attempt produced no completed ON metrics; another Linux run must validate them.

The same head's separate Native Protocol E2E found an IKEv2 post-CHILD_SA-rekey accounting mismatch (`840` observed vs `1008` expected, a 168-byte deficit) even though three pings succeeded. This remains an unresolved regression/test failure and cannot be waived. Reproduce and inspect strongSwan/XFRM counter generations before final CI acceptance.

Latest head `52ef85110f3069ba6c35f5a55b8031dc0b3de007`: isolated Network Intelligence run 46061180817 passed live TCP/UDP WireGuard reassignment, durable history, authenticated browser rendering, and the 2-vCPU/2-GiB paced resource fixture. It attributed 20-1000 loopback tuples for 10-500 clients, with 0 echo timeouts and 0 reported kernel observation drops. At 500 clients process CPU was 737.959ms OFF / 1029.176ms ON, and ending Go heap was 1,133,120 / 2,876,856 bytes. This is not a production capacity or WireGuard forwarding claim. SQLite, MySQL 8.4, MariaDB 10.6, dashboard browser and native IKEv2 passed; some build/protocol jobs were still running at last poll. PR #147 remains Draft. Production-shaped forwarding, live multi-node overlap, UDP/game-signature evidence, induced tunnel faults, optimization rollback, staging recovery and release rollback remain open.

2026-11-28: added an actual two-node WireGuard overlap E2E fixture. Each isolated Agent captures a separate client namespace using the same assigned tunnel IP (`10.99.99.2`) but a distinct account and node ID. Both TCP and UDP requests and replies are driven over encrypted tunnels; assertions check handshakes, ownership, destinations and upload/download counters. Linux amd64 test-binary cross-compilation and focused nodeagent tests passed. Live execution awaits the disposable Linux guest run, so the two-node acceptance gate remains open.

The first Linux guest attempt failed before traffic generation: one veth name was longer than Linux's 15-character interface-name limit. Shorter isolated fixture interface names are committed for rerun. No conclusion about two-node attribution was drawn from that attempt.

The renamed two-node fixture advanced to actual tunnel traffic but timed out waiting for UDP response. In the shared disposable host namespace, the identical peer AllowedIP made the reply path ambiguous. Added isolated source-policy routing per simulated node destination to send replies back through the correct WireGuard interface. The previous attempt did not reach flow-isolation assertions; a new guest run is pending.

2026-11-28: live two-node WireGuard overlap test passed in isolated guest CI (run 46074788377, job 140759867632, 0.90s) on `f03aa841aa9be0ce5b2d028e2a898f552e17bfe5`. Two independent Node Agents captured encrypted TCP and UDP traffic from separate client namespaces that reused the same assigned tunnel IP, but had different account/node IDs. Handshakes, destinations, bidirectional bytes, and per-agent owner isolation all passed. This verifies the live overlap fixture; it is not a production-scale or multi-host capacity benchmark. Other CI jobs were still running. Remaining gates are unchanged for game signatures/UDP quality, induced GRE/MTU faults, optimization rollback, real forwarding benchmark, and release validation.

2026-11-28 UDP/application validation: added an integrated Node Agent snapshot test proving admin-supplied versioned signatures match only on destination prefix + protocol + port and unsupported or port-only cases remain `Unknown`. The test also asserts UDP flow records do not present TCP-derived quality as UDP RTT/loss. Full `networkintelligence` and `nodeagent` packages passed locally, along with focused signature/capture tests and diff validation. The signature data is intentionally an RFC 5737 synthetic fixture, not a real game signature. Official Steamworks SDR documentation describes relay/fake-IP semantics but supplies no exclusive public destination ranges for this classifier; real game/SDR classification and protocol-aware UDP quality remain unverified. PR remains Draft.

2026-11-28 isolated network fault fixture added: a Linux-only disposable-guest test constructs a GRE tunnel over a private veth pair and exercises healthy path, DF/MTU fault and recovery, real IPv4 fragmentation counter growth with interval-rate sampling, isolated 100% qdisc loss/drop evidence and recovery, and blackhole-route failure/recovery. It refuses to run without `/run/antimage-disposable-network-lab` and only owns fixture-named interfaces/namespace. Linux amd64 test-binary cross-compilation plus local `TestNetworkInfrastructure*` tests passed; real kernel execution is pending the disposable guest CI run. This proves a test harness is compiled, not that fault scenarios passed yet; Node diagnostic classifications and production GRE topology remain unverified. No Production interfaces or settings were changed.

The isolated guest run `46076988527` / job `140766940327` passed on `cfbf3df9bd9b43f707213847c456318d9ca829ef`. `TestNetworkInfrastructureFaultInjectionInDisposableGuest` completed successfully in 5.20s after real kernel GRE/MTU/fragmentation/qdisc-loss/route-fault and recovery assertions. Two-node overlapping WireGuard and infrastructure tests passed in the same job. This validates only the disposable fixture; automated diagnostic classification, representative production GRE topologies, and production forwarding impact remain open. Other PR checks were still running at inspection; PR remains Draft and Production was untouched.

2026-11-28 production-shaped WireGuard benchmark harness added: a dedicated non-race Node Agent test binary will create a real encrypted WireGuard client -> node -> downstream UDP echo path in the marked disposable guest. It alternates three OFF and three ON 5,000-datagram trials and records verified echo loss, packet rate/Mbps, client/server/collector-process CPU, client/server max RSS, collector heap/RSS, attributed flow counts, kernel capture drops, and isolated interface drop deltas. The guest script preserves the JSON lines as a separate artifact. Linux amd64 cross-compilation and `networkintelligence` tests passed locally; kernel traffic execution, CI artifact and metrics remain pending. The earlier loopback load metrics do not satisfy this forwarding benchmark criterion. PR remains Draft; no Production paths/settings were modified.

Local verification note: the full `go test ./internal/app/nodeagent -count=1` on Windows fails because this execution host denies loopback TCP/HTTP/gRPC sockets (`connectex ... forbidden by its access permissions`), causing unrelated listener-backed Node Agent tests to fail; some asynchronous timing assertions also fail in the same restricted run. This is not treated as a benchmark pass or a source regression. The focused Node Agent activation/signature tests pass, and the new Linux test binary cross-compiles; the actual new kernel benchmark must pass its disposable Linux CI execution.

2026-11-28 real WireGuard forwarding benchmark evidence: isolated guest run `46080247862`, job `140777303538`, head `1b975410221a38420d3db9491792043c159cc061`, completed successfully. Six 5,000-datagram trials used an encrypted WireGuard client -> Node Agent -> downstream UDP echo path in the disposable Ubuntu 5.15 guest (2 vCPU, 1,958 MiB RAM). All trials received all 5,000 replies (0% measured echo loss); capture kernel drops and test interface RX/TX drop deltas were zero. Monitoring ON attributed one flow and observed 10,000 bidirectional packets per trial. Median OFF/ON throughput was 597.09/327.49 Mbps (72,887/39,977 pps), a -45.15% change. Median collector process CPU was 1.236/50.521 ms per trial; median post-trial Go heap was 0.845/2.464 MB. Guest available RAM was approximately 1.62-1.66 GiB; system CPU samples were too noisy for an OFF/ON comparison. This confirms the benchmark harness and reveals a substantial measured throughput regression with capture enabled. It does NOT pass Stage 13 performance acceptance. Profile and reduce overhead, then rerun; do not mitigate by weakening assertions or treating zero loss as sufficient. PR remains Draft; no Production configuration or service was changed.

2026-11-28 Stage 10 review: existing Network Intelligence APIs are read-only; the node RPC contract and Node Agent have no scoped per-user network optimization apply/reset/rollback operation. Generic `recent_actions` audit/rollback support exists elsewhere but is not wired to this module. The attempted local API test selection ran with `CGO_ENABLED=0`; the relevant `recent_actions_test.go` is cgo-build-tagged, so Go reported no tests run. No practical optimization, audit linkage, or rollback was exercised, and Stage 10 remains Pending. Next: add a default-off, additive admin API/mTLS RPC backed by current authoritative WireGuard peer/session ownership, implement conflict-safe scoped rule lifecycle and conditional rollback, and exercise apply/traffic/audit/reset/rollback in a marked disposable Linux namespace. Verify old-agent failure-closed behavior and cgo tests in Linux CI. No operational/Production settings changed.

2026-11-28 Stage 10 implementation in progress: additive full-access-admin API + mTLS RPC for per-user WireGuard TCP MSS, two independent default-off flags, authoritative active-peer/session/interface lookup, MTU and ambiguity checks, conservative existing-rule preflight, private durable exact-rule ledger, conditional rollback and runtime ownership-change reset. Admin UI is wired to existing Network Intelligence users; apply/rollback actions are auditable and apply compensates if final audit update fails. Added real-kernel SYN MSS/rollback fixture and a CGO SQLite audit-idempotency test to isolated Linux CI. Local focused Go tests, dashboard test/lint/build, Linux amd64 test binary cross-compilation and diff checks passed; Windows has CGO disabled and cannot execute the privileged Linux fixture. Await CI evidence; Stage 10 remains Pending. `NEXT_ACTION`: inspect and, if needed, repair PR guest CI for optimization apply/effect/rollback and audit tests. No Production actions or flag changes.

2026-11-28 Stage 10 verified complete at PR head `109d051eeeca98282b3ac14782d2ba61817a96ba`. Evidence: isolated Linux guest run `46118207923` / job `140896653500` passed actual MSS apply on authenticated WireGuard peer traffic (SYN MSS 1340), unbound-address isolation, explicit rollback after unbind, restart-idempotent rollback, and conflicting-rule refusal; `TestNetworkOptimizationAuditRollbackIsIdempotent` passed with CGO/SQLite. Dashboard-browser job `140896653705` passed 8 Playwright tests, including admin apply/rollback UI interaction via deterministic API fixture and authenticated history browser validation. Dashboard Go suite `140896653419` passed; `internal/app/nodecontroller` success includes the new mTLS test for a legacy Runtime service missing the additive method (UNIMPLEMENTED/fail closed). SQLite/MySQL/MariaDB matrix passed on this head. Local execution of the legacy mTLS test is unavailable here because this Windows environment denies loopback sockets; the isolated Linux CI Go suite executed the whole `nodecontroller` package successfully. Flags remain default-off and Production was untouched. Separate Stage 13 benchmark on the same isolated guest measured a -35.88% median forwarding throughput change with capture enabled (463.59 to 297.25 Mbps) despite zero measured echo loss, and collector CPU rose 1.37 to 54.83 ms per trial; this remains a release blocker and is not hidden by Stage 10 completion.

NEXT_ACTION: profile and reduce the measured capture-enabled forwarding throughput regression, rerun the same isolated benchmark, then continue outstanding application-signature/UDP, staging and release gates. PR #147 remains Draft; do not enable flags or change Production.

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
