<!-- community-bench -->
## Performance report

**Before** is the original SigNoz v0.157.2 (`d488844b8`), **now** is this fork, branch community-plus (`8dc06c39d`). Both ran on the same machine with the same data. [Full run, with interactive flame graphs in the artifacts](https://github.com/taha2samy-3/signoz/actions/runs/51988172755).

|  | Before | Now | Change |
| --- | ---: | ---: | ---: |
| Response time, typical request | 102 ms | 89.9 ms | -12% |
| Server memory per request, typical | 3.0 MB | 1.2 MB | -61% |
| Failed requests | 0 | 0 |  |
| JavaScript on every page | 857.7 KB | 858.2 KB | +0% |
| Page load, typical page | 1076 ms | 1054 ms | -2% |

### ❌ Problems

- `logs: newest 100` returns **different data** than the baseline
- `logs: newest 1000` returns **different data** than the baseline
- `logs: text search` returns **different data** than the baseline

### Changes

- 🟢 less memory: `dashboards: list` 1.1 MB → 88.0 KB per request (-92%)
- 🟢 less memory: `dashboards: panel with 4 queries` 5.4 MB → 4.1 MB per request (-24%)
- 🟢 faster: `fields: log field names` 33.4 → 17.1 ms (-49%)
- 🟢 less memory: `fields: log field names` 1.2 MB → 180.2 KB per request (-86%)
- 🟢 less memory: `fields: values of service.name` 1.1 MB → 121.0 KB per request (-90%)
- 🟢 faster: `logs: attribute filter` 64.6 → 48.9 ms (-24%)
- 🟢 less memory: `logs: attribute filter` 1.4 MB → 387.3 KB per request (-74%)
- 🟢 less memory: `logs: count every 5 seconds` 8.7 MB → 7.3 MB per request (-17%)
- 🟢 less memory: `logs: count over time by service` 1.9 MB → 951.7 KB per request (-52%)
- 🟢 faster: `logs: count over time, cached` 5.6 → 3.5 ms (-37%)
- 🟢 less memory: `logs: count over time, cached` 1.5 MB → 345.3 KB per request (-77%)
- 🟢 less memory: `logs: newest 100` 2.7 MB → 1.8 MB per request (-34%)
- 🟢 faster: `logs: rare text search` 60.2 → 43.1 ms (-28%)
- 🟢 less memory: `logs: rare text search` 1.4 MB → 368.0 KB per request (-75%)
- 🟢 less memory: `logs: text search` 2.9 MB → 2.0 MB per request (-31%)
- 🟢 less memory: `logs: top 100 users` 1.3 MB → 383.9 KB per request (-72%)
- 🟢 faster: `metrics: average CPU by pod` 153 → 132 ms (-14%)
- 🟢 less memory: `metrics: average CPU by pod` 11.9 MB → 10.1 MB per request (-15%)
- 🟢 less memory: `metrics: list names` 1.1 MB → 101.6 KB per request (-91%)
- 🟢 less memory: `metrics: request rate by route` 1.8 MB → 770.9 KB per request (-58%)
- and 14 more

### ⚠️ Worth a look

- logs: only 480,000 of 500,000 records were stored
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
| traces: flame graph, 5000 spans | 705 | 699 | -1% | 927 | 1133 | 40.3 MB | 40.2 MB | 0 |  |
| dashboards: panel with 4 queries | 853 | 874 | +2% | 1009 | 976 | 5.4 MB | 4.1 MB | 0 |  |
| metrics: request rate by route | 383 | 363 | -5% | 464 | 447 | 1.8 MB | 770.9 KB | 0 |  |
| logs: count every 5 seconds | 289 | 261 | -10% | 388 | 368 | 8.7 MB | 7.3 MB | 0 |  |
| logs: count over time by service | 222 | 231 | +4% | 346 | 332 | 1.9 MB | 951.7 KB | 0 |  |
| logs: text search | 266 | 247 | -7% | 339 | 312 | 2.9 MB | 2.0 MB | 0 |  |
| logs: newest 1000 | 261 | 263 | +1% | 315 | 309 | 16.8 MB | 16.2 MB | 0 |  |
| services: list | 234 | 218 | -7% | 310 | 308 | 2.4 MB | 1.4 MB | 0 |  |
| traces: newest 100 spans | 267 | 224 | -16% | 335 | 300 | 4.7 MB | 3.7 MB | 0 | 🟢 faster |
| logs: newest 100 | 194 | 194 | -0% | 268 | 262 | 2.7 MB | 1.8 MB | 0 |  |
| logs: top 100 users | 150 | 149 | -1% | 238 | 231 | 1.3 MB | 383.9 KB | 0 |  |
| traces: failed spans | 220 | 178 | -19% | 290 | 223 | 5.8 MB | 4.9 MB | 0 | 🟢 faster |
| traces: open 5000-span trace | 165 | 165 | -0% | 216 | 219 | 10.0 MB | 9.4 MB | 0 |  |
| metrics: average CPU by pod | 153 | 132 | -14% | 196 | 172 | 11.9 MB | 10.1 MB | 0 | 🟢 faster |
| traces: p99 over time by service | 135 | 118 | -12% | 169 | 166 | 2.3 MB | 1.2 MB | 0 | 🟢 faster |
| traces: open small trace | 95.0 | 94.1 | -1% | 132 | 131 | 1.3 MB | 292.6 KB | 0 |  |
| logs: attribute filter | 64.6 | 48.9 | -24% | 96.5 | 67.6 | 1.4 MB | 387.3 KB | 0 | 🟢 faster |
| logs: rare text search | 60.2 | 43.1 | -28% | 88.1 | 60.7 | 1.4 MB | 368.0 KB | 0 | 🟢 faster |
| metrics: request rate, cached | 23.7 | 22.0 | -7% | 34.4 | 32.2 | 1.4 MB | 343.2 KB | 0 |  |
| fields: values of service.name | 18.1 | 16.9 | -6% | 27.7 | 25.3 | 1.1 MB | 121.0 KB | 0 |  |
| fields: log field names | 33.4 | 17.1 | -49% | 47.3 | 25.0 | 1.2 MB | 180.2 KB | 0 | 🟢 faster |
| metrics: list names | 10.2 | 8.8 | -14% | 17.9 | 15.1 | 1.1 MB | 101.6 KB | 0 |  |
| dashboards: list | 4.1 | 3.5 | -13% | 11.5 | 10.4 | 1.1 MB | 88.0 KB | 0 |  |
| logs: count over time, cached | 5.6 | 3.5 | -37% | 13.0 | 10.2 | 1.5 MB | 345.3 KB | 0 | 🟢 faster |

| Server | Before | Now | Change |  |
| --- | ---: | ---: | ---: | ---: |
| Startup | 247 ms | 247 ms | +0% |  |
| Peak memory | 212.6 MB | 202.8 MB | -5% |  |
| Goroutines left after load | +0 | +0 |  |  |
| Stored logs |  | 480,000 (13,878/s) |  |  |
| Stored metrics |  | 408,000 (212,441/s) |  |  |
| Stored traces |  | 205,529 (30,330/s) |  |  |

<details><summary>Errors in the server log (3)</summary>

| Message | Count |
| --- | ---: |
| Failed to create directory for logging active queries | 3 |

</details>


### Where the server spends its time

**Server CPU time**

[![Server CPU time](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51988172755/server-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51988172755/server-cpu.png)

**Change from the baseline: red is more, blue is less**

[![Change from the baseline: red is more, blue is less](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51988172755/server-diff.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51988172755/server-diff.png)

**Server allocations**

[![Server allocations](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51988172755/server-mem.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51988172755/server-mem.png)

<details><summary>Functions that use the most CPU</summary>

```
File: server-current
Build ID: daadc88fb9919d7311ec20f1cced3422896b6f1f
Type: cpu
Time: 2026-12-26 18:25:45 UTC
Duration: 216.01s, Total samples = 121.04s (56.04%)
Showing nodes accounting for 38.71s, 31.98% of 121.04s total
Dropped 2812 nodes (cum <= 0.61s)
Showing top 25 nodes out of 471
      flat  flat%   sum%        cum   cum%
     7.58s  6.26%  6.26%      7.58s  6.26%  internal/runtime/syscall/linux.Syscall6
     3.24s  2.68%  8.94%      3.24s  2.68%  runtime.memmove
     2.73s  2.26% 11.19%      4.64s  3.83%  runtime.tryDeferToSpanScan
     1.91s  1.58% 12.77%      4.30s  3.55%  runtime.scanObjectsSmall
     1.80s  1.49% 14.26%      3.85s  3.18%  github.com/klauspost/compress/flate.(*fastEncL5).Encode
     1.58s  1.31% 15.57%      5.75s  4.75%  text/tabwriter.(*Writer).Write
     1.53s  1.26% 16.83%      2.05s  1.69%  runtime.step
     1.36s  1.12% 17.95%      5.17s  4.27%  runtime.scanObject
     1.30s  1.07% 19.03%      1.30s  1.07%  runtime.memclrNoHeapPointers
     1.22s  1.01% 20.03%      1.66s  1.37%  runtime.typePointers.next
     1.20s  0.99% 21.03%     10.60s  8.76%  runtime.mallocgc
     1.19s  0.98% 22.01%      2.04s  1.69%  regexp.(*Regexp).tryBacktrack
     1.19s  0.98% 22.99%      1.19s  0.98%  runtime.futex
     1.15s  0.95% 23.94%      3.83s  3.16%  runtime.pcvalue
     1.08s  0.89% 24.83%      1.08s  0.89%  internal/runtime/maps.memHashAES
     1.07s  0.88% 25.72%      1.07s  0.88%  runtime.procyieldAsm
     1.03s  0.85% 26.57%      1.04s  0.86%  encoding/json/internal/jsonwire.ConsumeSimpleString (inline)
     1.01s  0.83% 27.40%      1.62s  1.34%  runtime.mallocgcTinySC2
        1s  0.83% 28.23%      1.12s  0.93%  runtime.heapArenaOf (inline)
     0.95s  0.78% 29.02%      0.96s  0.79%  encoding/json/internal/jsonwire.ConsumeWhitespace (inline)
     0.85s   0.7% 29.72%      3.59s  2.97%  encoding/json/jsontext.(*encoderState).reformatObject
     0.84s  0.69% 30.41%      1.57s  1.30%  runtime.mallocgcSmallScanNoHeaderSC2
     0.65s  0.54% 30.95%     14.45s 11.94%  modernc.org/sqlite/lib._yy_reduce
     0.64s  0.53% 31.48%      0.64s  0.53%  runtime.typePointers.nextFast (inline)
     0.61s   0.5% 31.98%      1.24s  1.02%  runtime.mallocgcSmallScanNoHeaderSC5
```

</details>

<details><summary>Functions that allocate the most memory</summary>

```
File: server-current
Build ID: daadc88fb9919d7311ec20f1cced3422896b6f1f
Type: alloc_space
Time: 2026-12-26 18:27:07 UTC
Showing nodes accounting for 13.28GB, 69.33% of 19.15GB total
Dropped 1788 nodes (cum <= 0.10GB)
Showing top 25 nodes out of 280
      flat  flat%   sum%        cum   cum%
    1.38GB  7.18%  7.18%     2.05GB 10.72%  github.com/SigNoz/signoz/pkg/querier.readAsTimeSeries
    1.22GB  6.39% 13.57%     1.22GB  6.39%  bytes.Clone (inline)
    1.22GB  6.35% 19.93%     1.83GB  9.57%  encoding/json/jsontext.(*encoderState).reformatObject
    1.18GB  6.14% 26.07%     1.18GB  6.14%  reflect.growslice
    0.98GB  5.14% 31.21%     0.98GB  5.14%  reflect.unsafe_New
    0.96GB  5.01% 36.22%     0.96GB  5.01%  github.com/SigNoz/signoz/pkg/types/spantypes.NewWaterfallSpanFromMinimal
    0.71GB  3.70% 39.92%     5.43GB 28.33%  github.com/json-iterator/go.(*frozenConfig).Marshal
    0.61GB  3.18% 43.09%     0.61GB  3.18%  github.com/ClickHouse/ch-go/proto.(*ColStr).DecodeColumn
    0.55GB  2.85% 45.94%     0.58GB  3.05%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.TimeSeries.MarshalJSON
    0.50GB  2.63% 48.57%     0.51GB  2.64%  regexp.(*Regexp).replaceAll
    0.50GB  2.59% 51.16%     1.83GB  9.57%  encoding/json/jsontext.(*encoderState).reformatValue
    0.43GB  2.26% 53.42%     0.98GB  5.12%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.RawRow.MarshalJSON
    0.36GB  1.89% 55.31%     1.07GB  5.57%  github.com/SigNoz/signoz/pkg/querier.readAsRawSkipping
    0.32GB  1.69% 57.00%     0.44GB  2.32%  github.com/AfterShip/clickhouse-sql-parser/parser.(*Lexer).consumeToken
    0.28GB  1.46% 58.46%     0.28GB  1.46%  github.com/klauspost/compress/flate.newFastEnc (inline)
    0.24GB  1.26% 59.71%     0.24GB  1.26%  github.com/ClickHouse/clickhouse-go/v2/lib/chcol.(*JSON).SetValueAtPath (inline)
    0.24GB  1.24% 60.95%     0.24GB  1.24%  github.com/klauspost/compress/flate.(*fastGen).addBlock
    0.23GB  1.19% 62.15%     0.24GB  1.24%  runtime/pprof.printStackRecord
    0.22GB  1.16% 63.30%     0.75GB  3.92%  github.com/SigNoz/signoz/pkg/querier.(*bucketCache).mergeTimeSeriesValues
    0.22GB  1.15% 64.45%     0.22GB  1.15%  github.com/ClickHouse/ch-go/proto.ColStr.Row (inline)
    0.21GB  1.07% 65.53%     0.29GB  1.49%  github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5.sanitizeValue
    0.19GB  1.02% 66.54%     0.54GB  2.80%  github.com/klauspost/compress/flate.NewWriter
    0.18GB  0.96% 67.51%     0.29GB  1.52%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*Dynamic).Row
    0.17GB  0.91% 68.42%     0.39GB  2.06%  github.com/ClickHouse/clickhouse-go/v2/lib/column.(*String).Row (partial-inline)
    0.17GB  0.91% 69.33%     0.17GB  0.91%  reflect.mapassign_faststr0
```

</details>


### ClickHouse

**ClickHouse CPU time**

[![ClickHouse CPU time](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51988172755/clickhouse-cpu.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51988172755/clickhouse-cpu.png)

<details><summary>Most expensive ClickHouse queries</summary>

| Query | Calls | Avg ms | p95 ms | Share | Rows read | Peak memory |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `SELECT toStartOfInterval(fromUnixTimestamp64Nano(timestamp), INTERVAL ? SECOND) AS ts, toString(multiIf(multiIf(resource.'service.name' IS NOT NULL, resource.'s` | 350 | 255.7 | 678.4 | 17% | 480,000 | 12.3 MB |
| `WITH __temporal_aggregation_cte AS (SELECT ts, '__GROUP_BY_KEY_0_http.route', multiIf(row_number() OVER rate_window = ?, nan, (per_series_value - lagInFrame(per` | 159 | 412.3 | 858.5 | 12% | 391,824 | 51.3 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 331 | 161.5 | 223 | 10% | 600,239 | 16.6 MB |
| `SELECT toStartOfInterval(timestamp, INTERVAL ? SECOND) AS ts, toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.` | 348 | 120.5 | 397.3 | 8% | 526,587 | 12.3 MB |
| `SELECT timestamp, id, trace_id, span_id, trace_flags, severity_text, severity_number, scope_name, scope_version, body, attributes_string, attributes_number, att` | 892 | 41.3 | 221.9 | 7% | 90,564 | 16.2 MB |
| `SELECT span_id, any(parent_span_id) AS parent_span_id, any(timestamp) AS timestamp, any(duration_nano) AS duration_nano, any(has_error) AS has_error, any(name) ` | 56 | 597 | 867 | 6% | 258,289 | 195.3 MB |
| `SELECT DISTINCT ON (span_id) timestamp, duration_nano, span_id, has_error, resource_string_service$$name, name, attributes, resource, scope, if(notEmpty(attribu` | 369 | 84.2 | 114.6 | 6% | 56,727 | 16.7 MB |
| `SELECT toString(multiIf(mapContains(attributes_string, ?), attributes_string[?], mapContains(attributes_string, ?), attributes_string[?], NULL)) AS '__GROUP_BY_` | 227 | 132.8 | 197.1 | 6% | 480,000 | 4.1 MB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 163 | 170 | 227.9 | 5% | 650,993 | 46.0 MB |
| `SELECT toString(multiIf('?' = true, 'resource_string_service$$name', NULL)) AS '__GROUP_BY_KEY_0_service.name', quantile(?)(toFloat64(duration_nano)) AS __resul` | 161 | 136.4 | 201 | 4% | 526,779 | 4.2 MB |
| `SELECT tag_key, tag_type, tag_data_type, max(priority) as priority FROM ( SELECT name AS tag_key, ? AS tag_type, lower(datatype) AS tag_data_type, ? AS priority` | 1992 | 10.3 | 15 | 4% | 0 | 81.8 KB |
| `SELECT DISTINCT metric_name FROM signoz_metrics.distributed_time_series_v4 WHERE unix_milli BETWEEN ? AND ? ORDER BY metric_name ASC LIMIT ?` | 3686 | 5.6 | 8 | 4% | 6,800 | 24.9 KB |
| `SELECT timestamp AS '__SELECT_KEY_0_timestamp', trace_id AS '__SELECT_KEY_1_trace_id', span_id AS '__SELECT_KEY_2_span_id', trace_state AS '__SELECT_KEY_3_trace` | 206 | 99.3 | 133.2 | 4% | 241,565 | 42.8 MB |
| `SELECT metric_name, temporality, any(type) AS type, argMax(is_monotonic, unix_milli) as is_monotonic FROM signoz_metrics.distributed_time_series_v4 WHERE metric` | 2004 | 10.1 | 17 | 4% | 6,800 | 59.4 KB |
| `SELECT DISTINCT ON (span_id) span_id, parent_span_id, timestamp, duration_nano, has_error, resource_string_service$$name FROM signoz_traces.distributed_signoz_i` | 221 | 77.5 | 107 | 3% | 258,289 | 9.5 MB |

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
| traces | 1720 | 1688 | 407 | 382 | 58.9 MB | 250 |  |
| logs | 1604 | 1616 | 328 | 312 | 51.9 MB | 250 |  |
| alerts | 1344 | 1360 | 334 | 345 | 32.0 MB | 186 |  |
| trace-details | 1120 | 1132 | 430 | 408 | 49.4 MB | 209 |  |
| metrics | 1096 | 1100 | 211 | 211 | 29.3 MB | 168 |  |
| home | 1008 | 984 | 182 | 194 | 24.0 MB | 118 |  |
| dashboards | 1068 | 912 | 258 | 255 | 17.6 MB | 122 |  |
| service-details | 652 | 652 | 454 | 395 | 36.5 MB | 235 |  |
| services | 604 | 592 | 264 | 269 | 18.1 MB | 87 |  |

LCP is when the main content is visible. Blocked is how long the page could not react to input.

**Browser CPU time of the logs page**

[![Browser CPU time of the logs page](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51988172755/browser-logs.png)](https://raw.githubusercontent.com/taha2samy-3/signoz/bench-results/community-plus/51988172755/browser-logs.png)


### Go benchmarks

`~` means no statistically significant change.

<details><summary>benchstat</summary>

```
goos: linux
goarch: amd64
pkg: github.com/SigNoz/signoz/pkg/http/middleware
cpu: AMD EPYC 7763 64-Core Processor                
                         │    baseline     │               current               │
                         │     sec/op      │    sec/op     vs base               │
Compress/300_bytes-4       173436.5n ± 40%   483.9n ±  2%  -99.72% (p=0.002 n=6)
Compress/20000_bytes-4       235.46µ ±  5%   37.65µ ±  0%  -84.01% (p=0.002 n=6)
Compress/1000000_bytes-4      3.004m ± 11%   2.199m ± 19%  -26.79% (p=0.002 n=6)
geomean                       496.9µ         34.22µ        -93.11%

                         │    baseline    │              current              │
                         │      B/op      │    B/op     vs base               │
Compress/300_bytes-4       1076780.5 ± 0%   464.0 ± 0%  -99.96% (p=0.002 n=6)
Compress/20000_bytes-4     1076785.5 ± 0%   498.0 ± 0%  -99.95% (p=0.002 n=6)
Compress/1000000_bytes-4   1076964.0 ± 0%   643.5 ± 6%  -99.94% (p=0.002 n=6)
geomean                      1.027Mi        529.8       -99.95%

                         │  baseline   │              current              │
                         │  allocs/op  │ allocs/op   vs base               │
Compress/300_bytes-4       32.000 ± 0%   6.000 ± 0%  -81.25% (p=0.002 n=6)
Compress/20000_bytes-4     32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
Compress/1000000_bytes-4   32.000 ± 0%   8.000 ± 0%  -75.00% (p=0.002 n=6)
geomean                     32.00        7.268       -77.29%

pkg: github.com/SigNoz/signoz/pkg/querier
                                                                      │   baseline    │               current               │
                                                                      │    sec/op     │    sec/op     vs base               │
BucketCache_GetMissRanges/full_cache_hit-4                               517.5µ ±  2%   513.9µ ±  0%   -0.69% (p=0.004 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                              2.466µ ±  2%   2.453µ ±  2%        ~ (p=0.132 n=6)
BucketCache_GetMissRanges/partial_cache_hit-4                            518.9µ ±  1%   531.6µ ± 18%        ~ (p=0.589 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      117.65µ ±  1%   37.90µ ± 23%  -67.79% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    1234.9µ ± 12%   348.3µ ±  2%  -71.79% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    11.286m ±  2%   3.391m ±  1%  -69.95% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    118.25m ±  7%   40.13m ± 17%  -66.07% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     10.566m ±  3%   2.607m ±  4%  -75.33% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            1.076m ±  2%   1.087m ±  2%        ~ (p=0.180 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           16.45m ±  1%   16.72m ±  2%   +1.64% (p=0.026 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          87.62m ±  1%   87.87m ±  1%        ~ (p=0.485 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    127.6m ±  1%   129.1m ±  7%        ~ (p=0.093 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4               106.8n ±  1%   109.0n ±  2%   +2.01% (p=0.002 n=6)
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4          117.7n ±  1%   117.8n ±  1%        ~ (p=0.905 n=6)
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4           191.5n ± 13%   169.5n ±  1%        ~ (p=0.331 n=6)
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                 938.2n ±  2%   934.3n ±  2%        ~ (p=0.818 n=6)
GetUniqueSeriesKey/1_label-4                                             103.9n ±  5%   106.2n ±  0%        ~ (p=0.061 n=6)
GetUniqueSeriesKey/5_labels-4                                            377.0n ±  1%   362.6n ±  5%   -3.81% (p=0.026 n=6)
GetUniqueSeriesKey/10_labels-4                                           985.8n ±  3%   997.0n ±  3%        ~ (p=0.240 n=6)
GetUniqueSeriesKey/20_labels-4                                           2.407µ ±  2%   2.460µ ±  2%   +2.20% (p=0.011 n=6)
GetUniqueSeriesKey/50_labels-4                                           6.735µ ±  1%   6.776µ ±  1%   +0.60% (p=0.009 n=6)
BucketCache_ConcurrentOperations-4                                       353.8µ ±  3%   216.6µ ±  3%  -38.77% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4         3.082µ ±  2%   3.087µ ±  3%        ~ (p=0.665 n=6)
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4        72.35µ ±  3%   71.58µ ±  1%   -1.06% (p=0.041 n=6)
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4       296.5µ ±  1%   297.5µ ±  3%        ~ (p=0.818 n=6)
geomean                                                                  68.86µ         52.86µ        -23.23%

                                                                      │   baseline   │                current                │
                                                                      │     B/op     │     B/op      vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                              127.4Ki ± 0%   127.4Ki ± 0%        ~ (p=0.128 n=6)
BucketCache_GetMissRanges/full_cache_miss-4                             1.227Ki ± 0%   1.227Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                           128.5Ki ± 0%   128.5Ki ± 0%        ~ (p=0.104 n=6)
BucketCache_Put/small_result_1_series_100_values-4                      30.40Ki ± 0%   21.07Ki ± 0%  -30.70% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                    380.9Ki ± 0%   287.7Ki ± 0%  -24.47% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    3.712Mi ± 2%   2.854Mi ± 0%  -23.11% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    39.14Mi ± 7%   32.98Mi ± 6%  -15.75% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     3.572Mi ± 2%   2.621Mi ± 1%  -26.62% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4           213.1Ki ± 0%   213.1Ki ± 0%        ~ (p=0.258 n=6)
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4          4.870Mi ± 0%   4.870Mi ± 0%        ~ (p=0.818 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4         37.97Mi ± 0%   37.97Mi ± 0%        ~ (p=0.169 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4   69.87Mi ± 0%   69.86Mi ± 0%        ~ (p=0.589 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                112.0 ± 0%     112.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           128.0 ± 0%     128.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            192.0 ± 0%     192.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                1.094Ki ± 0%   1.094Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              32.00 ± 0%     32.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             160.0 ± 0%     160.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            936.0 ± 0%     936.0 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                          1.820Ki ± 0%   1.820Ki ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                          4.039Ki ± 0%   4.039Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                      244.6Ki ± 1%   210.2Ki ± 0%  -14.05% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4        9.648Ki ± 0%   9.648Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4       203.1Ki ± 0%   203.1Ki ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4      805.9Ki ± 0%   805.9Ki ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                 40.30Ki        37.89Ki        -5.98%
¹ all samples are equal

                                                                      │   baseline   │               current                │
                                                                      │  allocs/op   │  allocs/op   vs base                 │
BucketCache_GetMissRanges/full_cache_hit-4                               1.337k ± 0%   1.337k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/full_cache_miss-4                               23.00 ± 0%    23.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_GetMissRanges/partial_cache_hit-4                            1.355k ± 0%   1.355k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_Put/small_result_1_series_100_values-4                        702.0 ± 0%    112.0 ± 0%  -84.05% (p=0.002 n=6)
BucketCache_Put/medium_result_10_series_100_values-4                     6541.0 ± 0%    623.0 ± 0%  -90.48% (p=0.002 n=6)
BucketCache_Put/large_result_100_series_100_values-4                    64.617k ± 0%   5.421k ± 0%  -91.61% (p=0.002 n=6)
BucketCache_Put/huge_result_1000_series_100_values-4                    645.15k ± 0%   53.18k ± 0%  -91.76% (p=0.002 n=6)
BucketCache_Put/many_values_10_series_1000_values-4                     60595.5 ± 0%    675.0 ± 0%  -98.89% (p=0.002 n=6)
BucketCache_MergeTimeSeriesValues/small_2_buckets_10_series-4            2.650k ± 0%   2.650k ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_MergeTimeSeriesValues/medium_5_buckets_50_series-4           34.08k ± 0%   34.08k ± 0%        ~ (p=0.680 n=6)
BucketCache_MergeTimeSeriesValues/large_10_buckets_100_series-4          139.7k ± 0%   139.7k ± 0%        ~ (p=0.554 n=6)
BucketCache_MergeTimeSeriesValues/many_buckets_20_buckets_50_series-4    144.3k ± 0%   144.3k ± 0%   +0.01% (p=0.004 n=6)
BucketCache_FindMissingRangesWithStep/no_gaps_10_buckets-4                2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/uniform_gaps_10_buckets-4           5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/random_gaps_20_buckets-4            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FindMissingRangesWithStep/many_buckets_100-4                  35.00 ± 0%    35.00 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/1_label-4                                              2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/5_labels-4                                             2.000 ± 0%    2.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/10_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/20_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
GetUniqueSeriesKey/50_labels-4                                            5.000 ± 0%    5.000 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_ConcurrentOperations-4                                       3.364k ± 0%   1.380k ± 0%  -58.97% (p=0.002 n=6)
BucketCache_FilterResultToTimeRange/small_10_series_100_values-4          25.00 ± 0%    25.00 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/medium_50_series_500_values-4         105.0 ± 0%    105.0 ± 0%        ~ (p=1.000 n=6) ¹
BucketCache_FilterResultToTimeRange/large_100_series_1000_values-4        205.0 ± 0%    205.0 ± 0%        ~ (p=1.000 n=6) ¹
geomean                                                                   335.5         187.5       -44.12%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5
                                                       │   baseline   │               current               │
                                                       │    sec/op    │    sec/op     vs base               │
CachedData_JSONMarshal_10kbuckets-4                      33.36m ±  9%   33.34m ± 20%        ~ (p=0.818 n=6)
CachedData_Clone_10kbuckets-4                            1.916m ±  3%   1.973m ± 22%   +2.94% (p=0.009 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  6.628 ±  1%    6.897 ±  3%   +4.05% (p=0.002 n=6)
FormulaEvaluator_1k_Series_300_Points-4                  152.9m ±  5%   154.7m ±  3%        ~ (p=0.589 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   1.903 ±  2%    1.920 ± 11%        ~ (p=0.310 n=6)
FormulaEvaluator_10k_Series_Complex-4                     7.041 ±  3%    7.410 ±  4%   +5.24% (p=0.015 n=6)
FormulaEvaluator_Memory_Reuse-4                          78.96m ±  2%   79.32m ±  4%        ~ (p=0.699 n=6)
FormulaEvaluator_LookupBuilding-4                        344.5m ± 17%   348.5m ± 17%        ~ (p=0.699 n=6)
FormulaEvaluator_EvaluationOnly-4                         9.727 ±  3%    9.784 ±  3%        ~ (p=0.394 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4     892.9µ ±  2%   270.4µ ±  3%  -69.72% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   42.23m ±  5%   12.39m ±  2%  -70.66% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4            955.5µ ± 15%   824.2µ ±  2%        ~ (p=0.240 n=6)
geomean                                                  119.3m         97.59m        -18.17%

                                                       │    baseline    │               current               │
                                                       │      B/op      │     B/op      vs base               │
CachedData_JSONMarshal_10kbuckets-4                       38.28Mi ±  8%   35.11Mi ± 1%   -8.29% (p=0.002 n=6)
CachedData_Clone_10kbuckets-4                             5.877Mi ±  0%   5.877Mi ± 0%        ~ (p=0.325 n=6)
FormulaEvaluator_10k_Series_300_Points-4                  674.3Mi ±  0%   674.3Mi ± 0%        ~ (p=0.310 n=6)
FormulaEvaluator_1k_Series_300_Points-4                   67.35Mi ±  0%   67.36Mi ± 0%        ~ (p=0.180 n=6)
FormulaEvaluator_5k_Series_300_Points-4                   336.8Mi ±  0%   336.8Mi ± 0%        ~ (p=1.000 n=6)
FormulaEvaluator_10k_Series_Complex-4                     834.5Mi ±  0%   834.5Mi ± 0%        ~ (p=0.855 n=6)
FormulaEvaluator_Memory_Reuse-4                           19.62Mi ±  0%   19.61Mi ± 0%        ~ (p=0.240 n=6)
FormulaEvaluator_LookupBuilding-4                         190.5Mi ±  0%   190.5Mi ± 0%        ~ (p=0.669 n=6)
FormulaEvaluator_EvaluationOnly-4                         476.8Mi ±  0%   476.8Mi ± 0%        ~ (p=0.556 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4      269.1Ki ±  1%   198.1Ki ± 0%  -26.38% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   12.649Mi ± 21%   9.986Mi ± 6%  -21.05% (p=0.026 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4             418.8Ki ±  1%   416.4Ki ± 0%        ~ (p=0.132 n=6)
geomean                                                   37.17Mi         35.25Mi        -5.16%

                                                       │   baseline    │               current                │
                                                       │   allocs/op   │  allocs/op   vs base                 │
CachedData_JSONMarshal_10kbuckets-4                        30.06k ± 0%   30.05k ± 0%   -0.02% (p=0.002 n=6)
CachedData_Clone_10kbuckets-4                              20.00k ± 0%   20.00k ± 0%        ~ (p=1.000 n=6) ¹
FormulaEvaluator_10k_Series_300_Points-4                   12.41M ± 0%   12.41M ± 0%        ~ (p=0.699 n=6)
FormulaEvaluator_1k_Series_300_Points-4                    1.241M ± 0%   1.241M ± 0%   +0.00% (p=0.032 n=6)
FormulaEvaluator_5k_Series_300_Points-4                    6.205M ± 0%   6.205M ± 0%        ~ (p=0.504 n=6)
FormulaEvaluator_10k_Series_Complex-4                      30.41M ± 0%   30.41M ± 0%        ~ (p=0.974 n=6)
FormulaEvaluator_Memory_Reuse-4                            437.0k ± 0%   437.0k ± 0%        ~ (p=0.323 n=6)
FormulaEvaluator_LookupBuilding-4                          220.1k ± 0%   220.1k ± 0%        ~ (p=0.234 n=6)
FormulaEvaluator_EvaluationOnly-4                          12.17M ± 0%   12.17M ± 0%        ~ (p=0.361 n=6)
QueryRangeResponse_JSONMarshal/10_series_60_points-4       4260.0 ± 0%    140.0 ± 1%  -96.71% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_series_300_points-4   210.256k ± 0%   1.169k ± 0%  -99.44% (p=0.002 n=6)
QueryRangeResponse_JSONMarshal/100_log_rows-4              3.433k ± 0%   3.333k ± 0%   -2.93% (p=0.002 n=6)
geomean                                                    368.6k        179.5k       -51.31%
¹ all samples are equal

pkg: github.com/SigNoz/signoz/pkg/types/spantypes
                             │   baseline   │              current               │
                             │    sec/op    │   sec/op     vs base               │
WaterfallFromStorableSpans-4   230.60m ± 1%   62.08m ± 1%  -73.08% (p=0.002 n=6)

                             │   baseline   │               current               │
                             │     B/op     │     B/op      vs base               │
WaterfallFromStorableSpans-4   74.02Mi ± 0%   54.46Mi ± 0%  -26.43% (p=0.002 n=6)

                             │   baseline   │              current               │
                             │  allocs/op   │  allocs/op   vs base               │
WaterfallFromStorableSpans-4   1516.1k ± 0%   510.1k ± 0%  -66.35% (p=0.002 n=6)
```

</details>


