# Benchmarks and flame graphs

The `community-bench` workflow answers three questions about a change: is it slower, does it break something under load, and where does the time go? The answer is posted as **one comment on the pull request**, which every push updates.

## What is measured

| Job | What it does | What it finds |
|---|---|---|
| `system` | Sends about 200,000 spans, 500,000 logs and the metrics of 200 pods through the OpenTelemetry collector into ClickHouse. Then the old and the new server take turns answering the 24 kinds of requests that the main pages send | Slow requests, failed requests, wrong data, memory use, goroutine leaks, slow ClickHouse queries, lost telemetry |
| `frontend` | Builds the old and the new interface, and opens 9 pages in Chromium against a server with data | Bundle growth, slow pages, a blocked browser, uncaught exceptions, failed requests |
| `micro` | Runs the Go benchmarks of both versions and compares them with [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) | Slower functions, more allocations |

Both versions run on the same machine, with the same data, and take turns:

| Run | Before | Now | Where to read it |
|---|---|---|---|
| Pull request | The target branch as it is today | The pull request | Comment on the pull request |
| Push to `community-plus` | The original SigNoz release | Everything this fork changed so far | [Report page](https://github.com/taha2samy-3/signoz/blob/bench-results/community-plus/README.md) |

## When the check fails

The check fails only for errors that the change introduces:

- requests that fail, but do not fail in the baseline
- a request that returns other data than the baseline
- a page with a new exception or failed request
- a benchmark that did not finish

If a change is meant to return other data, the check fails too. Say so in the pull request.

**Slower results never fail the check**, because GitHub runners are shared machines. A request is marked 🔴 or 🟢 only if every round of one version was slower than every round of the other one, the median changed by at least 10%, and by at least 2 ms.

The load test starts after ClickHouse has merged the stored data. Merges during the test would make the version that runs later look faster.

## Flame graphs

The comment shows pictures. The interactive SVG files are in the artifacts of the run: open one in a browser, click a frame to zoom, and use Search to highlight a function.

| File | Content |
|---|---|
| `system/current.cpu.svg` | CPU time of the server under load |
| `system/current.mem.svg` | Memory that the server allocates under load |
| `system/diff.cpu.svg`, `diff.mem.svg` | Difference from the baseline: red is more, blue is less |
| `system/clickhouse.cpu.svg` | CPU time inside ClickHouse |
| `frontend/profile.*.svg` | CPU time in the browser, per page |
| `micro/profiles/*.svg` | CPU time and allocations of the Go benchmarks |

**Width is cost, height is only call depth.** Look for wide frames near the top of a stack: that is where the time is spent.

## Running locally

The load test needs Docker, and about 6 GB of free memory.

```bash
git clone https://github.com/brendangregg/FlameGraph /tmp/FlameGraph
export FLAMEGRAPH_DIR=/tmp/FlameGraph

go build -o /tmp/current ./cmd/community      # and the same for the old version
scripts/bench/system.sh /tmp/bench /tmp/baseline /tmp/current
python3 scripts/bench/report.py /tmp/results --baseline old --current new   # expects /tmp/results/system

docker compose -f scripts/bench/stack/compose.yaml down -v                  # remove the data
```

Only the Go benchmarks, without Docker:

```bash
BENCH_FILTER=BucketCache scripts/bench/run.sh /tmp/micro ./pkg/querier
PROFILE=1 BENCH_COUNT=1 scripts/bench/run.sh /tmp/micro ./pkg/querier
go tool pprof -http=: /tmp/micro/pkg-querier.cpu.pprof
```

## Profiling a running server

SigNoz serves pprof on port 6060 by default:

```bash
go tool pprof -http=: 'http://localhost:6060/debug/pprof/profile?seconds=30'
```

The default address is `0.0.0.0:6060` and the endpoint has no login. Do not expose the port, or set `SIGNOZ_PPROF_ADDRESS=127.0.0.1:6060`.

## Adding to it

- **A request**: add it to `scenarios` in `scripts/bench/loadtest/run.go`.
- **A page**: add it to `PAGES` in `scripts/bench/frontend/pages.mjs`.
- **A Go benchmark**: any `Benchmark` function is picked up. Put it in a new `*_bench_test.go` file, and it also runs on the baseline when it compiles there, so that the comment can compare both.

## What is not covered

- The collector is a separate SigNoz repository. The load test shows how fast it stores data, but does not compare versions of it.
- Alert evaluation, and data sets larger than one hour.
- Time spent waiting for locks: Go only records it with extra settings that slow the server down.
