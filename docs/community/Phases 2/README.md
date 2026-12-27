# Phases 2

Working folder for Phase 2 continuation (interface improvements, UI/UX polish, test coverage, and benchmark expansion). Every action taken and every engineering decision made in Phase 2 is recorded here.

- Roadmap: [ROADMAP.md](../ROADMAP.md)
- Deferred items (OpenFGA custom roles, in-memory permission cache, public dashboards): [DEFERRED.md](../DEFERRED.md)
- Decision log: [DECISIONS.md](DECISIONS.md)
- Benchmarks guide: [benchmarks.md](../benchmarks.md)

## Active work

| Stream | Branch / PR | Status | Notes |
|---|---|---|---|
| **PR 1: Test & benchmark expansion + PR comment reporting** | `feat/phase2-bench-and-tests` / [#11](https://github.com/taha2samy-3/signoz/pull/11) | Merged (`bf4a1f4ba`) | Blocked on GitHub Actions (`HTTP 422: Actions has been disabled for this repository`) |
| **PR 2: UI/UX Quick Wins** (`NavItem` real links, self-hosted fonts, `contentEditable` hotkey guard, long-log Copy button) | `feat/phase2-ui-quick-wins` / [#12](https://github.com/taha2samy-3/signoz/pull/12) | Open | Waiting for GitHub Actions to be re-enabled |
| **PR 3: CI before/after screenshots, Audit Logs cursor & UI polish, Exceptions filter fixes** | `feat/phase2-screenshots-audit-exceptions` | In progress | `scripts/bench` unit tests pass locally; full frontend/bench suite runs on CI once re-enabled |
| Logs table resize/persistence (`#5088`) | — | Done upstream | `LogsExplorerList` already passes `columnStorageKey={LOCALSTORAGE.LOGS_LIST_COLUMNS}` to `TanStackTable` |
| Default UTC timezone, auto step `< 60s` + PromQL limit, fullscreen Trace/ClickHouse editor, side legend | Planned | Not started | See [ROADMAP.md](../ROADMAP.md) |
| Long-range (6–12h+) browser memory/lag investigation | Planned | Not started | Measure via new `logs-6h` and `metrics-6h` pages in `scripts/bench/frontend` first |

## Ground rules

1. **No local benchmarks** — the developer machine is constrained; run `community-bench`, integration suites, and PostgreSQL tests on GitHub Actions CI.
2. **Results posted as PR comments** — keep both `<!-- community-bench -->` (performance & flame graphs) and `<!-- community-integration -->` (per-suite integration test results) as single self-updating comments on every PR.
3. **Keep deferred items out of Phase 2** — do not touch OpenFGA custom roles or public dashboards; see [DEFERRED.md](../DEFERRED.md).
4. **Stay MIT-clean** — never reintroduce `ee/` or `cmd/enterprise/`; number fork SQL migrations from `9001`.
