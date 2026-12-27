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

## D-012 — Keep and embed before/after Chromium screenshots in CI PR comments

- **Date:** 2026-12-27
- **Decision:** Keep round-1 `baseline.1.<page>.png` and `current.1.<page>.png` as `before.<page>.png` and `after.<page>.png` in `scripts/bench/frontend.sh`, publish them to `bench-results` in `.github/workflows/community-bench.yaml`, and render a collapsible `Before / after screenshots` Markdown table inside `scripts/bench/report.py`.
- **Why:** `pages.mjs` already captures PNGs for every page and `frontend.sh` was deleting them. Embedding them in the PR comment gives visual before/after review with zero local machine usage.

## D-013 — Audit Logs cursor pagination and drawer/toolbar polish

- **Date:** 2026-12-27
- **Decision:** Move `useAuditLogsQuery.ts` to use `nextCursor` when returned (falling back cleanly to offset when absent so existing offset mocks stay valid), enable auto-refresh and share modal on `AuditLogs/index.tsx`, link `dashboard` and `role` `resource.id` values via `AppLink` and show HTTP method/route/status and client IP in `DetailsDrawer.tsx`, and make the empty state hint clearer.
- **Why:** Matches `LogsExplorerViews` cursor behavior while making security triage faster.

## D-014 — Fix Exceptions filter pagination bugs and mark `#5088` already done

- **Date:** 2026-12-27
- **Decision:** Reset `offset: 0` when searching filters in `AllError/index.tsx`, pass empty string instead of `String(undefined)`, and omit empty/undefined `compositeQuery` query params. Mark `#5088` (Logs column resize persistence) as already done upstream because `LogsExplorerList` passes `columnStorageKey={LOCALSTORAGE.LOGS_LIST_COLUMNS}` to `TanStackTable`.

## Verification log

- PR #11 (`bf4a1f4ba`) squash-merged into `community-plus`.
- PR #12 (`feat/phase2-ui-quick-wins`, `cb90a980d`) opened for UI/UX quick wins (`D-008`–`D-011` live on that branch).
- **CI blocker (2026-12-27):** `gh workflow run community-ci.yaml` returned `HTTP 422: Actions has been disabled for this repository.` even though `actions/permissions` reports `"enabled": true`. Only the repository owner can re-enable Actions / resolve account billing or policy in GitHub Settings.
- PR #13 (`feat/phase2-screenshots-audit-exceptions`): pending push and lightweight local checks.
