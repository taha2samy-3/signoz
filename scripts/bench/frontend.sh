#!/usr/bin/env bash
# Compares two frontend builds: bundle size, and loading the main pages in
# Chromium against a server with data.
#
# Usage: scripts/bench/frontend.sh <output-dir> <server-binary> <baseline-build> <current-build>
#
# Environment: ROUNDS (default 3), SEED_FLAGS and FLAMEGRAPH_DIR, see system.sh.
# Run `npm ci` and `npx playwright install chromium` in scripts/bench/frontend first.
set -euo pipefail

out=${1:?usage: frontend.sh <output-dir> <server-binary> <baseline-build> <current-build>}
mkdir -p "$out"
out=$(cd "$out" && pwd)
server=$(realpath "$2")
declare -A builds=([baseline]=$(realpath "$3") [current]=$(realpath "$4"))
rounds=${ROUNDS:-3}
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

for version in baseline current; do
  python3 "$bench_dir/bundle_size.py" "${builds[$version]}" > "$out/$version.size.json"
done

loadtest="$out/loadtest"
(cd "$bench_dir/../.." && go build -o "$loadtest" ./scripts/bench/loadtest)
"$bench_dir/stack/up.sh"
# shellcheck disable=SC2086
[ -f "$out/manifest.json" ] || "$loadtest" seed -manifest "$out/manifest.json" ${SEED_FLAGS:-}

trap stop_server EXIT
measure() { # <version> <output.json> [build-dir]
  start_server "$server" "$out/data" "$out/server.log" "${builds[$1]}"
  mapfile -t tokens < <("$loadtest" run -manifest "$out/manifest.json" -token)
  (cd "$bench_dir/frontend" && node pages.mjs "$2" "$out/manifest.json" "${tokens[@]}" "${@:3}")
  stop_server
}
for round in $(seq "$rounds"); do
  order=(baseline current)
  [ $((round % 2)) = 1 ] || order=(current baseline)
  for version in "${order[@]}"; do
    echo "--- round $round: $version"
    measure "$version" "$out/$version.$round.json"
  done
done

echo "--- profile"
measure current "$out/profile.json" "${builds[current]}"
trap - EXIT
for folded in "$out"/profile.*.folded; do
  page=$(basename "$folded" .folded)
  [ -s "$folded" ] && flamegraph "$folded" "Browser CPU: ${page#profile.}" js microseconds "${folded%.folded}.svg" || true
done
rm -f "$loadtest"
for img in "$out"/baseline.1.*.png; do
  [ -f "$img" ] || continue
  page=${img##*/baseline.1.}
  cp "$img" "$out/before.$page"
done
for img in "$out"/current.1.*.png; do
  [ -f "$img" ] || continue
  page=${img##*/current.1.}
  cp "$img" "$out/after.$page"
done
rm -f "$out"/baseline.*.png "$out"/current.*.png
rm -rf "$out/data"
