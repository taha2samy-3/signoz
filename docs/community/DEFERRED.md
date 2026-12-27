# Deferred (مؤجل)

Features intentionally postponed so work stays focused on Phase 2 (interface improvements, UI/UX polish, testing, and benchmarks) and active reliability work. Keeping them here preserves what already exists in this branch and records when to revisit them.

Nothing in this list is rejected — each item is paused until it is actually needed.

## Deferred items

| Item | Size | Why it is deferred | Existing MIT state in this branch | When to revisit |
|---|---|---|---|---|
| **OpenFGA custom roles & dashboard-level access** ([#9150](https://github.com/SigNoz/signoz/issues/9150)) | L | Not needed right now. Built-in managed roles (`signoz-admin`, `signoz-editor`, `signoz-viewer`) cover current deployments without the extra authorization complexity | OpenFGA server + SQLite/PostgreSQL storage (`pkg/authz/openfgaserver`), `pkg/authz/authzstore/sqlauthzstore`, role routes (`pkg/apiserver/signozapiserver/role.go`), role error codes (`pkg/types/authtypes/role.go`), and `frontend/src/container/RolesSettings/` UI exist. `Create`, `Update`, and `Delete` in `pkg/authz/openfgaauthz/provider.go` return `not implemented`; the UI is gated by `useRolesFeatureGate()` | When multiple teams need custom role definitions or per-dashboard access control |
| **In-memory permission check cache** | M | Tied to OpenFGA authorization (~15% of server CPU under load); deferred alongside OpenFGA until permission-check load or multi-replica invalidation requirements justify the work | Not started. Must invalidate immediately on role/tuple writes or revokes (and handle multi-replica sync if deployed with more than one instance) | Together with custom roles, or if `community-bench` shows authz dominating CPU |
| **Public dashboards (read-only links)** | M | Not needed right now. Sharing unauthenticated dashboards introduces extra exposure and rate-limiting requirements that can wait | Table `public_dashboard` (migrations `052`, `062`, `063`), SQL store (`pkg/modules/dashboard/impldashboard/store.go`), HTTP handlers (`handler.go`, `v2_handler.go`), query redaction (`pkg/types/dashboardtypes/perses_public_dashboard.go`), routes (`pkg/apiserver/signozapiserver/dashboard.go`), and `frontend/src/pages/PublicDashboard/` exist. The 7 module methods in `pkg/modules/dashboard/impldashboard/module.go` return `not implemented`; the UI is gated in `usePublicDashboardMeta.ts` | When read-only unauthenticated sharing is needed; ship with `orgID` verification, rate limiting, max time-range clamp, optional expiry/rotation, and clear publish error handling ([#9918](https://github.com/SigNoz/signoz/issues/9918)) |

## Related CI exclusions

While these remain deferred, CI continues to exclude tests that require custom roles or an enterprise license (for example `tests/integration/tests/role/`, `callbackauthn/05_authz.py` role/license checks, and `passwordauthn/07_user_fga.py`). See [ROADMAP.md](ROADMAP.md) for active Phase 2 test and benchmark work.
