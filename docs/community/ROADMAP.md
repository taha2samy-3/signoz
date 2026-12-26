# Roadmap

Phases are in priority order. Size is relative: **S** is a contained change, **M** touches backend and frontend, **L** needs a design document first.

How the list was made (December 2026):

- **Paid upstream**: rows that the [pricing page](https://signoz.io/pricing) marks as unavailable in Community Edition, checked against the stubs in this branch.
- **Requested**: open issues in the upstream repository, with 👍 counts.
- **Dynatrace**: capabilities in the public [Dynatrace documentation](https://docs.dynatrace.com/docs/discover-dynatrace/platform) that SigNoz has no equivalent for.

## Phase 0: Foundation

| Item | Size | Status |
|---|---|---|
| Fork from `v0.157.2` without enterprise code | S | Done |
| CI that needs no secrets | S | Done |
| [Benchmarks and flame graphs](benchmarks.md) for the server under load, ClickHouse, the frontend and Go functions, reported on every pull request | M | Done |
| [Docker image and Compose file](install.md), published with every release under a name other than SigNoz | S | Done |

### Server performance

Found with the benchmarks. Measured on every pull request.

| Item | Size | Status |
|---|---|---|
| Compress responses with reused buffers | S | Done |
| Write chart data to JSON directly | S | Done |
| Read span attributes without a JSON round trip | S | Done |
| Keep the history of attribute columns for 10 seconds | S | Done |
| Keep permission checks in memory. About 15% of server CPU under load, but a removed permission must take effect at once | M | Planned |
| Read fewer rows for the newest logs. Smaller time windows would slow down searches with few matches | M | Not started; measure first |

## Phase 1: Login

### 1.1 Generic OpenID Connect (first feature): done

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

| Item | Size | Source |
|---|---|---|
| Trusted-header login behind a proxy such as `oauth2-proxy` or Authelia | M | [#6197](https://github.com/SigNoz/signoz/issues/6197); unmerged upstream [PR #11245](https://github.com/SigNoz/signoz/pull/11245) |
| Two-factor codes (TOTP) for password login: done, see the [guide](totp.md) | M | [#13754](https://github.com/SigNoz/signoz/issues/13754) |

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

Not included:

- Dashboard list panels, Kubernetes events and the audit log page still page by offset, because they have page buttons.
- The automatic step stays at 60 seconds. PromQL queries have no lower limit.

## Phase 3: Features that are paid upstream

| Item | Size | State in this branch |
|---|---|---|
| Audit log: who changed what | M | Events are already created for API requests, then dropped by a no-op provider. Needs a provider that stores them, and a page to read them |
| Public dashboards: read-only link | M | Backend methods return "not implemented"; the page exists in the frontend |
| Custom roles and dashboard-level access ([#9150](https://github.com/SigNoz/signoz/issues/9150), 11 👍) | L | Creating, changing and deleting roles returns "not implemented" |
| Anomaly detection alerts | L | Rule types exist; there is no evaluation |
| Ingestion keys with rate limits | L | Every call returns "unsupported". Also needs a gateway in front of the collector |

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
