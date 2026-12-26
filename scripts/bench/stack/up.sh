#!/usr/bin/env bash
# Starts ClickHouse and the collector, and waits until they accept data.
set -euo pipefail
compose=(docker compose -f "$(dirname "${BASH_SOURCE[0]}")/compose.yaml")
"${compose[@]}" up -d --quiet-pull
for _ in $(seq 150); do
  if curl -fsS -m 2 -o /dev/null http://127.0.0.1:13133/ 2>/dev/null; then
    exit 0
  fi
  sleep 1
done
"${compose[@]}" ps -a
"${compose[@]}" logs --tail 40
echo "the collector did not become ready" >&2
exit 1
