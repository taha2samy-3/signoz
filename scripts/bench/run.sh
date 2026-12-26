#!/usr/bin/env bash
# Runs the Go benchmarks of the module in the current directory.
#
# Usage: scripts/bench/run.sh <output-dir> [package...]
#
# With no packages, every package that contains a benchmark is used.
#
# Environment:
#   BENCH_COUNT  runs per benchmark (default 6; benchstat needs at least 6
#                to report a 95% confidence interval)
#   BENCH_TIME   -benchtime value (default 300ms)
#   BENCH_FILTER -bench regular expression (default .)
#   PROFILE      1 to also write CPU and allocation profiles (default 0)
#   FLAMEGRAPH_DIR  checkout of github.com/brendangregg/FlameGraph; when set
#                together with PROFILE=1, flame graph SVGs are written as well
set -euo pipefail

out=${1:?usage: run.sh <output-dir> [package...]}
shift
mkdir -p "$out"
out=$(cd "$out" && pwd)

count=${BENCH_COUNT:-6}
benchtime=${BENCH_TIME:-300ms}
filter=${BENCH_FILTER:-.}
profile=${PROFILE:-0}

if [ $# -gt 0 ]; then
  packages=("$@")
else
  mapfile -t packages < <(grep -rlE '^func Benchmark' --include='*_test.go' . | xargs -r -n1 dirname | sort -u)
fi
if [ ${#packages[@]} -eq 0 ]; then
  echo "no benchmarks found" >&2
  exit 1
fi

source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

: > "$out/bench.txt"
for pkg in "${packages[@]}"; do
  name=$(echo "${pkg#./}" | tr '/' '-')
  [ "$name" != . ] || name=root
  args=(-run '^$' -bench "$filter" -benchmem -count "$count" -benchtime "$benchtime" -timeout 30m)
  if [ "$profile" = 1 ]; then
    args+=(-cpuprofile "$out/$name.cpu.pprof" -memprofile "$out/$name.mem.pprof" -o "$out/$name.test")
  fi
  go test "${args[@]}" "$pkg" | tee -a "$out/bench.txt"

  if [ "$profile" = 1 ]; then
    go tool pprof -top -nodecount=20 "$out/$name.cpu.pprof" > "$out/$name.cpu.top.txt" 2>/dev/null
    go tool pprof -top -nodecount=20 -sample_index=alloc_space "$out/$name.mem.pprof" > "$out/$name.mem.top.txt" 2>/dev/null
    if [ -n "${FLAMEGRAPH_DIR:-}" ]; then
      profile_flamegraph "$out/$name.cpu.pprof" cpu "CPU: $name" hot "$out/$name.cpu.svg"
      profile_flamegraph "$out/$name.mem.pprof" alloc_space "Allocated bytes: $name" mem "$out/$name.mem.svg"
    fi
    rm -f "$out/$name.test"
  fi
done
