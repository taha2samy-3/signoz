#!/usr/bin/env bash
# Load test of the whole server on real storage: seeds ClickHouse through the
# OpenTelemetry collector, then lets two server versions take turns.
#
# Usage: scripts/bench/system.sh <output-dir> <baseline-binary> <current-binary>
#
# Environment:
#   ROUNDS       turns per version (default 3)
#   DURATION     time per request type and turn (default 3s)
#   CONCURRENCY  parallel requests (default 4)
#   SEED_FLAGS   extra flags for `loadtest seed`
#   FLAMEGRAPH_DIR  checkout of github.com/brendangregg/FlameGraph (required)
#
# Needs Docker, and the ports 4318, 6060, 8080, 8123, 9000 and 13133. The stack
# keeps running afterwards. To remove it and its data:
#   docker compose -f scripts/bench/stack/compose.yaml down -v
set -euo pipefail

out=${1:?usage: system.sh <output-dir> <baseline-binary> <current-binary>}
mkdir -p "$out"
out=$(cd "$out" && pwd)
declare -A binaries=([baseline]=$(realpath "$2") [current]=$(realpath "$3"))
rounds=${ROUNDS:-3}
duration=${DURATION:-3s}
concurrency=${CONCURRENCY:-4}
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

loadtest="$out/loadtest"
(cd "$bench_dir/../.." && go build -o "$loadtest" ./scripts/bench/loadtest)

"$bench_dir/stack/up.sh"
if [ ! -f "$out/manifest.json" ]; then
  # shellcheck disable=SC2086
  "$loadtest" seed -manifest "$out/manifest.json" ${SEED_FLAGS:-}
fi

seconds=$(($("$loadtest" run -manifest "$out/manifest.json" -list) * ${duration%s}))
trap stop_server EXIT

goroutines() { curl -fsS 'http://127.0.0.1:6060/debug/pprof/goroutine?debug=1' | sed -n '1s/.*total //p'; }

for round in $(seq "$rounds"); do
  # Change the order every round, so that neither version always runs first.
  order=(baseline current)
  [ $((round % 2)) = 1 ] || order=(current baseline)
  for version in "${order[@]}"; do
    echo "--- round $round: $version"
    prefix="$out/$version.$round"
    start_server "${binaries[$version]}" "$out/data-$version" "$out/$version.server.log"
    "$loadtest" run -manifest "$out/manifest.json" -token > /dev/null
    before=$(goroutines)
    begin=$(date +%s)
    curl -fsS -o "$prefix.cpu.pprof" "http://127.0.0.1:6060/debug/pprof/profile?seconds=$seconds" &
    profile_pid=$!
    "$loadtest" run -manifest "$out/manifest.json" -duration "$duration" -concurrency "$concurrency" -out "$prefix.json"
    finish=$(date +%s)
    wait "$profile_pid"
    curl -fsS -o "$prefix.mem.pprof" http://127.0.0.1:6060/debug/pprof/allocs
    sleep 5
    after=$(goroutines)
    peak=$(awk '/VmHWM/ {print $2 * 1024}' "/proc/$server_pid/status")
    stop_server
    printf '{"startupMs":%d,"peakMemoryBytes":%d,"goroutinesBefore":%d,"goroutinesAfter":%d,"begin":%d,"end":%d}\n' \
      "$startup_ms" "$peak" "$before" "$after" "$begin" "$finish" > "$prefix.process.json"
  done
done
trap - EXIT

echo "--- profiles"
for version in baseline current; do
  for kind in cpu mem; do
    go tool pprof -proto "$out/$version".[0-9]*."$kind".pprof > "$out/$version.$kind.pprof" 2>/dev/null
  done
  profile_flamegraph "$out/$version.cpu.pprof" cpu "Server CPU under load ($version)" hot "$out/$version.cpu.svg"
  profile_flamegraph "$out/$version.mem.pprof" alloc_space "Server allocated bytes under load ($version)" mem "$out/$version.mem.svg"
done
for kind in cpu mem; do
  "$FLAMEGRAPH_DIR/difffolded.pl" -n "$out/baseline.$kind.folded" "$out/current.$kind.folded" > "$out/diff.$kind.folded"
  flamegraph "$out/diff.$kind.folded" "Change in $kind: red is more, blue is less than baseline" hot samples "$out/diff.$kind.svg"
done
go tool pprof -top -nodecount=25 "$out/current.cpu.pprof" > "$out/current.cpu.top.txt" 2>/dev/null
go tool pprof -top -nodecount=25 -sample_index=alloc_space "$out/current.mem.pprof" > "$out/current.mem.top.txt" 2>/dev/null

echo "--- ClickHouse"
clickhouse() { curl -fsS http://127.0.0.1:8123/ --data-binary @-; }
windows=$(python3 - "$out" <<'PY'
import glob, json, sys
runs = [json.load(open(f)) for f in glob.glob(sys.argv[1] + "/current.*.process.json")]
print(" OR ".join(f"(event_time BETWEEN toDateTime({r['begin']}) AND toDateTime({r['end']}))" for r in runs))
PY
)
echo "SYSTEM FLUSH LOGS" | clickhouse
clickhouse > "$out/clickhouse.queries.json" <<SQL
SELECT
    count() AS calls,
    round(avg(query_duration_ms), 1) AS avgMs,
    round(quantile(0.95)(query_duration_ms), 1) AS p95Ms,
    sum(query_duration_ms) AS totalMs,
    round(avg(read_rows)) AS avgReadRows,
    round(avg(read_bytes)) AS avgReadBytes,
    max(memory_usage) AS peakMemoryBytes,
    countIf(exception_code != 0) AS failed,
    anyIf(exception, exception_code != 0) AS exception,
    any(substring(normalizeQuery(query), 1, 600)) AS query
FROM system.query_log
WHERE type != 'QueryStart' AND is_initial_query AND ($windows)
GROUP BY normalized_query_hash
ORDER BY totalMs DESC
LIMIT 15
FORMAT JSON
SQL
clickhouse > "$out/clickhouse.cpu.folded" <<SQL
SELECT
    arrayStringConcat(arrayReverse(arrayMap(x -> replaceAll(demangle(addressToSymbol(x)), ';', ':'), trace)), ';') AS stack,
    count()
FROM system.trace_log
WHERE trace_type = 'CPU' AND query_id != '' AND ($windows)
GROUP BY stack
SETTINGS allow_introspection_functions = 1
FORMAT TSV
SQL
sed -i 's/\t\([0-9]*\)$/ \1/' "$out/clickhouse.cpu.folded"
if [ -s "$out/clickhouse.cpu.folded" ]; then
  flamegraph "$out/clickhouse.cpu.folded" "ClickHouse CPU under load (current)" io samples "$out/clickhouse.cpu.svg"
fi
rm -f "$loadtest"
rm -rf "$out"/data-*
