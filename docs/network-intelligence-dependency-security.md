# Dashboard dependency security validation

This work does not enable Network Intelligence or change network rules.
The release audit exposed four existing transitive packages with compatible
same-major fixes. Only their lock entries changed; no direct dependency,
public API or package major was replaced:

| Package | Before | After |
| --- | --- | --- |
| ajv | 6.12.6 | 6.15.0 |
| brace-expansion | 1.1.11 | 1.1.22 |
| minimatch | 3.1.2 | 3.1.5 |
| yaml | 1.10.2 | 1.10.3 |

`npm audit --omit=dev` reports eight affected runtime packages before and four
after: three moderate, one high, zero critical remain. The remaining packages
are @cubone/react-file-manager, i18next, i18next-http-backend and zod. The audit
proposes incompatible major changes/downgrade for these; no forced upgrade,
exception or claim of a clean audit is made. Full development dependency audit
still reports two critical findings. A passing build is not proof those
remaining advisories are fixed. Raw reports are retained locally under
artifacts/ni-dashboard-runtime-audit[-patched].json and excluded from Git.

Validation requires clean lock installation, all frontend tests, production
build, existing browser regression cases and final-head CI. Reverting this
lock-only change and reinstalling the previous lock restores the prior graph,
but also restores its known vulnerabilities. No Production update is performed.

Clean installation completes but the existing Chakra CLI2.4.1 postinstall
prints a generation error while returning success: its automatic lookup seeks
styled-system/dist/theming.types.d.ts, whereas installed styled-system2.12.4
ships dist/types/theming.types.d.ts. This is separate from the four lock-entry
updates and is not hidden or counted as a clean generation check. TypeScript,
production build and browser tests still pass. An explicit --out experiment removed the path error but generated generic
token types rather than the complete theme. That script change was rejected
and reverted; it is not counted as a fix or stronger type validation.
The original script and package-supplied types are retained. The theme tool
issue remains open. No theme values, runtime components or permission checks changed.

After the four updates: all128 frontend tests (29 files), production build
(2252 modules) and all11 Network Intelligence browser regression cases25.8s
pass. The build retains baseline CSS z-Index and large-chunk warnings. Actual
node-to-production-browser validation and final-head CI are recorded in the
newest roadmap entry when completed; no final security acceptance is implied.
