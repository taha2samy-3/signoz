# Benchmarks and flame graphs

The `community-bench` workflow answers two questions: did a change make the code slower, and where does the time go?

It runs when Go code changes on `community-plus` or in a pull request, and can be started by hand from the Actions tab.

1. Runs all Go benchmarks on the baseline and on the current commit, one after the other on the same machine. The baseline is the target branch for a pull request, and the upstream release otherwise.
2. Compares them with [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat). The table is on the run's summary page.
3. Runs the benchmarks again with profiling on, and uploads the flame graphs in the `bench` artifact.

## Reading the results

- `~` in the benchstat table means no statistically significant change.
- GitHub runners are shared machines. Treat a change of a few percent as noise unless it repeats. Allocation counts (`allocs/op`) are much more stable than time.
- The workflow reports regressions but does not fail on them.

| File in the artifact | Content |
|---|---|
| `profiles/*.cpu.svg` | Flame graph of CPU time |
| `profiles/*.mem.svg` | Flame graph of allocated bytes |
| `profiles/*.pprof` | Raw profiles for `go tool pprof` |
| `benchstat.txt` | The comparison table |

Open an SVG in a browser: click a frame to zoom, and use Search to highlight a function. **Width is cost, height is only call depth.** Look for wide frames near the top of a stack: that is where the time is spent.

## Running locally

```bash
scripts/bench/run.sh /tmp/bench                                  # everything
BENCH_FILTER=BucketCache scripts/bench/run.sh /tmp/bench ./pkg/querier

# With profiles; go tool pprof has an interactive flame graph view
PROFILE=1 BENCH_COUNT=1 scripts/bench/run.sh /tmp/bench ./pkg/querier
go tool pprof -http=: /tmp/bench/pkg-querier.cpu.pprof
```

## Profiling a running server

SigNoz serves pprof on port 6060 by default. To see what a real server is doing under load:

```bash
go tool pprof -http=: 'http://localhost:6060/debug/pprof/profile?seconds=30'
```

The default address is `0.0.0.0:6060` and the endpoint has no login. Do not expose the port, or set `SIGNOZ_PPROF_ADDRESS=127.0.0.1:6060`.

## What is covered

Upstream has 16 benchmark functions, all in two places: the query result cache (`pkg/querier`) and formula evaluation (`pkg/types/querybuildertypes/querybuildertypesv5`). They do not cover ClickHouse, HTTP handling, ingestion or the frontend, so they cannot show the bottleneck of the whole system. The load benchmark in phase 0 of the [roadmap](ROADMAP.md) is meant for that.
