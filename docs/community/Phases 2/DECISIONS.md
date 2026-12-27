# Phase 2 Decisions Log

All notable decisions, tradeoffs, and verification results for Phase 2 are recorded here in chronological order.

## D-001 — Defer OpenFGA custom roles, in-memory permission cache, and public dashboards

- **Date:** 2026-12-27
- **Decision:** Move OpenFGA custom roles (`#9150`), the tied in-memory permission-check cache (~15% CPU under load), and public dashboards (read-only links) out of active Phase 2/3 work into [DEFERRED.md](../DEFERRED.md).
- **Why:** Not needed right now; built-in managed roles cover current deployments, and unauthenticated public dashboards add exposure/rate-limiting requirements that can wait. Keeping MIT scaffolding documented avoids losing work later.

## D-002 — No heavy benchmarks or full test stacks on the local machine

- **Date:** 2026-12-27
- **Decision:** Do not run Docker benchmark stacks (`scripts/bench/system.sh`, `scripts/bench/frontend.sh`), heavy `go test -bench`, or full integration suites locally. Run only tiny syntax/unit checks (`gofmt`, `shellcheck`, `python3 -m unittest` on bench scripts, `node --test` on frontend profiler helpers) locally; push all heavy benchmarks and integration suites to GitHub Actions CI.
- **Why:** Local machine resource constraints. GitHub Actions also gives consistent baseline-vs-current comparisons on the same runner.

## D-003 — Report integration test results as one self-updating PR comment

- **Date:** 2026-12-27
- **Decision:** Mirror the `community-bench` comment pattern (`<!-- community-bench -->`) in `community-integration.yaml` by emitting JUnit XML from every pytest matrix suite and adding a `report` job backed by `scripts/bench/integration_report.py` that posts/updates a single PR comment marked `<!-- community-integration -->` (suite pass/fail/skip/error counts, duration, and collapsible failure details).
- **Why:** All CI test results must be easy to read directly as PR comments without digging through individual matrix logs. Placing the reporter alongside `scripts/bench/report.py` lets the existing `bench-tools` CI job run its unit tests automatically with no extra workflow job.

## D-004 — Add Go micro-benchmarks for shipped optimizations and hot paths

