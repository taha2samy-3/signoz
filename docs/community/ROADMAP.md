# Roadmap

Phases are in priority order. Size is relative: **S** is a contained change, **M** touches backend and frontend, **L** needs a design document first.

How the list was made (December 2026):

- **Paid upstream**: rows that the [pricing page](https://signoz.io/pricing) marks as unavailable in Community Edition, checked against the stubs in this branch.
- **Requested**: open issues in the upstream repository, with 👍 counts.
- **Dynatrace**: capabilities in the public [Dynatrace documentation](https://docs.dynatrace.com/docs/discover-dynatrace/platform) that SigNoz has no equivalent for.

## Phase 0: Foundation: done

| Item | Size | Status |
|---|---|---|
| Fork from `v0.157.2` without enterprise code | S | Done |
| CI that needs no secrets | S | Done |
| [Benchmarks and flame graphs](benchmarks.md) for the server under load, ClickHouse, the frontend and Go functions, reported on every pull request | M | Done |
| [Docker image and Compose file](install.md), published with every release under a name other than SigNoz | S | Done |
| Open-source PostgreSQL support (`pgx/v5` + Bun `pgdialect`, schema introspection, and OpenFGA PG storage; PR #10 / `v0.157.2-plus.2`) | M | Done (needs CI test coverage) |

### Server performance

Found with the benchmarks (`7503390b9` / PR #3). Measured on every pull request.

| Item | Size | Status |
|---|---|---|
| Compress responses with reused buffers | S | Done |
| Write chart data to JSON directly | S | Done |
| Read span attributes without a JSON round trip | S | Done |
| Keep the history of attribute columns for 10 seconds | S | Done |
| Keep permission checks in memory. About 15% of server CPU under load, but a removed permission must take effect at once | M | [Deferred](DEFERRED.md) (with OpenFGA) |
| Read fewer rows for the newest logs. Smaller time windows would slow down searches with few matches | M | Not started; measure first |

## Phase 1: Login: done

### 1.1 Generic OpenID Connect

Most requested login feature: [#1188](https://github.com/SigNoz/signoz/issues/1188), 31 👍, open since 2022. See the [setup guide](oidc.md).

- Provider in `pkg/authn/callbackauthn/oidccallbackauthn`, without a license.
- Login is rejected for a wrong issuer, wrong audience, expired token, bad signature, unverified email, and an email outside the configured domain.
- Nonce and PKCE are used. `state` cannot be forged or replayed, and works only in the browser that started the login.
- The Keycloak tests run in CI, together with those for Google and password login.

Not included:

- Google login still uses the unsigned `state` from upstream. It can move to the same mechanism.
- The scopes are fixed to `openid email profile`.

### 1.2 Other login work

SAML 2.0 is done, see the [setup guide](saml.md). It has no login that starts at the identity provider, no encrypted assertions and no single logout.

Two-factor codes (TOTP) for password login are done, see the [guide](totp.md). They were requested in [#13754](https://github.com/SigNoz/signoz/issues/13754).

Not planned: login through the header of a trusted proxy ([#6197](https://github.com/SigNoz/signoz/issues/6197)). OpenID Connect and SAML cover the same providers.

## Phase 2: Interface improvements: done

Checked against the code in this branch. Requests that upstream has already solved, such as moving between logs with the arrow keys and copying a link to a log, are left out.

| Item | Size | Source | Status |
|---|---|---|---|
| Page titles that name the service, metric, dashboard, alert or saved view, so browser tabs can be told apart | S | [#11640](https://github.com/SigNoz/signoz/issues/11640), 11 👍 | Done |
| Logs: scrolling with a relative time range can show newer logs on the next page, and duplicate or skip rows | M | [#13776](https://github.com/SigNoz/signoz/issues/13776) | Done: each page continues from the last row of the page before it |
| Logs: add a field as a column from the log details | S | [#9473](https://github.com/SigNoz/signoz/issues/9473) | Done |
| Logs: pin important fields to the top of the log details | S | [#6146](https://github.com/SigNoz/signoz/issues/6146) | Done: pins are kept in the browser |
| Logs: details of very long messages waste space, and may fail to open | S | [#3302](https://github.com/SigNoz/signoz/issues/3302), [#8523](https://github.com/SigNoz/signoz/issues/8523) | Done: long values are folded |
| Live logs: the details panel closes when new logs arrive | S | [#6476](https://github.com/SigNoz/signoz/issues/6476) | Not reproducible: the panel stays open. A test keeps it so |
| Allow step intervals under 60 seconds for short time ranges | M | [#7248](https://github.com/SigNoz/signoz/issues/7248), 10 👍 | Done for metrics, for ranges up to 5 hours, and never below the interval at which the metric is sent |

Also done: the explorer controls stay inside narrow windows, a shared log link applies to the whole filter, and the field actions show on keyboard focus.

Not included yet (tracked in Phase 2 continued below):

- Dashboard list panels and Kubernetes events still page by offset because they have page buttons. Audit Logs (`useAuditLogsQuery.ts`) uses infinite scroll with offset (`pageParam`) rather than page buttons and can move to cursor pagination.
- The automatic step stays at 60 seconds. PromQL queries have no lower limit.

### Phase 2 continued: UI/UX, tests and benchmarks (planned)

#### UI and UX improvements

| Item | Size | Source / Code | Status |
|---|---|---|---|
| Use real links (`<a>` / `<Link>`) in `NavItem` (only 2 callers: `SideNav.tsx`, `Settings.tsx`) so middle-click, `Ctrl+Click`, and keyboard nav work | S | [#11862](https://github.com/SigNoz/signoz/issues/11862) | Planned |
| Self-host `Work Sans`, `Space Mono`, and `Fira Code` instead of loading from Google Fonts CDN | S | [#13910](https://github.com/SigNoz/signoz/issues/13910) | Planned |
| Guard `contentEditable` elements in `useKeyboardHotkeys.tsx` and remove dead `'cm-editor'` tag entry | S | `useKeyboardHotkeys.tsx` | Planned |
| Add "Copy full value" (or download) button on collapsed long log values (`> 64KB`) | S | `LogTextValue.tsx` | Planned |
| Enable and persist column resizing in Logs table (reusing `TanStackTableView` `columnSizing` / `useColumnStore`) | S | [#5088](https://github.com/SigNoz/signoz/issues/5088) | Done upstream (`LogsExplorerList` passes `columnStorageKey={LOCALSTORAGE.LOGS_LIST_COLUMNS}` to `TanStackTable`) |
| Before/after Chromium screenshots embedded in the `community-bench` PR comment | S | `scripts/bench/frontend.sh`, `report.py` | In PR 3 |
| Move Audit Logs infinite scroll to cursor pagination; check multi-column `ORDER BY` pagination | M | `useAuditLogsQuery.ts`, [#7678](https://github.com/SigNoz/signoz/issues/7678) | In PR 3 |
| Keep filters across pagination (e.g., Exceptions) and prevent auto-refresh from closing open drawers | M | [#7475](https://github.com/SigNoz/signoz/issues/7475), [#8288](https://github.com/SigNoz/signoz/issues/8288), [#8106](https://github.com/SigNoz/signoz/issues/8106) | Exceptions fixed in PR 3; Infra drawer check pending |
| Dynamic left-side quick filters matching active selections | M | [#6916](https://github.com/SigNoz/signoz/issues/6916) | Planned |
| Server-default UTC timezone setting with persisted user preference | M | [#4687](https://github.com/SigNoz/signoz/issues/4687), `Timezone.tsx` | Planned |
| Automatic metric step below 60 seconds on short ranges using reporting interval, plus PromQL lower bound | M | `pkg/querybuilder/time.go` (`TODO`) | Planned |
| Fullscreen mode for Trace Details and ClickHouse query editor, plus dashboard Kiosk/TV mode | M | [#7146](https://github.com/SigNoz/signoz/issues/7146), [#7169](https://github.com/SigNoz/signoz/issues/7169) | Planned |
| Legend placement on the side of charts for high-series panels | M | [#6819](https://github.com/SigNoz/signoz/issues/6819) | Planned |
| Improve browser memory/responsiveness on long ranges (6–12h+), after adding a long-range benchmark | M | Community feedback; measure first | Planned |
| Light-mode contrast polish (e.g., All Attributes) | S | [#9516](https://github.com/SigNoz/signoz/issues/9516) | Planned |
| Audit Logs UI polish: enable auto-refresh and share modal, link `resource.id`, show method/route/status/IP in drawer summary, clearer empty state, drop `isBeta` once stable | S | `frontend/src/pages/AuditLogs/`, `menuItems.tsx` | In PR 3 |

#### Testing and benchmark expansion

Current baseline: 6 Go `*_bench_test.go` files, 24 `scripts/bench/loadtest` scenarios (1h window, fixed concurrency 4), 9 `scripts/bench/frontend` pages (1h window, 1440×900, cold load only), 8 of 42 Python integration suites in CI (SQLite only), no PostgreSQL CI job, and no Playwright E2E job in CI.

| Area | What to add | Size |
|---|---|---|
| **Go micro-benchmarks** (`micro`) | Add `*_bench_test.go` covering existing optimizations and hot paths: `pkg/telemetrymetadata` (10s column evolution cache & `FetchMetricReportingIntervalMulti`), `pkg/querybuilder` (cursor conditions, filter parsing/compilation, step bucketing), `pkg/statementbuilder` (logs/traces/metrics), `pkg/querier` (`QueryRange` orchestration & `adjustStepInterval`), `pkg/sqlstore/postgressqlstore` vs `sqlitesqlstore`, and `pkg/authn` (TOTP/OIDC verification). Keep `pkg/authz` benchmarks for later | M |
| **System load test** (`scripts/bench/loadtest`) | Expand beyond 24 scenarios / 1h / concurrency 4: longer windows (6h, 24h), PromQL queries, cursor pagination walks (pages 1→2→5), short-step (`< 60s`) metric queries, complex trace attribute/resource filters & highlights, trace/metric field keys & values, alerts/saved views/service map/top operations, cold vs warm metadata cache, concurrency sweep (4, 16, 32), PostgreSQL vs SQLite run, and per-scenario ClickHouse `system.query_log` rows/bytes/memory stats | L |
| **Frontend benchmark** (`scripts/bench/frontend`) | Expand beyond 9 pages / cold load: add `dashboard-detail` (10+ panels), `metrics-explorer` (with chart), `alert-details`, `service-map`, `exceptions`, `audit-logs`, `settings`, `login`; measure interactions (log scroll/cursor pagination, expand very long log body, 5,000-span waterfall/flamegraph zoom/expand, `Cmd+K`, switching time range to 6–12h+); capture `CLS`, `INP`, `DOMNodeCount`, `LayoutCount`, `ScriptDuration`, and peak heap; add narrow-viewport check (`768px` / `1024px`) | L |
| **Integration tests in CI** (`community-integration.yaml`) | Audit and enable the 18 integration suites with zero license references (117 files): `alertmanager`, `alertmanagerrotation`, `clickhousecluster`, `logspipelines`, `promapiconformance`, `promqlconformance`, `querierai`, `querieraudit`, `queriercommon`, `querier_json_body`, `querierscalar`, `querier_skip_resource_fingerprint`, `queriertraces`, `quickfilter`, `semconvfamilies`, `spanmapper`, `thirdpartyapi`, `ttl`. Keep skipping license/OpenFGA/custom-role suites | M |
| **PostgreSQL CI job** | Run Go SQL store tests and selected Python integration suites with `--sqlstore-provider postgres` against a PostgreSQL service container (validates PR #10 and fork migrations `9001+`) | M |
| **Playwright E2E CI job** | Run `tests/e2e/` Chromium specs for core flows (auth, logs, traces, dashboards, alerts, app-shell, settings smoke) against the `community` web image, excluding license/custom-role specs | L |

## Phase 3: Features that are paid upstream

| Item | Size | State in this branch |
|---|---|---|
| Audit log: who changed what | M | Events are already created for API requests, then dropped by a no-op provider. Needs a provider that stores them, and enabling the existing `/audit-logs` page |
| Anomaly detection alerts | L | Rule types exist; there is no evaluation |
| Ingestion keys with rate limits | L | Every call returns "unsupported". Also needs a gateway in front of the collector |

### Deferred (مؤجل)

Moved out of active Phase 3 work. See [DEFERRED.md](DEFERRED.md) for current MIT scaffolding and when to revisit.

| Item | Size | Status |
|---|---|---|
| Public dashboards: read-only link | M | [Deferred](DEFERRED.md) |
| Custom roles and dashboard-level access ([#9150](https://github.com/SigNoz/signoz/issues/9150), 11 👍) | L | [Deferred](DEFERRED.md) |

## Phase 4: Reliability features, inspired by Dynatrace

| Item | Size | Why |
|---|---|---|
| Service level objectives with error budget and burn-rate alerts | L | Dynatrace has them; [#658](https://github.com/SigNoz/signoz/issues/658), 8 👍 |
| Deployment markers on charts, and before/after comparison by `service.version` | M | Dynatrace release monitoring; [#6818](https://github.com/SigNoz/signoz/issues/6818), 11 👍 |
| Problems view: related alerts grouped into one incident, using the service map | L | Dynatrace Problems and root cause analysis |
| Forecast alerts, for example "disk full in 3 days" | M | Dynatrace forecasting |
| Metrics derived from logs, to keep long trends after logs expire | M | Dynatrace converts logs to time series |

## Phase 5: Large projects

Each needs its own design, and probably its own storage.

| Item | Why |
|---|---|
| Continuous profiling linked to traces | [#5641](https://github.com/SigNoz/signoz/issues/5641), 32 👍; Dynatrace code-level profiling |
| Frontend error stack traces with source maps | [#5494](https://github.com/SigNoz/signoz/issues/5494), 28 👍 |
| Real user monitoring with sessions | Dynatrace RUM. SigNoz can already show web vitals sent through OpenTelemetry |
| Synthetic checks managed from the interface | Dynatrace Synthetic. HTTP checks already work through the collector, but only by editing its configuration |

## Not planned

- **Session replay**: storage and privacy cost is high, and dedicated open-source tools exist.
- **Vulnerability analytics**: a different product area.
- **An agent like OneAgent**: OpenTelemetry already covers instrumentation.
