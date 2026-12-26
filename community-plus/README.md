<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.157.2 (`d488844b8`), **now** is this fork, branch community-plus (`025ee0964`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/signoz/actions/runs/51978216511).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 109 ms | 92.9 ms | -15% |
| Server memory per request, typical | 3.4 MB | 1.4 MB | -59% |
| Failed requests | 0 | 0 |  |
| JavaScript on every page | 857.7 KB | 857.8 KB | +0% |
| Page load, typical page | 685 ms | 687 ms | +0% |

### Changes

- 🟢 less memory: `dashboards: list` 1.1 MB → 88.6 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.4 MB → 4.4 MB per request (-19%)
- 🟢 faster: `fields: log field names` 46.7 → 18.6 ms (-60%)
- 🟢 less memory: `fields: log field names` 1.3 MB → 196.8 KB per request (-85%)
- 🟢 less memory: `fields: values of service.name` 1.1 MB → 121.6 KB per request (-90%)
- 🟢 faster: `logs: attribute filter` 123 → 97.2 ms (-21%)
- 🟢 less memory: `logs: attribute filter` 3.0 MB → 2.0 MB per request (-33%)
- 🟢 less memory: `logs: count every 5 seconds` 9.0 MB → 7.5 MB per request (-17%)
- 🟢 less memory: `logs: count over time by service` 2.0 MB → 945.4 KB per request (-53%)
- 🟢 less memory: `logs: count over time, cached` 1.4 MB → 327.4 KB per request (-78%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.8 MB per request (-33%)
- 🟢 faster: `logs: rare text search` 59.0 → 42.7 ms (-28%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 368.7 KB per request (-75%)
- 🟢 less memory: `logs: text search` 2.9 MB → 1.9 MB per request (-34%)
- 🟢 less memory: `logs: top 100 users` 1.4 MB → 373.2 KB per request (-73%)
- 🟢 faster: `metrics: average CPU by pod` 144 → 119 ms (-17%)
- 🟢 less memory: `metrics: list names` 1.1 MB → 106.4 KB per request (-91%)
- 🟢 less memory: `metrics: request rate by route` 1.8 MB → 807.3 KB per request (-56%)
- 🟢 less memory: `metrics: request rate, cached` 1.4 MB → 328.3 KB per request (-77%)
- 🟢 faster: `services: list` 194 → 167 ms (-14%)
- and 13 more

### ⚠️ Worth a look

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
| dashboards: panel with 4 queries | 786 | 734 | -7% | 930 | 889 | 5.4 MB | 4.4 MB | 0 |  |
| traces: flame graph, 5000 spans | 593 | 587 | -1% | 694 | 662 | 40.3 MB | 40.3 MB | 0 |  |
| traces: open 5000-span trace | 825 | 575 | -30% | 917 | 640 | 120.4 MB | 105.8 MB | 0 | 🟢 faster |
| metrics: request rate by route | 366 | 368 | +1% | 446 | 449 | 1.8 MB | 807.3 KB | 0 |  |
| logs: text search | 281 | 258 | -8% | 325 | 350 | 2.9 MB | 1.9 MB | 0 |  |
| logs: newest 1000 | 281 | 278 | -1% | 339 | 350 | 16.6 MB | 16.3 MB | 0 |  |
| logs: count every 5 seconds | 245 | 227 | -7% | 311 | 322 | 9.0 MB | 7.5 MB | 0 |  |
| logs: count over time by service | 189 | 179 | -6% | 255 | 263 | 2.0 MB | 945.4 KB | 0 |  |
| traces: newest 100 spans | 221 | 197 | -11% | 279 | 258 | 4.7 MB | 3.7 MB | 0 |  |
| logs: newest 100 | 205 | 202 | -1% | 285 | 256 | 2.7 MB | 1.8 MB | 0 |  |
| logs: top 100 users | 162 | 143 | -12% | 225 | 220 | 1.4 MB | 373.2 KB | 0 |  |
| services: list | 194 | 167 | -14% | 239 | 215 | 2.4 MB | 1.4 MB | 0 | 🟢 faster |
| traces: failed spans | 182 | 146 | -20% | 210 | 181 | 5.8 MB | 5.0 MB | 0 | 🟢 faster |
| metrics: average CPU by pod | 144 | 119 | -17% | 172 | 142 | 11.9 MB | 10.2 MB | 0 | 🟢 faster |
| traces: open small trace | 106 | 104 | -2% | 132 | 134 | 1.3 MB | 306.1 KB | 0 |  |
| traces: p99 over time by service | 111 | 97.6 | -12% | 143 | 129 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| logs: attribute filter | 123 | 97.2 | -21% | 169 | 124 | 3.0 MB | 2.0 MB | 0 | 🟢 faster |
| logs: rare text search | 59.0 | 42.7 | -28% | 77.1 | 56.3 | 1.4 MB | 368.7 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 22.5 | 20.7 | -8% | 32.1 | 29.9 | 1.4 MB | 328.3 KB | 0 |  |
| fields: log field names | 46.7 | 18.6 | -60% | 62.3 | 27.6 | 1.3 MB | 196.8 KB | 0 | 🟢 faster |
| fields: values of service.name | 17.8 | 16.4 | -8% | 26.0 | 25.1 | 1.1 MB | 121.6 KB | 0 |  |
| metrics: list names | 10.0 | 8.8 | -12% | 17.3 | 15.1 | 1.1 MB | 106.4 KB | 0 |  |
| dashboards: list | 4.9 | 4.6 | -6% | 12.5 | 11.6 | 1.1 MB | 88.6 KB | 0 |  |
| logs: count over time, cached | 5.4 | 3.6 | -34% | 12.6 | 11.6 | 1.4 MB | 327.4 KB | 0 |  |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 241 ms | 240 ms | -0% |  |
| Peak memory | 433.1 MB | 445.6 MB | +3% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 500,000 (20,237/s) |  |  |
| Stored metrics |  | 408,000 (148,074/s) |  |  |
| Stored traces |  | 205,529 (33,693/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51978216511/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51978216511/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51978216511/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51978216511/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51978216511/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51978216511/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: 794299f53c7887d4082b13f7654f5158200fd42a
Type: cpu
Time: 2026-12-26 17:00:03 UTC
Duration: 216s, Total samples = 139.34s (64.51%)
Showing nodes accounting for 43.64s, 31.32% of 139.34s total
Dropped 2908 nodes (cum <= 0.70s)
Showing top 25 nodes out of 490
      flat  flat%   sum%        cum   cum%
     5.67s  4.07%  4.07%      5.67s  4.07%  internal/runtime/syscall/linux.Syscall6
     4.92s  3.53%  7.60%      4.92s  3.53%  runtime.memmove
     4.75s  3.41% 11.01%      6.72s  4.82%  runtime.tryDeferToSpanScan
     2.51s  1.80% 12.81%      5.20s  3.73%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     1.99s  1.43% 14.24%      5.93s  4.26%  runtime.scanObject
     1.70s  1.22% 15.46%      1.70s  1.22%  runtime.memclrNoHeapPointers
     1.67s  1.20% 16.66%      2.11s  1.51%  runtime.step
     1.47s  1.05% 17.71%      1.47s  1.05%  internal/runtime/maps.memHashAES
     1.44s  1.03% 18.75%      1.49s  1.07%  internal/runtime/gc/scan.scanSpanPackedAVX512
     1.37s  0.98% 19.73%      1.39s     1%  encoding/json/internal/jsonwire.ConsumeSimpleString
     1.36s  0.98% 20.70%      2.54s  1.82%  runtime.mallocgcSmallScanNoHeaderSC2
     1.32s  0.95% 21.65%      1.99s  1.43%  internal/runtime/maps.(*Iter).Next
     1.31s  0.94% 22.59%      4.10s  2.94%  text/tabwriter.(*Writer).Write
     1.20s  0.86% 23.45%      1.65s  1.18%  internal/sync.(*Mutex).Unlock
     1.19s  0.85% 24.31%      1.40s  1.00%  runtime.typePointers.next
     1.18s  0.85% 25.15%      1.80s  1.29%  runtime.gcmarknewobject
     1.07s  0.77% 25.92%     15.59s 11.19%  runtime.mallocgc
     1.02s  0.73% 26.65%      1.02s  0.73%  runtime.futex
     0.97s   0.7% 27.35%      1.99s  1.43%  runtime.mallocgcTinySC2
     0.97s   0.7% 28.05%      0.97s   0.7%  runtime.spanClass.sizeclass (inline)
     0.95s  0.68% 28.73%      3.74s  2.68%  runtime.pcvalue
     0.94s  0.67% 29.40%      1.76s  1.26%  regexp.(*Regexp).tryBacktrack
     0.93s  0.67% 30.07%      2.22s  1.59%  runtime.mallocgcSmallScanNoHeaderSC5
     0.87s  0.62% 30.69%      1.97s  1.41%  internal/sync.(*Mutex).lockSlow
     0.87s  0.62% 31.32%      0.87s  0.62%  runtime.procyieldAsm
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: 794299f53c7887d4082b13f7654f5158200fd42a
Type: alloc_space
Time: 2026-12-26 17:01:25 UTC
Showing nodes accounting for 18492.56MB, 68.53% of 26985.96MB total
Dropped 1783 nodes (cum <= 134.93MB)
Showing top 25 nodes out of 262
      flat  flat%   sum%        cum   cum%
 1667.78MB  6.18%  6.18%  1667.78MB  6.18%  reflect.growslice
 1616.48MB  5.99% 12.17%  2441.61MB  9.05%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
 1372.56MB  5.09% 17.26%  1372.56MB  5.09%  bytes.Clone (inline)
 1359.77MB  5.04% 22.30%  2152.98MB  7.98%  encoding/json/jsontext.(*encoderState).reformatObject
 1150.22MB  4.26% 26.56%  1150.22MB  4.26%  reflect.unsafe_New
 1107.26MB  4.10% 30.66%  1255.27MB  4.65%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.plainObject
 1085.32MB  4.02% 34.68%  8587.76MB 31.82%  github.com/json-iterator/go.(*frozenConfig).Marshal
  853.50MB  3.16% 37.85%   853.50MB  3.16%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
  746.68MB  2.77% 40.61%   814.18MB  3.02%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).NestedMap
  687.99MB  2.55% 43.16%   687.99MB  2.55%  github.com/json-iterator/go.(*Stream).Write
  667.90MB  2.47% 45.64%   667.90MB  2.47%  github.com/json-iterator/go.(*Stream).WriteStringWithHTMLEscaped
  617.01MB  2.29% 47.92%   623.69MB  2.31%  regexp.(*Regexp).replaceAll
  616.79MB  2.29% 50.21%  2153.49MB  7.98%  encoding/json/jsontext.(*encoderState).reformatValue
  611.17MB  2.26% 52.47%   611.17MB  2.26%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath
  578.30MB  2.14% 54.62%   622.82MB  2.31%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
  523.41MB  1.94% 56.56%  1183.62MB  4.39%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
  467.51MB  1.73% 58.29%   718.52MB  2.66%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
  413.97MB  1.53% 59.82%  1297.12MB  4.81%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
  374.09MB  1.39% 61.21%   881.18MB  3.27%  github.com/SigNoz/signoz/pkg/types/telemetrystoretypes.JSONValue.Flatten
  372.02MB  1.38% 62.59%   512.03MB  1.90%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
  345.68MB  1.28% 63.87%   345.68MB  1.28%  github.com/json-iterator/go.(*Stream).WriteString
     324MB  1.20% 65.07%   640.19MB  2.37%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*String).Row (partial-inline)
  316.19MB  1.17% 66.24%   316.19MB  1.17%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
  313.43MB  1.16% 67.40%   313.43MB  1.16%  github.com/klauspost/compress/flate.newFastEnc
  303.54MB  1.12% 68.53%  1346.22MB  4.99%  github.com/json-iterator/go.(*sortKeysMapEncoder).Encode
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51978216511/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51978216511/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(mapContains(resources_string, ?), resources_string[?], N` | 422 | 186.8 | 481.8 | 15% | 580,000 | 12.8 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 164 | 388.4 | 715.6 | 12% | 391,824 | 52.1 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 321 | 169.7 | 226 | 10% | 709,429 | 26.2 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 412 | 112.5 | 218.4 | 9% | 72,031 | 21.8 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 967 | 37.9 | 212.4 | 7% | 96,460 | 24.9 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 425 | 84.2 | 256.8 | 7% | 345,529 | 16.2 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 71 | 452.9 | 530.5 | 6% | 124,345 | 152.8 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_KEY_0_user.id', count() AS __result_0 FROM signoz_logs.di` | 227 | 131 | 199.7 | 6% | 580,000 | 4.2 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 185 | 144.4 | 201.4 | 5% | 438,979 | 44.5 MB |
| `SELECT tag_key, tag_type, tag_data_type, max(priority) as priority FROM ( SELECT name AS tag_key, ? AS tag_type, lower(datatype) AS tag_data_type, ? AS priority` | 1839 | 12 | 17 | 4% | 7 | 104.1 KB |
| `SELECT metric_name, temporality, any(type) AS type, argMax(is_monotonic, unix_milli) as is_monotonic FROM signoz_metrics.distributed_time_series_v4 WHERE metric` | 2110 | 10.1 | 17 | 4% | 6,800 | 59.4 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 249 | 85.5 | 111.8 | 4% | 203,484 | 16.4 MB |
| `SELECT DISTINCT metric_name FROM signoz_metrics.distributed_time_series_v4 WHERE unix_milli BETWEEN ? AND ? ORDER BY metric_name ASC LIMIT ?` | 3719 | 5.6 | 9 | 4% | 6,800 | 24.9 KB |
| `SELECT toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.name', quantile(?)(toFloat64(duration_nano)) AS __resul` | 219 | 91.5 | 123 | 4% | 345,721 | 1.1 MB |
| `WITH __resource_filter AS (SELECT fingerprint FROM signoz_logs.distributed_logs_v2_resource WHERE (simpleJSONExtractString(labels, ?) = ? AND labels LIKE ? AND ` | 367 | 54.5 | 71.7 | 4% | 105,346 | 8.2 MB |

</details>


### Frontend

| Size, compressed | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Loaded on every page | 857.7 KB | 857.8 KB | +0% |
| All JavaScript | 5.8 MB | 5.8 MB | +0% |
| All CSS | 248.9 KB | 248.9 KB | +0% |

<details><summary>Largest JavaScript files</summary>

| File | Before | Now |
| --- | ---: | ---: |
| setup.js | 823.7 KB | 823.7 KB |
| registry.js | 230.4 KB | 230.4 KB |
| yAxisConfig.js | 138.6 KB | 138.6 KB |
| index.js | 137.8 KB | 137.8 KB |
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
| traces | 1052 | 1036 | 191 | 197 | 52.3 MB | 250 |  |
| logs | 1024 | 1004 | 110 | 111 | 37.3 MB | 250 |  |
| alerts | 848 | 876 | 82 | 84 | 29.8 MB | 183 |  |
| trace-details | 732 | 728 | 175 | 164 | 54.4 MB | 209 |  |
| metrics | 700 | 688 | 57 | 80 | 27.6 MB | 166 |  |
| dashboards | 596 | 680 | 101 | 86 | 26.7 MB | 121 |  |
| home | 676 | 664 | 74 | 65 | 23.8 MB | 117 |  |
| service-details | 432 | 420 | 178 | 206 | 36.6 MB | 232 |  |
| services | 408 | 396 | 127 | 103 | 18.2 MB | 87 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51978216511/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51978216511/browser-logs.png)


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
Compress/300_bytes-4       140238.5n ± 16%   313.4n ±  1%  -99.78% (p=0.002 n=6)
Compress/20000_bytes-4       173.49µ ± 36%   21.31µ ±  1%  -87.72% (p=0.002 n=6)
Compress/1000000_bytes-4      2.053m ± 36%   1.535m ± 14%  -25.25% (p=0.002 n=6)
geomean                       368.3µ         21.72µ        -94.10%

                         │    baseline    │              current               │
                         │      B/op      │    B/op      vs base               │
Compress/300_bytes-4       1076777.0 ± 0%   464.0 ±  0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076781.5 ± 0%   497.0 ± 13%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076900.0 ± 0%   598.5 ±  2%  -99.94% (p=0.002 n=6)
geomean                      1.027Mi        516.8        -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │  baseline   │               current               │
                                                                      │   sec/op    │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                              329.0µ ± 1%   329.8µ ±  0%        ~ (p=0.065 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.658µ ± 9%   1.607µ ±  1%        ~ (p=0.818 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                           332.8µ ± 2%   332.5µ ±  9%        ~ (p=0.818 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      68.57µ ± 0%   25.85µ ± 17%  -62.29% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    671.6µ ± 1%   246.5µ ±  1%  -63.31% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    6.633m ± 0%   2.413m ±  1%  -63.62% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    70.79m ± 2%   27.30m ±  1%  -61.43% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     6.268m ± 0%   1.801m ±  1%  -71.26% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           689.5µ ± 1%   686.5µ ±  0%   -0.44% (p=0.009 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          10.55m ± 0%   10.45m ±  1%   -1.02% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         54.85m ± 1%   54.18m ±  0%   -1.22% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   77.50m ± 1%   77.29m ±  4%        ~ (p=0.699 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4              90.44n ± 1%   87.09n ±  1%   -3.70% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4         83.67n ± 0%   83.38n ±  1%        ~ (p=0.143 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4          137.8n ± 0%   134.3n ±  1%   -2.54% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                709.5n ± 1%   689.3n ±  1%   -2.84% (p=0.002 n=6)
GetUniqueSeriesKey/1_label-4                                            71.22n ± 0%   69.97n ±  3%        ~ (p=0.065 n=6)
GetUniqueSeriesKey/5_labels-4                                           237.0n ± 0%   240.8n ±  1%   +1.60% (p=0.002 n=6)
GetUniqueSeriesKey/10_labels-4                                          668.4n ± 1%   648.8n ±  1%   -2.93% (p=0.002 n=6)
GetUniqueSeriesKey/20_labels-4                                          1.694µ ± 1%   1.669µ ±  0%   -1.48% (p=0.002 n=6)
GetUniqueSeriesKey/50_labels-4                                          4.561µ ± 0%   4.519µ ±  1%   -0.93% (p=0.002 n=6)
BucketCache_ConcurrentOperations-4                                      185.5µ ± 3%   126.8µ ±  4%  -31.67% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        2.485µ ± 3%   2.266µ ±  1%   -8.83% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       61.11µ ± 2%   59.11µ ±  2%   -3.27% (p=0.004 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      327.8µ ± 1%   324.4µ ±  3%        ~ (p=0.065 n=6)
geomean                                                                 46.37µ        36.60µ        -21.07%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.981 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.223 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.07Ki ± 0%  -30.70% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.7Ki ± 0%   287.4Ki ± 0%  -24.50% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.739Mi ± 1%   2.843Mi ± 0%  -23.97% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    41.28Mi ± 4%   32.79Mi ± 3%  -20.57% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.568Mi ± 1%   2.621Mi ± 1%  -26.54% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=1.000 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.818 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=0.065 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.89Mi ± 0%   69.92Mi ± 0%        ~ (p=0.937 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      246.0Ki ± 0%   210.2Ki ± 0%  -14.54% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.41Ki        37.88Ki        -6.26%
¹ all samples are equal

                                                                      │   baseline   │               current                │
                                                                      │  allocs/op   │  allocs/op   vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                               1.337k ± 0%   1.337k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/full_cache_miss-4                               23.00 ± 0%    23.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                            1.355k ± 0%   1.355k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_Put/small_result_1_series_100_values-4                        702.0 ± 0%    112.0 ± 0%  -84.05% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                     6541.0 ± 0%    623.0 ± 0%  -90.48% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    64.618k ± 0%   5.421k ± 0%  -91.61% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    645.16k ± 0%   53.18k ± 0%  -91.76% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     60594.0 ± 0%    675.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.706 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=0.082 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%        ~ (p=0.697 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                  35.00 ± 0%    35.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                       3.365k ± 0%   1.380k ± 0%  -58.99% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4          25.00 ± 0%    25.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4         105.0 ± 0%    105.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4        205.0 ± 0%    205.0 ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                   335.6         187.5       -44.12%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5
                                                       │   baseline   │               current               │
                                                       │    sec/op    │    sec/op     vs base               │
CachedData_JSONMarshal_10kbuckets-4                       25.37m ± 3%   24.99m ±  5%        ~ (p=0.394 n=6)
CachedData_Clone_10kbuckets-4                             1.590m ± 2%   1.620m ± 14%   +1.87% (p=0.015 n=6)
FormulaEvaluator_10k_Series_300_Points-4                   5.722 ± 1%    5.654 ±  1%   -1.19% (p=0.041 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   88.27m ± 4%   89.30m ±  2%        ~ (p=0.937 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    1.267 ± 2%    1.253 ±  3%        ~ (p=0.180 n=6)
FormulaEvaluator_10k_Series_Complex-4                      5.887 ± 1%    5.821 ±  3%        ~ (p=0.180 n=6)
FormulaEvaluator_Memory_Reuse-4                           45.63m ± 2%   45.52m ±  1%        ~ (p=1.000 n=6)
FormulaEvaluator_LookupBuilding-4                         219.5m ± 1%   218.6m ±  1%        ~ (p=0.394 n=6)
FormulaEvaluator_EvaluationOnly-4                          7.583 ± 1%    7.638 ±  1%        ~ (p=0.240 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      534.6µ ± 3%   188.9µ ±  3%  -64.66% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   24.824m ± 6%   9.120m ±  1%  -63.26% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             543.2µ ± 0%   527.2µ ±  2%   -2.95% (p=0.002 n=6)
geomean                                                   81.29m        68.29m        -15.98%

                                                       │   baseline    │               current               │
                                                       │     B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                      38.28Mi ±  6%   37.15Mi ± 9%        ~ (p=0.784 n=6)
CachedData_Clone_10kbuckets-4                            5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.275 n=6)
FormulaEvaluator_10k_Series_300_Points-4                 674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.461 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  67.35Mi ±  0%   67.35Mi ± 0%        ~ (p=0.132 n=6)
FormulaEvaluator_5k_Series_300_Points-4                  336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=1.000 n=6)
FormulaEvaluator_10k_Series_Complex-4                    834.5Mi ±  0%   834.5Mi ± 0%   -0.00% (p=0.015 n=6)
FormulaEvaluator_Memory_Reuse-4                          19.61Mi ±  0%   19.61Mi ± 0%        ~ (p=0.699 n=6)
FormulaEvaluator_LookupBuilding-4                        190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.130 n=6)
FormulaEvaluator_EvaluationOnly-4                        476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.275 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     268.9Ki ±  0%   197.3Ki ± 0%  -26.63% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   12.09Mi ± 11%   10.12Mi ± 3%  -16.28% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            416.6Ki ±  1%   415.1Ki ± 1%        ~ (p=0.065 n=6)
geomean                                                  37.01Mi         35.44Mi        -4.25%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.06k ± 0%        ~ (p=0.779 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.416 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%        ~ (p=0.807 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.857 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.600 n=6)
FormulaEvaluator_Memory_Reuse-4                            437.0k ± 0%   436.9k ± 0%        ~ (p=0.957 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.203 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.567 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4261.0 ± 0%    140.0 ± 1%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.252k ± 0%   1.174k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.433k ± 0%   3.333k ± 0%   -2.91% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.30%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   157.33m ± 7%   45.36m ± 1%  -71.17% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.01Mi ± 0%   54.46Mi ± 0%  -26.42% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.0k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


