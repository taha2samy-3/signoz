# shellcheck shell=bash disable=SC2034
# Helpers shared by the benchmark scripts. Source this file; do not run it.

bench_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)

# flamegraph <folded-stacks> <title> <colors> <count-name> <output.svg>
flamegraph() {
  "$FLAMEGRAPH_DIR/flamegraph.pl" --title "$2" --colors "$3" --countname "$4" \
    --width 1600 --minwidth 0.3 "$1" > "$5"
}

# profile_flamegraph <pprof-file> <sample-type> <title> <colors> <output.svg>
# Also keeps the folded stacks next to the SVG, for differential flame graphs.
profile_flamegraph() {
  go tool pprof -raw "$1" 2>/dev/null | python3 "$bench_dir/fold.py" "$2" > "${5%.svg}.folded"
  local unit=bytes
  [ "$2" != cpu ] || unit=nanoseconds
  flamegraph "${5%.svg}.folded" "$3" "$4" "$unit" "$5"
}

# start_server <binary> <data-dir> <log-file> [web-dir]
# Sets server_pid and startup_ms.
start_server() {
  local web=(SIGNOZ_WEB_ENABLED=false)
  [ -z "${4:-}" ] || web=(SIGNOZ_WEB_ENABLED=true "SIGNOZ_WEB_DIRECTORY=$4")
  mkdir -p "$2"
  local begin
  begin=$(date +%s%3N)
  env "${web[@]}" \
    SIGNOZ_SQLSTORE_SQLITE_PATH="$2/signoz.db" \
    SIGNOZ_TOKENIZER_JWT_SECRET=benchmark \
    SIGNOZ_ALERTMANAGER_PROVIDER=signoz \
    SIGNOZ_TELEMETRYSTORE_PROVIDER=clickhouse \
    SIGNOZ_TELEMETRYSTORE_CLICKHOUSE_DSN=tcp://127.0.0.1:9000 \
    SIGNOZ_TELEMETRYSTORE_CLICKHOUSE_CLUSTER=cluster \
    SIGNOZ_STATSREPORTER_ENABLED=false \
    SIGNOZ_ANALYTICS_ENABLED=false \
    "$1" server >> "$3" 2>&1 &
  server_pid=$!
  until curl -fsS -m 2 -o /dev/null http://127.0.0.1:8080/api/v2/healthz 2>/dev/null; do
    if ! kill -0 "$server_pid" 2>/dev/null || [ $(($(date +%s%3N) - begin)) -gt 120000 ]; then
      echo "server did not start; last log lines:" >&2
      tail -n 30 "$3" >&2
      return 1
    fi
    sleep 0.1
  done
  startup_ms=$(($(date +%s%3N) - begin))
}

stop_server() {
  kill "$server_pid" 2>/dev/null || true
  wait "$server_pid" 2>/dev/null || true
}
