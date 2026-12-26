#!/usr/bin/env bash
# Copies the benchmark files that a change adds into a checkout of the baseline,
# so that the first run of a new benchmark already has something to compare with.
# Files that do not compile there are left out.
#
# Usage: scripts/bench/copy-new-benchmarks.sh <baseline-commit> <baseline-checkout>
set -euo pipefail

baseline=${1:?usage: copy-new-benchmarks.sh <baseline-commit> <baseline-checkout>}
checkout=${2:?usage: copy-new-benchmarks.sh <baseline-commit> <baseline-checkout>}

git diff --diff-filter=A --name-only "$baseline" HEAD -- '*_bench_test.go' | while read -r file; do
  folder=$(dirname "$file")
  if [ ! -d "$checkout/$folder" ]; then
    echo "$file: new package"
    continue
  fi
  cp "$file" "$checkout/$file"
  if (cd "$checkout" && go test -run '^$' "./$folder" > /dev/null 2>&1 < /dev/null); then
    echo "$file: copied"
  else
    rm "${checkout:?}/${file:?}"
    echo "$file: does not compile on the baseline"
  fi
done
