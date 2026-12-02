# Selecting an account's observed live flows

The optional `user_id` query on the existing full-access node endpoint selects
an account **before** the Node Agent sorts and caps its copied flow publication:

`GET /api/network-intelligence/node?node_id=7&user_id=42`

Omitting the account retains the existing bounded node overview. Positive
integer account IDs are required when supplied; empty, negative, zero,
duplicate and invalid parameters are rejected. Diagnostics accepts the same
selection. Authentication, flags and `Cache-Control: no-store` remain unchanged.
The panel provides “Flow account ID (optional)” alongside its existing search;
clicking an account in Live Users selects its actual account ID directly.
Changing selection clears prior rates/results and cancels outstanding reads.

The additive MetricsRequest field3 carries the selection over existing mTLS.
It does not add a worker, RPC, database query, packet-path operation or capture
capacity. Verified node/account/session attribution remains authoritative.
Flow IDs and counters do not change when choosing a view. Node-wide history
sampling runs before selection and keeps its existing bounds/fairness.
Infrastructure and resources remain node-scoped. The separate history account
selector and history API retain their explicit account scope.

Old agents ignore the new request field. The controller also filters every
returned row, even when a new agent claims selection support. Missing/mismatched
support is reported as `flow_filter_applied_before_limit:false` and `truncated:true`;
the panel warns that the old global cap may hide some account flows. It never
claims complete account coverage from an old response. Disabled agents still
return unavailable. A missing flow does not establish that an account is offline;
capture admission, observation drops and the250-row publication cap still apply.

Validation: the302-flow ownership fixture proves that two older account flows
hidden by300 newer flows become visible in the selected response, while the
other account retains its250-row cap. Real mTLS controller/agent selection,
invalid API parameters, legacy JSON coverage and all three backend package
regressions pass locally. Actual local UDP/socket→agent→mTLS→API→production
dashboard browser selection for42,43 and an empty account99 passes18.53s,
including selection from the actual Live Users account button,
including unchanged rate, UDP history, diagnostics and permission checks.
All127 frontend tests, TypeScript, lint and production build pass; existing
two lint warnings and build warnings remain. Linux cross-build and Buf breaking
comparison against pinned1c1dd80f pass. Linux real-traffic/race and actual old
binary acceptance of field3 remain required in final-head CI.
All9 existing Network Intelligence Playwright regressions pass35.1s. Independent
source review found no actionable issue; it did not substitute for test execution.
