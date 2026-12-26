#!/usr/bin/env bash
# Starts the stack, creates the first account, sends a log and a trace, and reads
# them back through the API. Needs an empty installation. Leaves the stack running.
#
# Usage: IMAGE=... VERSION=... deploy/community/smoke-test.sh
set -euo pipefail
compose=(docker compose -f "$(dirname "${BASH_SOURCE[0]}")/compose.yaml")
url=http://127.0.0.1:${PORT:-8080}
trap '[ $? = 0 ] || { "${compose[@]}" ps -a; "${compose[@]}" logs --tail 60; }' EXIT

"${compose[@]}" up -d --wait --quiet-pull signoz collector

post() { curl -fsS -H 'Content-Type: application/json' "$@"; }

echo "--- web interface and version"
page=$(curl -fsS "$url/")
grep -qi '<!doctype html' <<<"$page"
version=$(curl -fsS "$url/api/v1/version" | jq -r .version)
echo "$version"
[ -z "${EXPECTED_VERSION:-}" ] || [ "$version" = "$EXPECTED_VERSION" ]

echo "--- first account"
email=admin@example.com password=$(openssl rand -hex 12)Aa1!
org=$(post "$url/api/v1/register" -d "$(jq -n --arg e "$email" --arg p "$password" \
  '{name:"admin",orgDisplayName:"smoke",orgName:"smoke",email:$e,password:$p}')" | jq -r .data.orgId)
token=$(post "$url/api/v2/sessions/email_password" -d "$(jq -n --arg e "$email" --arg p "$password" --arg o "$org" \
  '{email:$e,password:$p,orgId:$o}')" | jq -r .data.accessToken)

echo "--- telemetry"
now=$(date +%s)000000000
resource='{"attributes":[{"key":"service.name","value":{"stringValue":"smoke"}}]}'
send() {
  for _ in $(seq 60); do
    if post -o /dev/null "http://127.0.0.1:4318/v1/$1" -d "$2" 2>/dev/null; then return; fi
    sleep 2
  done
  echo "the collector does not accept $1" >&2
  return 1
}
send logs "{\"resourceLogs\":[{\"resource\":$resource,\"scopeLogs\":[{\"logRecords\":[{\"timeUnixNano\":\"$now\",\"body\":{\"stringValue\":\"smoke test\"}}]}]}]}"
send traces "{\"resourceSpans\":[{\"resource\":$resource,\"scopeSpans\":[{\"spans\":[{\"traceId\":\"$(openssl rand -hex 16)\",\"spanId\":\"$(openssl rand -hex 8)\",\"name\":\"smoke\",\"kind\":2,\"startTimeUnixNano\":\"$now\",\"endTimeUnixNano\":\"$now\"}]}]}]}"

count() {
  post -H "Authorization: Bearer $token" "$url/api/v5/query_range" -d "$(jq -n --arg s "$1" --argjson now "$(date +%s)" '{
    schemaVersion: "v1", start: (($now - 900) * 1000), end: (($now + 60) * 1000), requestType: "scalar",
    compositeQuery: {queries: [{type: "builder_query", spec: {name: "A", signal: $s,
      filter: {expression: "service.name = '\''smoke'\''"}, aggregations: [{expression: "count()"}]}}]}}')" |
    jq -r '.data.data.results[0].data[0][0] // 0'
}
for signal in logs traces; do
  for _ in $(seq 30); do
    found=$(count "$signal")
    [ "$found" = 0 ] || break
    sleep 2
  done
  echo "$signal: $found"
  [ "$found" != 0 ]
done
