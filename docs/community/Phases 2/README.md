# Phases 2

Working folder for Phase 2 continuation (interface improvements, UI/UX polish, test coverage, and benchmark expansion). Every action taken and every engineering decision made in Phase 2 is recorded here.

- Roadmap: [ROADMAP.md](../ROADMAP.md)
- Deferred items (OpenFGA custom roles, in-memory permission cache, public dashboards): [DEFERRED.md](../DEFERRED.md)
- Decision log: [DECISIONS.md](DECISIONS.md)
- Benchmarks guide: [benchmarks.md](../benchmarks.md)

## Active work

| Stream | Branch / PR | Status | Notes |
|---|---|---|---|
| **PR 1: Test & benchmark expansion + PR comment reporting** | `feat/phase2-bench-and-tests` | In progress | All heavy tests and benchmarks run on GitHub Actions CI only (no local benchmarks). Adds Go micro-benchmarks, loadtest/frontend scenarios, PostgreSQL CI job, additional unlicensed integration suites, and `<!-- community-integration -->` PR comment reporting |
| UI/UX Quick Wins (`NavItem` real links, self-hosted fonts, `contentEditable` hotkey guard, long-log Copy button) | Planned | Not started | Wait for PR 1 CI baseline first |
| Logs table resize/persistence, Audit Logs cursor pagination, filter retention, auto-refresh drawer fix | Planned | Not started | See [ROADMAP.md](../ROADMAP.md) |
| Default UTC timezone, auto step `< 60s` + PromQL limit, fullscreen Trace/ClickHouse editor, side legend | Planned | Not started | See [ROADMAP.md](../ROADMAP.md) |
| Long-range (6–12h+) browser memory/lag investigation | Planned | Not started | Measure via new `logs-6h` and `metrics-6h` pages in `scripts/bench/frontend` first |

## Ground rules

1. **No local benchmarks** — the developer machine is constrained; run `community-bench`, integration suites, and PostgreSQL tests on GitHub Actions CI.
2. **Results posted as PR comments** — keep both `<!-- community-bench -->` (performance & flame graphs) and `<!-- community-integration -->` (per-suite integration test results) as single self-updating comments on every PR.
3. **Keep deferred items out of Phase 2** — do not touch OpenFGA custom roles or public dashboards; see [DEFERRED.md](../DEFERRED.md).
4. **Stay MIT-clean** — never reintroduce `ee/` or `cmd/enterprise/`; number fork SQL migrations from `9001`.
