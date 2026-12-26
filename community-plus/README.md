<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.157.2 (`d488844b8`), **now** is this fork, branch community-plus (`2a99e68dc`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/signoz/actions/runs/51995598694).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 79.5 ms | 68.5 ms | -14% |
| Server memory per request, typical | 3.4 MB | 1.4 MB | -60% |
| Failed requests | 0 | 0 |  |
| JavaScript on every page | 857.7 KB | 858.2 KB | +0% |
| Page load, typical page | 686 ms | 676 ms | -1% |

### ❌ Problems

- `logs: attribute filter` returns **different data** than the baseline
- `logs: newest 100` returns **different data** than the baseline
- `logs: newest 1000` returns **different data** than the baseline
- `logs: text search` returns **different data** than the baseline

### Changes

- 🟢 less memory: `dashboards: list` 1.1 MB → 88.8 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.3 MB → 4.2 MB per request (-21%)
- 🟢 faster: `fields: log field names` 36.8 → 14.4 ms (-61%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 202.9 KB per request (-85%)
- 🟢 less memory: `fields: values of service.name` 1.1 MB → 121.0 KB per request (-90%)
- 🟢 faster: `logs: attribute filter` 91.2 → 67.2 ms (-26%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-35%)
- 🟢 less memory: `logs: count every 5 seconds` 9.1 MB → 7.5 MB per request (-18%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 866.4 KB per request (-57%)
- 🟢 less memory: `logs: count over time, cached` 1.5 MB → 349.8 KB per request (-77%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.8 MB per request (-35%)
- 🟢 faster: `logs: rare text search` 44.7 → 30.4 ms (-32%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 368.0 KB per request (-75%)
- 🟢 less memory: `logs: text search` 2.9 MB → 1.9 MB per request (-34%)
- 🟢 less memory: `logs: top 100 users` 1.4 MB → 328.6 KB per request (-76%)
- 🟢 less memory: `metrics: average CPU by pod` 11.9 MB → 10.0 MB per request (-16%)
- 🟢 less memory: `metrics: list names` 1.1 MB → 100.8 KB per request (-91%)
- 🟢 less memory: `metrics: request rate by route` 1.8 MB → 756.9 KB per request (-59%)
- 🟢 less memory: `metrics: request rate, cached` 1.4 MB → 352.3 KB per request (-76%)
- 🟢 less memory: `services: list` 2.3 MB → 1.3 MB per request (-45%)
- and 9 more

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
| dashboards: panel with 4 queries | 560 | 536 | -4% | 715 | 634 | 5.3 MB | 4.2 MB | 0 |  |
| traces: flame graph, 5000 spans | 490 | 496 | +1% | 566 | 583 | 40.7 MB | 39.5 MB | 0 |  |
| traces: open 5000-span trace | 603 | 504 | -16% | 681 | 568 | 120.6 MB | 107.0 MB | 0 |  |
| metrics: request rate by route | 289 | 288 | -0% | 375 | 350 | 1.8 MB | 756.9 KB | 0 |  |
| logs: count every 5 seconds | 166 | 173 | +4% | 212 | 238 | 9.1 MB | 7.5 MB | 0 |  |
| logs: text search | 209 | 181 | -13% | 269 | 224 | 2.9 MB | 1.9 MB | 0 |  |
| logs: newest 1000 | 189 | 178 | -6% | 228 | 215 | 17.0 MB | 16.3 MB | 0 |  |
| logs: top 100 users | 105 | 118 | +12% | 155 | 185 | 1.4 MB | 328.6 KB | 0 |  |
| logs: count over time by service | 137 | 119 | -14% | 194 | 178 | 2.0 MB | 866.4 KB | 0 |  |
| logs: newest 100 | 134 | 127 | -5% | 161 | 156 | 2.7 MB | 1.8 MB | 0 |  |
| services: list | 121 | 113 | -6% | 153 | 135 | 2.3 MB | 1.3 MB | 0 |  |
| traces: newest 100 spans | 123 | 99.7 | -19% | 151 | 130 | 5.0 MB | 3.9 MB | 0 |  |
| traces: failed spans | 156 | 107 | -31% | 185 | 128 | 5.8 MB | 4.9 MB | 0 |  |
| traces: open small trace | 74.0 | 84.8 | +15% | 88.0 | 118 | 1.3 MB | 303.3 KB | 0 |  |
| metrics: average CPU by pod | 103 | 95.2 | -7% | 128 | 117 | 11.9 MB | 10.0 MB | 0 |  |
| traces: p99 over time by service | 74.0 | 59.4 | -20% | 95.8 | 102 | 2.3 MB | 1.2 MB | 0 |  |
| logs: attribute filter | 91.2 | 67.2 | -26% | 111 | 83.3 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| logs: rare text search | 44.7 | 30.4 | -32% | 62.1 | 39.5 | 1.4 MB | 368.0 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 17.4 | 15.8 | -9% | 24.3 | 26.6 | 1.4 MB | 352.3 KB | 0 |  |
| fields: log field names | 36.8 | 14.4 | -61% | 48.7 | 21.8 | 1.3 MB | 202.9 KB | 0 | 🟢 faster |
| fields: values of service.name | 13.7 | 12.6 | -8% | 19.4 | 18.5 | 1.1 MB | 121.0 KB | 0 |  |
| metrics: list names | 8.0 | 7.2 | -10% | 13.9 | 12.7 | 1.1 MB | 100.8 KB | 0 |  |
| dashboards: list | 4.3 | 4.4 | +3% | 10.2 | 10.1 | 1.1 MB | 88.8 KB | 0 |  |
| logs: count over time, cached | 4.2 | 2.7 | -35% | 10.3 | 9.4 | 1.5 MB | 349.8 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 123 ms | 124 ms | +1% |  |
| Peak memory | 434.4 MB | 424.9 MB | -2% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (50,444/s) |  |  |
| Stored metrics |  | 408,000 (176,526/s) |  |  |
| Stored traces |  | 205,529 (47,214/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51995598694/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51995598694/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51995598694/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51995598694/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51995598694/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51995598694/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: a0828bd0558740f1944b0b704d2369c2cd403fb1
Type: cpu
Time: 2026-12-26 19:22:42 UTC
Duration: 216s, Total samples = 146s (67.59%)
Showing nodes accounting for 44.27s, 30.32% of 146s total
Dropped 2927 nodes (cum <= 0.73s)
Showing top 25 nodes out of 504
      flat  flat%   sum%        cum   cum%
     5.64s  3.86%  3.86%      5.64s  3.86%  internal/runtime/syscall/linux.Syscall6
     4.80s  3.29%  7.15%      4.80s  3.29%  runtime.memmove
     3.94s  2.70%  9.85%      6.26s  4.29%  runtime.tryDeferToSpanScan
     3.40s  2.33% 12.18%      6.81s  4.66%  runtime.scanObject
     2.51s  1.72% 13.90%      5.66s  3.88%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     2.21s  1.51% 15.41%      2.24s  1.53%  internal/runtime/gc/scan.scanSpanPackedAVX512
     1.84s  1.26% 16.67%      2.24s  1.53%  runtime.step
     1.70s  1.16% 17.84%      1.70s  1.16%  internal/runtime/maps.memHashAES
     1.51s  1.03% 18.87%      2.22s  1.52%  internal/sync.(*Mutex).Unlock
     1.51s  1.03% 19.90%      1.51s  1.03%  runtime.memclrNoHeapPointers
     1.47s  1.01% 20.91%      1.47s  1.01%  runtime.spanClass.sizeclass (inline)
     1.20s  0.82% 21.73%      1.86s  1.27%  internal/runtime/maps.(*Iter).Next
     1.15s  0.79% 22.52%      1.15s  0.79%  runtime.futex
     1.12s  0.77% 23.29%      2.49s  1.71%  runtime.mallocgcSmallScanNoHeaderSC2
     1.07s  0.73% 24.02%      2.27s  1.55%  internal/sync.(*Mutex).lockSlow
        1s  0.68% 24.71%      3.34s  2.29%  text/tabwriter.(*Writer).Write
     0.98s  0.67% 25.38%      3.79s  2.60%  runtime.pcvalue
     0.96s  0.66% 26.03%      3.23s  2.21%  internal/sync.(*Mutex).Lock
     0.95s  0.65% 26.68%      2.01s  1.38%  runtime.scanObjectsSmall
     0.91s  0.62% 27.31%      0.91s  0.62%  github.com/klauspost/compress/flate.hashLen (inline)
     0.90s  0.62% 27.92%      0.91s  0.62%  encoding/json/internal/jsonwire.ConsumeSimpleString (inline)
     0.89s  0.61% 28.53%      0.89s  0.61%  runtime.procyieldAsm
     0.88s   0.6% 29.14%      2.13s  1.46%  runtime.mallocgcSmallScanNoHeaderSC5
     0.88s   0.6% 29.74%      2.79s  1.91%  runtime.sweepone
     0.85s  0.58% 30.32%      3.60s  2.47%  encoding/json/jsontext.(*encoderState).reformatObject
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: a0828bd0558740f1944b0b704d2369c2cd403fb1
Type: alloc_space
Time: 2026-12-26 19:24:01 UTC
Showing nodes accounting for 22506.47MB, 68.71% of 32757.25MB total
Dropped 1834 nodes (cum <= 163.79MB)
Showing top 25 nodes out of 262
      flat  flat%   sum%        cum   cum%
 2020.54MB  6.17%  6.17%  3044.06MB  9.29%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
 1877.98MB  5.73% 11.90%  1877.98MB  5.73%  bytes.Clone (inline)
 1805.67MB  5.51% 17.41%  1805.67MB  5.51%  reflect.growslice
    1780MB  5.43% 22.85%  2979.53MB  9.10%  encoding/json/jsontext.(*encoderState).reformatObject
 1507.75MB  4.60% 27.45%  1507.75MB  4.60%  reflect.unsafe_New
 1296.49MB  3.96% 31.41% 10881.79MB 33.22%  github.com/json-iterator/go.(*frozenConfig).Marshal
 1218.29MB  3.72% 35.13%  1395.80MB  4.26%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
 1026.66MB  3.13% 38.26%  1026.66MB  3.13%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
 1000.06MB  3.05% 41.31%  2980.04MB  9.10%  encoding/json/jsontext.(*encoderState).reformatValue
  773.51MB  2.36% 43.68%   773.51MB  2.36%  regexp.(*Regexp).replaceAll
  771.68MB  2.36% 46.03%   840.69MB  2.57%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
  767.88MB  2.34% 48.38%   767.88MB  2.34%  github.com/json-iterator/go.(*Stream).Write
  748.28MB  2.28% 50.66%   748.28MB  2.28%  github.com/json-iterator/go.(*Stream).WriteStringWithHTMLEscaped
  717.33MB  2.19% 52.85%   786.91MB  2.40%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
  700.53MB  2.14% 54.99%  1745.86MB  5.33%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
  659.68MB  2.01% 57.00%   659.68MB  2.01%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
  607.19MB  1.85% 58.86%  1864.82MB  5.69%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
  513.53MB  1.57% 60.42%   710.54MB  2.17%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
  470.01MB  1.43% 61.86%   714.02MB  2.18%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
  428.60MB  1.31% 63.17%   981.70MB  3.00%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
  389.59MB  1.19% 64.36%   541.59MB  1.65%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.sanitizeValue
  367.51MB  1.12% 65.48%   731.74MB  2.23%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*String).Row (partial-inline)
  364.23MB  1.11% 66.59%   364.23MB  1.11%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
  348.54MB  1.06% 67.65%  1453.66MB  4.44%  github.com/json-iterator/go.(*sortKeysMapEncoder).Encode
  344.92MB  1.05% 68.71%   344.92MB  1.05%  github.com/klauspost/compress/flate.newFastEnc
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51995598694/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51995598694/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 594 | 123.8 | 287.7 | 15% | 500,000 | 12.7 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 197 | 319.9 | 534 | 13% | 391,824 | 52.9 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 475 | 105.8 | 138.9 | 10% | 590,252 | 25.3 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 503 | 86.7 | 186 | 9% | 58,708 | 22.7 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 1290 | 27.5 | 156 | 7% | 88,654 | 20.4 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 73 | 433.8 | 694 | 6% | 112,118 | 153.2 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 602 | 50.4 | 136.9 | 6% | 205,529 | 12.3 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 316 | 88.5 | 142 | 6% | 500,000 | 4.0 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 335 | 74.8 | 104 | 5% | 261,783 | 16.5 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 314 | 67.4 | 92 | 4% | 173,875 | 12.8 MB |
| `SELECT metric_name, temporality, any(type) AS type, argMax(is_monotonic, unix_milli) as is_monotonic FROM signoz_metrics.distributed_time_series_v4 WHERE metric` | 2487 | 8.4 | 16 | 4% | 6,800 | 59.4 KB |
| `SELECT tag_key, tag_type, tag_data_type, max(priority) as priority FROM ( SELECT name AS tag_key, ? AS tag_type, lower(datatype) AS tag_data_type, ? AS priority` | 2238 | 9 | 13 | 4% | 7 | 104.6 KB |
| `WITH __resource_filter AS (SELECT fingerprint FROM signoz_logs.distributed_logs_v2_resource WHERE (simpleJSONExtractString(labels, ?) = ? AND labels LIKE ? AND ` | 502 | 38.2 | 50 | 4% | 85,576 | 8.2 MB |
| `SELECT DISTINCT metric_name FROM signoz_metrics.distributed_time_series_v4 WHERE unix_milli BETWEEN ? AND ? ORDER BY metric_name ASC LIMIT ?` | 4254 | 4.3 | 7 | 4% | 6,800 | 24.9 KB |
| `SELECT toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.name', quantile(?)(toFloat64(duration_nano)) AS __resul` | 308 | 56.5 | 79.6 | 3% | 205,721 | 1.1 MB |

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
| traces | 1000 | 1084 | 150 | 177 | 54.2 MB | 250 |  |
| logs | 1000 | 1012 | 77 | 81 | 37.3 MB | 250 |  |
| alerts | 836 | 872 | 93 | 71 | 32.0 MB | 186 |  |
| trace-details | 700 | 716 | 149 | 151 | 55.8 MB | 209 |  |
| metrics | 692 | 708 | 63 | 56 | 29.9 MB | 168 |  |
| home | 668 | 656 | 59 | 61 | 24.0 MB | 116 |  |
| dashboards | 672 | 588 | 74 | 94 | 19.1 MB | 122 |  |
| service-details | 408 | 428 | 150 | 144 | 35.1 MB | 235 |  |
| services | 452 | 368 | 108 | 89 | 18.0 MB | 87 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51995598694/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51995598694/browser-logs.png)


### Go benchmarks

`~` means no statistically significant change.

<details><summary>benchstat</summary>

```
goos: linux
goarch: amd64
pkg: github.com/SigNoz/signoz/pkg/http/middleware
cpu: Intel(R) Xeon(R) 6975P-C
                         │    baseline     │               current               │
                         │     sec/op      │    sec/op     vs base               │
Compress/300_bytes-4       131852.0n ±  6%   313.8n ±  1%  -99.76% (p=0.002 n=6)
Compress/20000_bytes-4       201.91µ ± 16%   21.62µ ±  1%  -89.29% (p=0.002 n=6)
Compress/1000000_bytes-4      2.069m ±  1%   1.314m ± 13%  -36.49% (p=0.002 n=6)
geomean                       380.5µ         20.73µ        -94.55%

                         │    baseline    │              current               │
                         │      B/op      │    B/op      vs base               │
Compress/300_bytes-4       1076777.5 ± 0%   464.0 ±  0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076782.5 ± 0%   561.5 ± 11%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076904.0 ± 0%   583.0 ±  0%  -99.95% (p=0.002 n=6)
geomean                      1.027Mi        533.6        -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │  baseline   │               current               │
                                                                      │   sec/op    │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                              334.5µ ± 1%   327.4µ ±  0%   -2.11% (p=0.002 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.592µ ± 1%   1.597µ ±  1%        ~ (p=0.732 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                           333.0µ ± 0%   330.5µ ±  0%   -0.74% (p=0.002 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      68.72µ ± 1%   26.08µ ± 13%  -62.05% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    690.5µ ± 9%   243.8µ ±  1%  -64.69% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    6.625m ± 0%   2.396m ±  1%  -63.84% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    69.22m ± 2%   27.09m ±  3%  -60.87% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     6.244m ± 1%   1.816m ±  0%  -70.91% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           692.4µ ± 1%   685.5µ ±  1%   -0.99% (p=0.009 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          10.58m ± 1%   10.45m ±  0%   -1.28% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         55.10m ± 3%   54.26m ±  1%   -1.52% (p=0.009 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   78.03m ± 1%   77.43m ±  2%        ~ (p=0.093 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4              86.94n ± 1%   87.56n ±  1%   +0.71% (p=0.026 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4         81.08n ± 1%   81.99n ±  1%   +1.13% (p=0.013 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4          133.2n ± 1%   134.2n ±  0%        ~ (p=0.054 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                680.6n ± 1%   688.4n ±  1%   +1.15% (p=0.002 n=6)
GetUniqueSeriesKey/1_label-4                                            70.24n ± 1%   70.43n ±  0%   +0.27% (p=0.015 n=6)
GetUniqueSeriesKey/5_labels-4                                           233.2n ± 0%   231.2n ±  0%   -0.86% (p=0.002 n=6)
GetUniqueSeriesKey/10_labels-4                                          645.4n ± 1%   648.0n ±  1%        ~ (p=0.485 n=6)
GetUniqueSeriesKey/20_labels-4                                          1.655µ ± 0%   1.658µ ±  1%        ~ (p=0.366 n=6)
GetUniqueSeriesKey/50_labels-4                                          4.438µ ± 0%   4.438µ ±  0%        ~ (p=1.000 n=6)
BucketCache_ConcurrentOperations-4                                      186.2µ ± 3%   124.2µ ±  4%  -33.28% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        2.450µ ± 2%   2.370µ ±  1%   -3.27% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       59.94µ ± 1%   57.05µ ±  2%   -4.83% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      317.2µ ± 2%   314.0µ ±  2%   -0.99% (p=0.015 n=6)
geomean                                                                 45.77µ        36.39µ        -20.49%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=1.000 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.119 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.07Ki ± 0%  -30.70% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.6Ki ± 0%   287.5Ki ± 0%  -24.46% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.700Mi ± 1%   2.847Mi ± 0%  -23.04% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    42.08Mi ± 2%   32.53Mi ± 5%  -22.69% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.586Mi ± 1%   2.626Mi ± 0%  -26.77% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.225 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=1.000 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=0.065 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.90Mi ± 0%   69.89Mi ± 0%        ~ (p=1.000 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      245.5Ki ± 0%   210.2Ki ± 0%  -14.39% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.43Ki        37.87Ki        -6.32%
¹ all samples are equal

                                                                      │   baseline   │               current                │
                                                                      │  allocs/op   │  allocs/op   vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                               1.337k ± 0%   1.337k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/full_cache_miss-4                               23.00 ± 0%    23.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                            1.355k ± 0%   1.355k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_Put/small_result_1_series_100_values-4                        702.0 ± 0%    112.0 ± 0%  -84.05% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                     6541.0 ± 0%    623.0 ± 0%  -90.48% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    64.617k ± 0%   5.421k ± 0%  -91.61% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    645.16k ± 0%   53.18k ± 0%  -91.76% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     60594.5 ± 0%    675.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.288 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=0.123 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=0.675 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                  35.00 ± 0%    35.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                       3.366k ± 0%   1.380k ± 0%  -59.01% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4          25.00 ± 0%    25.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4         105.0 ± 0%    105.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4        205.0 ± 0%    205.0 ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                   335.6         187.5       -44.12%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5
                                                       │   baseline   │              current               │
                                                       │    sec/op    │   sec/op     vs base               │
CachedData_JSONMarshal_10kbuckets-4                       25.20m ± 4%   24.40m ± 3%        ~ (p=0.065 n=6)
CachedData_Clone_10kbuckets-4                             1.579m ± 2%   1.530m ± 2%   -3.11% (p=0.009 n=6)
FormulaEvaluator_10k_Series_300_Points-4                   5.587 ± 1%    5.528 ± 2%        ~ (p=0.065 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   92.60m ± 3%   88.05m ± 2%   -4.91% (p=0.026 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    1.240 ± 2%    1.240 ± 2%        ~ (p=0.699 n=6)
FormulaEvaluator_10k_Series_Complex-4                      5.797 ± 1%    5.774 ± 2%        ~ (p=0.310 n=6)
FormulaEvaluator_Memory_Reuse-4                           46.82m ± 3%   46.07m ± 1%   -1.61% (p=0.015 n=6)
FormulaEvaluator_LookupBuilding-4                         226.1m ± 4%   218.1m ± 2%        ~ (p=0.093 n=6)
FormulaEvaluator_EvaluationOnly-4                          7.466 ± 1%    7.486 ± 1%        ~ (p=0.240 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      538.9µ ± 3%   197.2µ ± 1%  -63.41% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   26.274m ± 5%   9.290m ± 4%  -64.64% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             540.1µ ± 1%   542.6µ ± 0%        ~ (p=0.132 n=6)
geomean                                                   81.77m        67.97m       -16.88%

                                                       │    baseline    │               current               │
                                                       │      B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                       38.28Mi ±  6%   35.82Mi ± 6%        ~ (p=0.065 n=6)
CachedData_Clone_10kbuckets-4                             5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.197 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.394 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   67.35Mi ±  0%   67.35Mi ± 0%        ~ (p=0.132 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=0.667 n=6)
FormulaEvaluator_10k_Series_Complex-4                     834.5Mi ±  0%   834.5Mi ± 0%        ~ (p=0.485 n=6)
FormulaEvaluator_Memory_Reuse-4                           19.61Mi ±  0%   19.61Mi ± 0%        ~ (p=0.394 n=6)
FormulaEvaluator_LookupBuilding-4                         190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.552 n=6)
FormulaEvaluator_EvaluationOnly-4                         476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.141 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      268.2Ki ±  0%   197.1Ki ± 0%  -26.50% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   13.665Mi ± 16%   9.955Mi ± 7%  -27.15% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             416.4Ki ±  0%   415.6Ki ± 0%   -0.19% (p=0.041 n=6)
geomean                                                   37.38Mi         35.28Mi        -5.61%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.05k ± 0%   -0.02% (p=0.035 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.667 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.104 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.372 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.459 n=6)
FormulaEvaluator_Memory_Reuse-4                            437.0k ± 0%   436.9k ± 0%   -0.00% (p=0.048 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.797 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.141 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 0%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.267k ± 0%   1.173k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.433k ± 0%   3.333k ± 0%   -2.91% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.30%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline    │              current               │
                             │    sec/op     │   sec/op     vs base               │
WaterfallFromStorableSpans-4   149.91m ± 11%   45.31m ± 8%  -69.77% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.02Mi ± 0%   54.46Mi ± 0%  -26.43% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.1k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


