<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.157.2 (`d488844b8`), **now** is this fork, branch community-plus (`3d33338db`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/signoz/actions/runs/51991091751).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 71.9 ms | 61.2 ms | -15% |
| Server memory per request, typical | 3.4 MB | 1.4 MB | -59% |
| Failed requests | 0 | 0 |  |
| JavaScript on every page | 857.7 KB | 858.2 KB | +0% |
| Page load, typical page | 855 ms | 884 ms | +3% |

### ❌ Problems

- `logs: attribute filter` returns **different data** than the baseline
- `logs: newest 100` returns **different data** than the baseline
- `logs: newest 1000` returns **different data** than the baseline
- `logs: text search` returns **different data** than the baseline

### Changes

- 🟢 less memory: `dashboards: list` 1.1 MB → 89.2 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.3 MB → 4.3 MB per request (-19%)
- 🟢 faster: `fields: log field names` 33.1 → 13.1 ms (-60%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 200.8 KB per request (-85%)
- 🟢 less memory: `fields: values of service.name` 1.1 MB → 121.2 KB per request (-90%)
- 🟢 faster: `logs: attribute filter` 85.7 → 66.5 ms (-22%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-33%)
- 🟢 less memory: `logs: count every 5 seconds` 9.0 MB → 7.4 MB per request (-17%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 864.1 KB per request (-57%)
- 🟢 less memory: `logs: count over time, cached` 1.5 MB → 347.0 KB per request (-77%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.8 MB per request (-33%)
- 🟢 faster: `logs: rare text search` 43.1 → 31.3 ms (-27%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 367.7 KB per request (-75%)
- 🟢 less memory: `logs: text search` 2.9 MB → 1.9 MB per request (-36%)
- 🟢 less memory: `logs: top 100 users` 1.4 MB → 356.3 KB per request (-74%)
- 🟢 faster: `metrics: average CPU by pod` 96.3 → 82.6 ms (-14%)
- 🟢 less memory: `metrics: average CPU by pod` 11.9 MB → 10.0 MB per request (-16%)
- 🟢 less memory: `metrics: list names` 1.1 MB → 100.9 KB per request (-91%)
- 🟢 less memory: `metrics: request rate by route` 1.8 MB → 795.6 KB per request (-56%)
- 🟢 less memory: `metrics: request rate, cached` 1.4 MB → 338.7 KB per request (-77%)
- and 15 more

### ⚠️ Worth a look

- `services: list` returned different data for the same request, in the same version
- page `home`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `services`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `service-details`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `logs`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `traces`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `trace-details`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `metrics`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `dashboards`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)
- page `alerts`: HTTP 501: GET /api/v4/licenses/active (also in the baseline)

### Server under load

Real ClickHouse and server, 4 parallel requests, median of all rounds, slowest first. Times in ms, memory is what the server allocates per request.

| Request | p50 before | p50 now | Change | p95 before | p95 now | Memory before | Memory now | Failed |  |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dashboards: panel with 4 queries | 496 | 482 | -3% | 637 | 582 | 5.3 MB | 4.3 MB | 0 |  |
| traces: open 5000-span trace | 570 | 414 | -27% | 647 | 484 | 121.6 MB | 105.8 MB | 0 | 🟢 faster |
| traces: flame graph, 5000 spans | 418 | 413 | -1% | 507 | 479 | 40.0 MB | 40.0 MB | 0 |  |
| metrics: request rate by route | 268 | 265 | -1% | 331 | 310 | 1.8 MB | 795.6 KB | 0 |  |
| logs: text search | 184 | 173 | -6% | 254 | 209 | 2.9 MB | 1.9 MB | 0 |  |
| logs: newest 1000 | 164 | 158 | -4% | 202 | 192 | 16.4 MB | 16.2 MB | 0 |  |
| logs: count every 5 seconds | 159 | 144 | -10% | 198 | 177 | 9.0 MB | 7.4 MB | 0 |  |
| logs: count over time by service | 132 | 120 | -9% | 182 | 167 | 2.0 MB | 864.1 KB | 0 |  |
| logs: newest 100 | 114 | 112 | -2% | 150 | 151 | 2.7 MB | 1.8 MB | 0 |  |
| logs: top 100 users | 99.9 | 95.9 | -4% | 139 | 142 | 1.4 MB | 356.3 KB | 0 |  |
| traces: failed spans | 118 | 93.6 | -21% | 146 | 114 | 5.8 MB | 4.9 MB | 0 | 🟢 faster |
| services: list | 116 | 95.5 | -17% | 141 | 113 | 2.3 MB | 1.3 MB | 0 | 🟢 faster |
| traces: newest 100 spans | 104 | 80.7 | -23% | 130 | 102 | 4.9 MB | 3.9 MB | 0 | 🟢 faster |
| metrics: average CPU by pod | 96.3 | 82.6 | -14% | 121 | 98.8 | 11.9 MB | 10.0 MB | 0 | 🟢 faster |
| logs: attribute filter | 85.7 | 66.5 | -22% | 109 | 83.7 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| traces: p99 over time by service | 65.5 | 52.0 | -21% | 86.5 | 68.3 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: open small trace | 50.9 | 49.5 | -3% | 66.2 | 66.8 | 1.3 MB | 285.8 KB | 0 |  |
| logs: rare text search | 43.1 | 31.3 | -27% | 54.7 | 40.7 | 1.4 MB | 367.7 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 16.5 | 15.1 | -8% | 22.4 | 21.2 | 1.4 MB | 338.7 KB | 0 |  |
| fields: log field names | 33.1 | 13.1 | -60% | 44.7 | 18.6 | 1.3 MB | 200.8 KB | 0 | 🟢 faster |
| fields: values of service.name | 13.0 | 12.0 | -8% | 18.7 | 17.0 | 1.1 MB | 121.2 KB | 0 |  |
| metrics: list names | 7.6 | 6.6 | -13% | 12.9 | 11.7 | 1.1 MB | 100.9 KB | 0 |  |
| dashboards: list | 4.3 | 4.8 | +10% | 10.4 | 10.7 | 1.1 MB | 89.2 KB | 0 |  |
| logs: count over time, cached | 4.0 | 2.8 | -28% | 10.2 | 10.3 | 1.5 MB | 347.0 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 458 ms | 117 ms | -74% |  |
| Peak memory | 435.9 MB | 434.1 MB | -0% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (44,387/s) |  |  |
| Stored metrics |  | 408,000 (226,189/s) |  |  |
| Stored traces |  | 205,529 (47,196/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51991091751/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51991091751/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51991091751/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51991091751/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51991091751/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51991091751/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: 4bb5a9797fb607b31f735ff2ddb454e47d92860e
Type: cpu
Time: 2026-12-26 18:45:23 UTC
Duration: 216s, Total samples = 146.39s (67.77%)
Showing nodes accounting for 44.43s, 30.35% of 146.39s total
Dropped 2899 nodes (cum <= 0.73s)
Showing top 25 nodes out of 492
      flat  flat%   sum%        cum   cum%
     5.47s  3.74%  3.74%      5.47s  3.74%  internal/runtime/syscall/linux.Syscall6
     5.16s  3.52%  7.26%      5.16s  3.52%  runtime.memmove
     5.15s  3.52% 10.78%      7.34s  5.01%  runtime.tryDeferToSpanScan
     3.10s  2.12% 12.90%      7.36s  5.03%  runtime.scanObject
     2.71s  1.85% 14.75%      5.67s  3.87%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     1.72s  1.17% 15.92%      1.74s  1.19%  internal/runtime/gc/scan.scanSpanPackedAVX512
     1.69s  1.15% 17.08%      1.69s  1.15%  runtime.memclrNoHeapPointers
     1.54s  1.05% 18.13%      1.93s  1.32%  runtime.step
     1.51s  1.03% 19.16%      1.51s  1.03%  internal/runtime/maps.memHashAES
     1.41s  0.96% 20.12%      2.06s  1.41%  internal/sync.(*Mutex).Unlock
     1.21s  0.83% 20.95%      1.98s  1.35%  internal/runtime/maps.(*Iter).Next
     1.17s   0.8% 21.75%      1.17s   0.8%  runtime.futex
     1.15s  0.79% 22.54%      1.15s  0.79%  runtime.spanClass.sizeclass (inline)
     1.12s  0.77% 23.30%      2.16s  1.48%  regexp.(*Regexp).tryBacktrack
     1.08s  0.74% 24.04%      1.08s  0.74%  encoding/json/internal/jsonwire.ConsumeSimpleString
     1.05s  0.72% 24.76%      2.40s  1.64%  internal/sync.(*Mutex).lockSlow
     1.05s  0.72% 25.47%      1.20s  0.82%  runtime.typePointers.next
     1.03s   0.7% 26.18%      2.02s  1.38%  runtime.mallocgcTinySC2
     1.01s  0.69% 26.87%      2.27s  1.55%  runtime.mallocgcSmallScanNoHeaderSC2
     1.01s  0.69% 27.56%      1.01s  0.69%  runtime.procyieldAsm
     0.90s  0.61% 28.17%      3.34s  2.28%  runtime.pcvalue
     0.81s  0.55% 28.72%      2.30s  1.57%  runtime.mallocgcSmallScanSlowPath
     0.80s  0.55% 29.27%      1.55s  1.06%  runtime.gcmarknewobject
     0.79s  0.54% 29.81%      1.20s  0.82%  runtime.findObject
     0.79s  0.54% 30.35%      3.08s  2.10%  text/tabwriter.(*Writer).Write
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: 4bb5a9797fb607b31f735ff2ddb454e47d92860e
Type: alloc_space
Time: 2026-12-26 18:46:43 UTC
Showing nodes accounting for 26933.90MB, 69.56% of 38722.59MB total
Dropped 1838 nodes (cum <= 193.61MB)
Showing top 25 nodes out of 258
      flat  flat%   sum%        cum   cum%
 2302.16MB  5.95%  5.95%  3482.27MB  8.99%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
 2289.50MB  5.91% 11.86%  2289.50MB  5.91%  reflect.growslice
 2126.65MB  5.49% 17.35%  3517.39MB  9.08%  encoding/json/jsontext.(*encoderState).reformatObject
 2030.32MB  5.24% 22.59%  2030.32MB  5.24%  bytes.Clone (inline)
 1680.29MB  4.34% 26.93%  1680.29MB  4.34%  reflect.unsafe_New
 1486.27MB  3.84% 30.77% 12908.13MB 33.33%  github.com/json-iterator/go.(*frozenConfig).Marshal
 1462.85MB  3.78% 34.55%  1653.85MB  4.27%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
 1259.59MB  3.25% 37.80%  1259.59MB  3.25%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
 1132.53MB  2.92% 40.73%  3517.39MB  9.08%  encoding/json/jsontext.(*encoderState).reformatValue
  962.23MB  2.48% 43.21%  1044.23MB  2.70%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
  911.18MB  2.35% 45.56%   911.18MB  2.35%  github.com/json-iterator/go.(*Stream).Write
  904.69MB  2.34% 47.90%  2104.08MB  5.43%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
  875.24MB  2.26% 50.16%   875.24MB  2.26%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
  871.51MB  2.25% 52.41%   876.64MB  2.26%  regexp.(*Regexp).replaceAll
  851.30MB  2.20% 54.61%   851.30MB  2.20%  github.com/json-iterator/go.(*Stream).WriteStringWithHTMLEscaped
  832.17MB  2.15% 56.76%   906.26MB  2.34%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
  743.90MB  1.92% 58.68%  2220.07MB  5.73%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
  668.04MB  1.73% 60.41%   903.55MB  2.33%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
  627.02MB  1.62% 62.02%   958.52MB  2.48%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
  556.13MB  1.44% 63.46%  1234.26MB  3.19%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
  511.35MB  1.32% 64.78%   511.35MB  1.32%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
  486.06MB  1.26% 66.04%   486.06MB  1.26%  github.com/json-iterator/go.(*Stream).WriteString
  463.10MB  1.20% 67.23%   628.61MB  1.62%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.sanitizeValue
  459.01MB  1.19% 68.42%   970.35MB  2.51%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*String).Row (partial-inline)
  440.81MB  1.14% 69.56%   440.81MB  1.14%  github.com/klauspost/compress/flate.newFastEnc
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51991091751/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51991091751/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 636 | 115.8 | 255.2 | 15% | 500,000 | 12.7 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 229 | 270.1 | 445.8 | 13% | 391,824 | 52.1 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 557 | 91 | 119 | 10% | 567,166 | 12.1 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 798 | 53.5 | 149.1 | 9% | 36,882 | 22.7 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 1269 | 27.5 | 140 | 7% | 95,645 | 8.2 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 98 | 324.4 | 383.2 | 6% | 111,881 | 153.9 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 755 | 39.2 | 123.3 | 6% | 205,529 | 12.2 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 366 | 77.6 | 116 | 6% | 500,000 | 4.1 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 447 | 51.5 | 62.7 | 5% | 239,839 | 12.2 MB |
| `SELECT tag_key, tag_type, tag_data_type, max(priority) as priority FROM ( SELECT name AS tag_key, ? AS tag_type, lower(datatype) AS tag_data_type, ? AS priority` | 2607 | 8.2 | 11 | 4% | 7 | 104.1 KB |
| `SELECT metric_name, temporality, any(type) AS type, argMax(is_monotonic, unix_milli) as is_monotonic FROM signoz_metrics.distributed_time_series_v4 WHERE metric` | 2970 | 7.1 | 13 | 4% | 6,800 | 59.4 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 384 | 50.6 | 64.8 | 4% | 172,925 | 12.4 MB |
| `SELECT DISTINCT metric_name FROM signoz_metrics.distributed_time_series_v4 WHERE unix_milli BETWEEN ? AND ? ORDER BY metric_name ASC LIMIT ?` | 4982 | 3.8 | 6 | 4% | 6,800 | 24.9 KB |
| `WITH __resource_filter AS (SELECT fingerprint FROM signoz_logs.distributed_logs_v2_resource WHERE (simpleJSONExtractString(labels, ?) = ? AND labels LIKE ? AND ` | 540 | 35 | 45 | 4% | 86,402 | 4.5 MB |
| `SELECT toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.name', quantile(?)(toFloat64(duration_nano)) AS __resul` | 382 | 46.7 | 62 | 4% | 205,721 | 1015.2 KB |

</details>


### Frontend

| Size, compressed | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Loaded on every page | 857.7 KB | 858.2 KB | +0% |
| All JavaScript | 5.8 MB | 5.8 MB | +0% |
| All CSS | 248.9 KB | 249.3 KB | +0% |

<details><summary>Largest JavaScript files</summary>

| File | Before | Now |
| --- | ---: | ---: |
| setup.js | 823.7 KB | 823.7 KB |
| registry.js | 230.4 KB | 230.4 KB |
| yAxisConfig.js | 138.6 KB | 138.6 KB |
| index.js | 137.8 KB | 138.2 KB |
| vendor--base-ui-react.js | 129.3 KB | 129.3 KB |
| json.worker.js | 118.4 KB | 118.4 KB |
| dist.js | 116.1 KB | 116.1 KB |
| OnboardingPageV2.js | 107.0 KB | 107.0 KB |
| vendor-antd.js | 91.0 KB | 91.0 KB |
| GeoMapPanelBody.js | 89.7 KB | 89.7 KB |

</details>

Cold load in Chromium, median of all rounds, slowest first. Times in ms.

| Page | LCP before | LCP now | Blocked before | Blocked now | Memory | Requests |  |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| traces | 1332 | 1404 | 216 | 318 | 47.6 MB | 250 |  |
| logs | 1320 | 1328 | 168 | 200 | 47.5 MB | 250 |  |
| alerts | 1080 | 1144 | 185 | 215 | 36.3 MB | 186 |  |
| trace-details | 900 | 928 | 262 | 253 | 49.4 MB | 209 |  |
| dashboards | 744 | 892 | 156 | 157 | 27.7 MB | 122 |  |
| metrics | 976 | 876 | 144 | 110 | 29.8 MB | 168 |  |
| home | 800 | 856 | 119 | 121 | 24.0 MB | 117 |  |
| service-details | 504 | 512 | 242 | 304 | 36.1 MB | 235 |  |
| services | 488 | 484 | 172 | 167 | 18.4 MB | 87 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51991091751/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51991091751/browser-logs.png)


### Go benchmarks

`~` means no statistically significant change.

<details><summary>benchstat</summary>

```
goos: linux
goarch: amd64
pkg: github.com/SigNoz/signoz/pkg/http/middleware
cpu: AMD EPYC 9V45 96-Core Processor                
                         │    baseline     │               current               │
                         │     sec/op      │    sec/op     vs base               │
Compress/300_bytes-4       103769.0n ± 67%   327.4n ± 21%  -99.68% (p=0.002 n=6)
Compress/20000_bytes-4       140.73µ ±  4%   17.81µ ±  3%  -87.34% (p=0.002 n=6)
Compress/1000000_bytes-4      1.646m ±  2%   1.102m ±  2%  -33.05% (p=0.002 n=6)
geomean                       288.6µ         18.59µ        -93.56%

                         │    baseline    │              current               │
                         │      B/op      │    B/op      vs base               │
Compress/300_bytes-4       1076775.0 ± 0%   464.0 ±  0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076779.0 ± 0%   497.0 ± 11%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076873.0 ± 0%   570.5 ±  1%  -99.95% (p=0.002 n=6)
geomean                      1.027Mi        508.6        -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline    │               current               │
                                                                      │    sec/op     │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                               232.2µ ± 12%   230.2µ ± 25%        ~ (p=0.937 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                              1.419µ ±  2%   1.349µ ±  2%   -4.90% (p=0.002 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                            228.2µ ±  2%   220.9µ ±  1%   -3.22% (p=0.002 n=6)
BucketCache_Put/small_result_1_series_100_values-4                       61.89µ ± 18%   19.90µ ±  5%  -67.84% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                     604.4µ ±  3%   186.5µ ±  2%  -69.15% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                     5.789m ±  2%   1.841m ±  5%  -68.20% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                     62.44m ±  2%   20.57m ±  3%  -67.06% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                      5.630m ±  2%   1.373m ±  2%  -75.62% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            499.6µ ±  3%   488.7µ ±  2%   -2.17% (p=0.009 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           7.881m ±  1%   7.757m ±  3%        ~ (p=0.310 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          43.94m ± 10%   42.33m ±  4%        ~ (p=0.180 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    64.83m ± 22%   62.59m ± 14%   -3.46% (p=0.041 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4               65.68n ± 12%   63.79n ±  2%   -2.89% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4          62.50n ±  4%   61.99n ±  3%   -0.83% (p=0.026 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4          102.20n ±  4%   95.14n ±  3%   -6.91% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                 525.8n ±  3%   487.2n ±  2%   -7.35% (p=0.002 n=6)
GetUniqueSeriesKey/1_label-4                                             55.86n ± 10%   52.84n ± 11%   -5.42% (p=0.041 n=6)
GetUniqueSeriesKey/5_labels-4                                            202.2n ±  4%   194.5n ±  3%   -3.83% (p=0.026 n=6)
GetUniqueSeriesKey/10_labels-4                                           551.6n ±  3%   520.6n ±  6%        ~ (p=0.065 n=6)
GetUniqueSeriesKey/20_labels-4                                           1.324µ ±  3%   1.256µ ±  2%   -5.14% (p=0.002 n=6)
GetUniqueSeriesKey/50_labels-4                                           3.554µ ±  2%   3.464µ ±  4%        ~ (p=0.132 n=6)
BucketCache_ConcurrentOperations-4                                       178.0µ ±  3%   101.7µ ±  3%  -42.83% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4         2.289µ ±  4%   2.353µ ± 12%        ~ (p=0.093 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4        39.41µ ±  6%   39.54µ ±  6%        ~ (p=0.589 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4       165.2µ ±  5%   161.2µ ±  6%        ~ (p=0.310 n=6)
geomean                                                                  36.45µ         27.38µ        -24.87%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.290 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.485 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.06Ki ± 0%  -30.71% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.8Ki ± 0%   287.3Ki ± 0%  -24.54% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.730Mi ± 1%   2.844Mi ± 0%  -23.77% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    41.28Mi ± 8%   32.97Mi ± 4%  -20.13% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.576Mi ± 0%   2.617Mi ± 1%  -26.82% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.310 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.937 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=1.000 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.87Mi ± 0%   69.90Mi ± 0%        ~ (p=0.394 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      245.9Ki ± 1%   210.2Ki ± 0%  -14.53% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.41Ki        37.88Ki        -6.25%
¹ all samples are equal

                                                                      │   baseline   │               current                │
                                                                      │  allocs/op   │  allocs/op   vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                               1.337k ± 0%   1.337k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/full_cache_miss-4                               23.00 ± 0%    23.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                            1.355k ± 0%   1.355k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_Put/small_result_1_series_100_values-4                        702.0 ± 0%    112.0 ± 0%  -84.05% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                     6541.0 ± 0%    623.0 ± 0%  -90.48% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    64.617k ± 0%   5.420k ± 0%  -91.61% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    645.16k ± 0%   53.18k ± 0%  -91.76% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     60594.0 ± 0%    674.5 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=1.000 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=1.000 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=0.165 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                  35.00 ± 0%    35.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                       3.365k ± 0%   1.379k ± 0%  -59.03% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4          25.00 ± 0%    25.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4         105.0 ± 0%    105.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4        205.0 ± 0%    205.0 ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                   335.6         187.5       -44.12%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5
                                                       │   baseline    │               current                │
                                                       │    sec/op     │    sec/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                       15.56m ±  3%    16.23m ±  4%   +4.31% (p=0.026 n=6)
CachedData_Clone_10kbuckets-4                             1.195m ± 23%    1.243m ±  4%        ~ (p=0.240 n=6)
FormulaEvaluator_10k_Series_300_Points-4                   3.780 ±  3%     3.810 ±  5%        ~ (p=0.589 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   79.31m ±  5%    79.61m ±  2%        ~ (p=0.937 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   998.9m ±  2%   1014.9m ±  4%        ~ (p=0.589 n=6)
FormulaEvaluator_10k_Series_Complex-4                      4.034 ±  1%     3.848 ±  3%   -4.62% (p=0.002 n=6)
FormulaEvaluator_Memory_Reuse-4                           43.86m ±  4%    43.73m ±  5%        ~ (p=1.000 n=6)
FormulaEvaluator_LookupBuilding-4                         195.8m ±  9%    211.2m ±  4%   +7.84% (p=0.009 n=6)
FormulaEvaluator_EvaluationOnly-4                          4.679 ±  3%     4.889 ±  3%   +4.48% (p=0.009 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      464.4µ ±  7%    151.4µ ± 14%  -67.39% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   22.257m ±  3%    7.303m ±  8%  -67.19% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             431.0µ ±  1%    429.3µ ±  3%        ~ (p=0.818 n=6)
geomean                                                   63.15m          53.18m        -15.78%

                                                       │    baseline    │               current               │
                                                       │      B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                       37.56Mi ±  2%   36.77Mi ± 4%        ~ (p=0.180 n=6)
CachedData_Clone_10kbuckets-4                             5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.494 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.180 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   67.35Mi ±  0%   67.35Mi ± 0%        ~ (p=0.589 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=0.937 n=6)
FormulaEvaluator_10k_Series_Complex-4                     834.5Mi ±  0%   834.5Mi ± 0%        ~ (p=0.065 n=6)
FormulaEvaluator_Memory_Reuse-4                           19.61Mi ±  0%   19.61Mi ± 0%        ~ (p=0.699 n=6)
FormulaEvaluator_LookupBuilding-4                         190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.916 n=6)
FormulaEvaluator_EvaluationOnly-4                         476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.121 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      268.7Ki ±  0%   197.3Ki ± 0%  -26.56% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   12.551Mi ± 11%   9.872Mi ± 6%  -21.35% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             416.9Ki ±  0%   415.7Ki ± 0%   -0.27% (p=0.015 n=6)
geomean                                                   37.07Mi         35.34Mi        -4.66%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.05k ± 0%        ~ (p=0.459 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.626 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%   -0.00% (p=0.045 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.903 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%   -0.00% (p=0.050 n=6)
FormulaEvaluator_Memory_Reuse-4                            436.9k ± 0%   436.9k ± 0%        ~ (p=0.305 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.907 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.468 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 0%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.257k ± 0%   1.168k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.432k ± 0%   3.332k ± 0%   -2.91% (p=0.002 n=6)
geomean                                                    368.6k        179.4k       -51.32%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   114.32m ± 1%   33.95m ± 1%  -70.30% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.01Mi ± 0%   54.45Mi ± 0%  -26.42% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.0k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