- **Date:** 2026-12-27
- **Decision:** Add focused `*_bench_test.go` files:
  - `pkg/telemetrymetadata/evolution_cache_bench_test.go` (10s column evolution cache from `af8cfc33b`: hit, partial miss, full miss, concurrent access)
  - `pkg/querybuilder/querybuilder_bench_test.go` (`QueryStringToKeysSelectors`, `AddLogsCursorCondition` from PR #7, `RecommendedStepIntervalForMetric`, `MinAllowedStepIntervalForMetric`)
  - `pkg/sqlstore/sqlitesqlstore/formatter_bench_test.go` (SQLite JSON extraction, map lookup, LIKE escaping)
  - `pkg/sqlstore/postgressqlstore/formatter_bench_test.go` (PostgreSQL JSONB extraction, map lookup, LIKE escaping from PR #10)
- **Why:** `scripts/bench/copy-new-benchmarks.sh` automatically copies compiling new `*_bench_test.go` files onto the baseline commit so even the first PR run compares before vs after. Files that reference packages or functions absent on the baseline are skipped cleanly by `copy-new-benchmarks.sh`.

## D-005 — Expand loadtest scenarios while keeping baseline compatibility

- **Date:** 2026-12-27
- **Decision:** Expand `scripts/bench/loadtest/run.go` from 24 to 34 scenarios covering trace attribute filters (`http.response.status_code >= 500 AND db.system.name = 'postgresql'`), trace count over time, service top operations (`/api/v2/service/top_operations`), service dependency graph (`/api/v1/dependency_graph`), short-step metric query (`30s` step), trace and metric field keys/values, and rules/saved-views list endpoints (`/api/v3/rules`, `/api/v2/saved_views`). Mark `alerts: list rules` and `saved views: list` in `EMPTY_IS_FINE` in `scripts/bench/report.py`.
- **Why:** Exercise more of the real API surface on every PR. Avoided adding a `cursor` loadtest scenario because on pushes to `community-plus` the baseline is upstream `v0.157.2`, which lacks `cursor` (would cause hash mismatches and fail `report.py --check`); cursor pagination is benchmarked in `pkg/querybuilder/querybuilder_bench_test.go` and tested in `tests/integration/tests/querierlogs/18_cursor.py`. Also kept `CONCURRENCY` configurable in `system.sh` without multiplying CI runtime past the 45-minute timeout.

## D-006 — Expand frontend benchmark pages and browser metrics

- **Date:** 2026-12-27
- **Decision:** Expand `scripts/bench/frontend/pages.mjs` from 9 to 14 entries by adding `service-map`, `exceptions`, `settings` (`/settings/org-settings`), `logs-6h`, and `metrics-6h`, and capture extra CDP metrics (`domNodes`, `layouts`, `scriptMs`, `totalHeapBytes`) alongside existing `lcpMs`, `blockingMs`, `idleMs`, `heapBytes`, `bytes`, `requests`. Keep `report.py` backward-compatible when those new fields are absent on older JSON files.
- **Why:** Directly measures the main pages not previously covered plus the 6h+ time-range UX concern raised by the community, without breaking existing `report.py` tests.

## D-007 — Expand unlicensed integration suites and add PostgreSQL CI coverage

- **Date:** 2026-12-27
- **Decision:**
  - Expand `.github/workflows/community-integration.yaml` with 8 additional zero-license integration suites (`alertmanager`, `querieraudit`, `queriercommon`, `querier_json_body`, `querierscalar`, `queriertraces`, `quickfilter`, `promqlconformance`) plus a `postgres-smoke` matrix entry running `rootuser` and `preference` with `--sqlstore-provider postgres`. (Remaining 10 zero-license suites — `alertmanagerrotation`, `clickhousecluster`, `logspipelines`, `promapiconformance`, `querierai`, `querier_skip_resource_fingerprint`, `semconvfamilies`, `spanmapper`, `thirdpartyapi`, `ttl` — follow once this batch is verified green in CI.)
  - Add a `go-test-postgres` job in `.github/workflows/community-ci.yaml` backed by a `postgres:16` service container setting `TEST_POSTGRES_DSN` to exercise `pkg/sqlstore/postgressqlstore` and `pkg/sqlschema/postgressqlschema`.
- **Why:** PR #10 added PostgreSQL support with zero CI runs; doubling the integration suite matrix exposes real regressions while staying safely inside GitHub Actions concurrency/timeout limits.

## D-008 — Render real `<AppLink>` anchors in `NavItem` (`#11862`)

- **Date:** 2026-12-27
- **Decision:** Add optional `href` to `frontend/src/container/SideNav/NavItem/NavItem.tsx` and pass resolved route paths from both callers (`SideNav.tsx`, `Settings.tsx`). Render `<AppLink>` when `href` is present and not disabled; intercept only plain left-clicks so `Ctrl/Cmd/Shift+Click`, middle-click, and right-click "Open in new tab" use the browser natively without double-opening tabs. Call `preventDefault()` + `stopPropagation()` on the pin button.
- **Why:** Reuses the repo's existing `AppLink` wrapper (`react-router` v7, automatic `basename` support) and fixes navigation ergonomics and keyboard accessibility with minimal diff.

## D-009 — Self-host `Work Sans`, `Space Mono`, and `Fira Code` via `public/fonts.css` (`#13910`)

- **Date:** 2026-12-27
- **Decision:** Remove Google Fonts CDN `<link>`/`@import` calls from `frontend/index.html` and `frontend/src/styles.scss`, and load the three existing `.ttf` files in `frontend/public/fonts/` through a new `frontend/public/fonts.css` referenced with relative `href="fonts.css"` in `index.html`.
- **Why:** Zero new packages needed (the fonts are already committed in `public/fonts/` and used by `frontend/.storybook/public/storybook-fonts.css`), and loading via `public/fonts.css` resolves cleanly relative to `<base href="[[.BaseHref]]" />` on any custom base path in Vite production builds.

## D-010 — Guard `contentEditable` elements in `useKeyboardHotkeys.tsx`

- **Date:** 2026-12-27
- **Decision:** Check `isContentEditable` and `closest('[contenteditable]:not([contenteditable="false"])')` before firing global hotkeys, and remove the dead `'cm-editor'` tag entry from `IGNORE_INPUTS` (CodeMirror is already guarded via `closest('.cm-editor')`).
- **Why:** Prevents global navigation shortcuts from firing while typing inside rich/contenteditable fields while leaving existing editor guards intact.

## D-011 — Add "Copy full value" button to collapsed long log values

- **Date:** 2026-12-27
- **Decision:** Reuse `useCopyToClipboard` from `react-use` inside `LogTextValue.tsx` to show a `Copy full value` / `Copied` button beside `Show all ... characters` whenever a value is collapsible. Clear the reset timer on unmount.
- **Why:** Lets users copy large logs/JSON/stack traces without expanding hundreds of KB into the DOM.

## Verification log

- PR #11 (`bf4a1f4ba`) squash-merged into `community-plus`. Note: GitHub Actions did not emit check suites on PR #11 or the merge push (only `renovate-bot-taha-samy-3` queued), even though Actions is enabled and workflows are active.
- PR for UI/UX Quick Wins (`feat/phase2-ui-quick-wins`): pending push and verification.
