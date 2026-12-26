package main

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/proto"
)

const (
	window       = time.Hour
	sampleEvery  = 30 * time.Second
	largeTrace   = 5000
	batchRecords = 5000
)

var (
	services = []string{"frontend", "checkout", "payment", "cart", "catalog", "shipping", "email", "auth", "search", "recommendation", "ads", "inventory"}
	routes   = []string{"/api/orders", "/api/orders/{id}", "/api/cart", "/api/products", "/api/products/{id}", "/api/login", "/api/search", "/health"}
	levels   = []struct {
		text   string
		number logspb.SeverityNumber
	}{
		{"INFO", logspb.SeverityNumber_SEVERITY_NUMBER_INFO},
		{"INFO", logspb.SeverityNumber_SEVERITY_NUMBER_INFO},
		{"INFO", logspb.SeverityNumber_SEVERITY_NUMBER_INFO},
		{"DEBUG", logspb.SeverityNumber_SEVERITY_NUMBER_DEBUG},
		{"WARN", logspb.SeverityNumber_SEVERITY_NUMBER_WARN},
		{"ERROR", logspb.SeverityNumber_SEVERITY_NUMBER_ERROR},
	}
)

type seeder struct {
	rng        *rand.Rand
	start, end time.Time
	otlp       string
	clickhouse string
}

func seed(args []string) error {
	fs := flag.NewFlagSet("seed", flag.ExitOnError)
	otlp := fs.String("otlp", "http://127.0.0.1:4318", "OTLP/HTTP endpoint")
	clickhouse := fs.String("clickhouse", "http://127.0.0.1:8123", "ClickHouse HTTP endpoint")
	traces := fs.Int("traces", 20000, "number of traces, about 10 spans each")
	logs := fs.Int("logs", 500000, "number of log records")
	pods := fs.Int("pods", 200, "number of pods that report metrics")
	out := fs.String("manifest", "manifest.json", "file to write the description of the data to")
	if err := fs.Parse(args); err != nil {
		return err
	}

	// The data ends a few minutes ago, so that no query depends on the current time.
	end := time.Now().Add(-5 * time.Minute).Truncate(time.Minute)
	s := &seeder{
		rng:        rand.New(rand.NewSource(1)),
		start:      end.Add(-window),
		end:        end,
		otlp:       *otlp,
		clickhouse: *clickhouse,
	}
	m := manifest{StartMs: s.start.UnixMilli(), EndMs: end.UnixMilli(), Ingestion: map[string]ingest{}}

	spanBatches, small, large := s.traces(*traces)
	m.SmallTraceID, m.LargeTraceID = small, large

	for _, signal := range []struct {
		name, path, table string
		batches           []batch
	}{
		{"traces", "/v1/traces", "signoz_traces.distributed_signoz_index_v3", spanBatches},
		{"logs", "/v1/logs", "signoz_logs.distributed_logs_v2", s.logs(*logs)},
		{"metrics", "/v1/metrics", "signoz_metrics.distributed_samples_v4", s.metrics(*pods)},
	} {
		result, err := s.send(signal.path, signal.table, signal.batches)
		if err != nil {
			return fmt.Errorf("%s: %w", signal.name, err)
		}
		m.Ingestion[signal.name] = result
		fmt.Printf("%-8s sent=%d stored=%d in %.1fs (%.0f/s) errors=%d\n", signal.name, result.Sent, result.Stored, result.Seconds, result.PerSec, result.Errors)
	}

	started := time.Now()
	if err := s.settle(3 * time.Minute); err != nil {
		return err
	}
	fmt.Printf("merged the stored parts in %.1fs\n", time.Since(started).Seconds())

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(*out, data, 0o644)
}

type batch struct {
	message proto.Message
	records int
}

// send posts the batches and waits until ClickHouse has stored all records, or
// until the number of stored records stops growing.
func (s *seeder) send(path, table string, batches []batch) (ingest, error) {
	var result ingest
	var failed atomic.Int64
	queue := make(chan batch)
	started := time.Now()

	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range queue {
				if err := s.post(path, b.message); err != nil {
					failed.Add(1)
					fmt.Fprintln(os.Stderr, path, err)
				}
			}
		}()
	}
	for _, b := range batches {
		result.Sent += int64(b.records)
		queue <- b
	}
	close(queue)
	wg.Wait()

	lastGrowth := time.Now()
	for result.Stored < result.Sent && time.Since(lastGrowth) < 30*time.Second {
		stored, err := s.count(table)
		if err != nil {
			return result, err
		}
		if stored > result.Stored {
			result.Stored, lastGrowth = stored, time.Now()
			continue
		}
		time.Sleep(200 * time.Millisecond)
	}
	result.Seconds = lastGrowth.Sub(started).Seconds()
	result.PerSec = float64(result.Stored) / result.Seconds
	result.Errors = failed.Load()
	return result, nil
}

func (s *seeder) post(path string, message proto.Message) error {
	raw, err := proto.Marshal(message)
	if err != nil {
		return err
	}
	var body bytes.Buffer
	zw := gzip.NewWriter(&body)
	if _, err := zw.Write(raw); err != nil {
		return err
	}
	if err := zw.Close(); err != nil {
		return err
	}
	request, err := http.NewRequest(http.MethodPost, s.otlp+path, &body)
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/x-protobuf")
	request.Header.Set("Content-Encoding", "gzip")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		text, _ := io.ReadAll(io.LimitReader(response.Body, 300))
		return fmt.Errorf("status %d: %s", response.StatusCode, text)
	}
	_, err = io.Copy(io.Discard, response.Body)
	return err
}

func (s *seeder) count(table string) (int64, error) {
	text, err := s.query("SELECT count() FROM " + table)
	if err != nil {
		return 0, err
	}
	return strconv.ParseInt(text, 10, 64)
}

// settle merges all parts of each partition. Otherwise ClickHouse merges them
// during the test, and the version that runs later looks faster.
func (s *seeder) settle(timeout time.Duration) error {
	const unmerged = `SELECT DISTINCT database || '.' || table FROM (
		SELECT database, table FROM system.parts
		WHERE active AND startsWith(database, 'signoz_')
		GROUP BY database, table, partition_id HAVING count() > 1
	) ORDER BY 1 FORMAT TSV`

	deadline := time.Now().Add(timeout)
	for {
		tables, err := s.query(unmerged)
		if err != nil {
			return err
		}
		if tables == "" {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("clickhouse did not merge the parts of: %s", strings.Join(strings.Fields(tables), ", "))
		}
		for _, table := range strings.Fields(tables) {
			if _, err := s.query("OPTIMIZE TABLE " + table + " FINAL"); err != nil {
				return err
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func (s *seeder) query(sql string) (string, error) {
	response, err := http.Post(s.clickhouse, "text/plain", strings.NewReader(sql))
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	text, err := io.ReadAll(response.Body)
	if err != nil {
		return "", err
	}
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("clickhouse: %s", text)
	}
	return strings.TrimSpace(string(text)), nil
}

func (s *seeder) traces(n int) (batches []batch, small, large string) {
	byService := map[string][]*tracepb.Span{}
	records := 0
	flush := func() {
		if records == 0 {
			return
		}
		data := &tracepb.TracesData{}
		for _, service := range services {
			if spans := byService[service]; len(spans) > 0 {
				data.ResourceSpans = append(data.ResourceSpans, &tracepb.ResourceSpans{
					Resource:   resource(service, 0),
					ScopeSpans: []*tracepb.ScopeSpans{{Scope: scope(), Spans: spans}},
				})
			}
		}
		batches = append(batches, batch{data, records})
		byService, records = map[string][]*tracepb.Span{}, 0
	}
	add := func(service string, span *tracepb.Span) {
		byService[service] = append(byService[service], span)
		if records++; records == batchRecords {
			flush()
		}
	}

	for i := range n {
		id := s.trace(4+s.rng.Intn(13), add)
		if i == n/2 {
			small = id
		}
	}
	large = s.trace(largeTrace, add)
	flush()
	return batches, small, large
}

// trace emits a call tree with the given number of spans and returns its ID.
func (s *seeder) trace(size int, add func(string, *tracepb.Span)) string {
	traceID := s.id(16)
	type node struct {
		id      []byte
		service int
		start   int64
		length  int64
	}
	length := int64(20+s.rng.ExpFloat64()*200) * int64(time.Millisecond)
	root := node{s.id(8), 0, s.start.UnixNano() + s.rng.Int63n(int64(window)-int64(10*time.Second)), length}
	nodes := []node{root}

	for i := range size {
		current := root
		var parent []byte
		kind := tracepb.Span_SPAN_KIND_SERVER
		if i > 0 {
			up := nodes[s.rng.Intn(len(nodes))]
			offset := s.rng.Int63n(up.length/2 + 1)
			current = node{s.id(8), (up.service + s.rng.Intn(3)) % len(services), up.start + offset, (up.length-offset)/2 + 1}
			parent = up.id
			if current.service == up.service {
				kind = tracepb.Span_SPAN_KIND_CLIENT
			}
			nodes = append(nodes, current)
		}

		route := routes[s.rng.Intn(len(routes))]
		code := int64(200)
		status := &tracepb.Status{}
		var events []*tracepb.Span_Event
		if s.rng.Intn(100) < 3 {
			code = 500
			status = &tracepb.Status{Code: tracepb.Status_STATUS_CODE_ERROR, Message: "upstream request failed"}
			events = []*tracepb.Span_Event{{
				Name:         "exception",
				TimeUnixNano: uint64(current.start + current.length),
				Attributes: []*commonpb.KeyValue{
					str("exception.type", "TimeoutError"),
					str("exception.message", "timed out while calling "+services[current.service]),
					str("exception.stacktrace", "TimeoutError\n  at call (client.js:42)\n  at handler (server.js:17)"),
				},
			}}
		}
		attributes := []*commonpb.KeyValue{
			str("http.request.method", "GET"),
			str("http.route", route),
			str("user.id", "user-"+strconv.Itoa(s.rng.Intn(5000))),
			integer("http.response.status_code", code),
		}
		name := "GET " + route
		if kind == tracepb.Span_SPAN_KIND_CLIENT {
			name = "SELECT orders"
			attributes = append(attributes, str("db.system.name", "postgresql"), str("db.query.text", "SELECT * FROM orders WHERE id = $1"))
		}
		add(services[current.service], &tracepb.Span{
			TraceId:           traceID,
			SpanId:            current.id,
			ParentSpanId:      parent,
			Name:              name,
			Kind:              kind,
			StartTimeUnixNano: uint64(current.start),
			EndTimeUnixNano:   uint64(current.start + current.length),
			Attributes:        attributes,
			Status:            status,
			Events:            events,
		})
	}
	return hex.EncodeToString(traceID)
}

func (s *seeder) logs(n int) (batches []batch) {
	step := int64(window) / int64(n)
	for from := 0; from < n; from += batchRecords {
		count := min(batchRecords, n-from)
		byService := map[string][]*logspb.LogRecord{}
		for i := range count {
			service := services[s.rng.Intn(len(services))]
			level := levels[s.rng.Intn(len(levels))]
			// Timestamps are unique, so that the order of a page of logs is well defined.
			timestamp := uint64(s.start.UnixNano() + int64(from+i)*step)
			order := s.rng.Intn(1000000)

			var body string
			switch {
			case s.rng.Intn(2000) == 0:
				body = "dump of request " + strconv.Itoa(order) + ": " + strings.Repeat("abcdefghij ", 2000)
			case s.rng.Intn(3) == 0:
				body = fmt.Sprintf(`{"message":"order processed","order_id":%d,"amount":%d.50,"customer":{"id":"user-%d","tier":"gold"}}`, order, s.rng.Intn(500), s.rng.Intn(5000))
			case level.text == "ERROR":
				body = fmt.Sprintf("failed to charge order %d: connection timeout after 5000ms", order)
			default:
				body = fmt.Sprintf("handled request for order %d in %dms", order, s.rng.Intn(800))
			}
			byService[service] = append(byService[service], &logspb.LogRecord{
				TimeUnixNano:         timestamp,
				ObservedTimeUnixNano: timestamp,
				SeverityText:         level.text,
				SeverityNumber:       level.number,
				Body:                 &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: body}},
				TraceId:              s.id(16),
				SpanId:               s.id(8),
				Attributes: []*commonpb.KeyValue{
					str("http.route", routes[s.rng.Intn(len(routes))]),
					str("user.id", "user-"+strconv.Itoa(s.rng.Intn(5000))),
					integer("duration_ms", int64(s.rng.Intn(800))),
				},
			})
		}
		data := &logspb.LogsData{}
		for _, service := range services {
			if records := byService[service]; len(records) > 0 {
				data.ResourceLogs = append(data.ResourceLogs, &logspb.ResourceLogs{
					Resource:  resource(service, s.rng.Intn(5)),
					ScopeLogs: []*logspb.ScopeLogs{{Scope: scope(), LogRecords: records}},
				})
			}
		}
		batches = append(batches, batch{data, count})
	}
	return batches
}

func (s *seeder) metrics(pods int) (batches []batch) {
	points := int(window / sampleEvery)
	at := func(i int) uint64 { return uint64(s.start.Add(time.Duration(i) * sampleEvery).UnixNano()) }

	for pod := range pods {
		service := services[pod%len(services)]
		cpu := make([]*metricspb.NumberDataPoint, points)
		for i := range cpu {
			cpu[i] = &metricspb.NumberDataPoint{
				TimeUnixNano: at(i),
				Value:        &metricspb.NumberDataPoint_AsDouble{AsDouble: 0.2 + 0.6*s.rng.Float64()},
			}
		}

		var requests []*metricspb.NumberDataPoint
		for _, route := range routes {
			for _, code := range []int64{200, 500} {
				total := 0.0
				for i := range points {
					if code == 200 {
						total += float64(s.rng.Intn(100))
					} else {
						total += float64(s.rng.Intn(3))
					}
					requests = append(requests, &metricspb.NumberDataPoint{
						StartTimeUnixNano: uint64(s.start.UnixNano()),
						TimeUnixNano:      at(i),
						Value:             &metricspb.NumberDataPoint_AsDouble{AsDouble: total},
						Attributes:        []*commonpb.KeyValue{str("http.route", route), integer("http.response.status_code", code)},
					})
				}
			}
		}

		batches = append(batches, batch{&metricspb.MetricsData{ResourceMetrics: []*metricspb.ResourceMetrics{{
			Resource: resource(service, pod),
			ScopeMetrics: []*metricspb.ScopeMetrics{{Scope: scope(), Metrics: []*metricspb.Metric{
				{
					Name: "bench.cpu.utilization",
					Unit: "1",
					Data: &metricspb.Metric_Gauge{Gauge: &metricspb.Gauge{DataPoints: cpu}},
				},
				{
					Name: "bench.http.requests",
					Unit: "{request}",
					Data: &metricspb.Metric_Sum{Sum: &metricspb.Sum{
						DataPoints:             requests,
						IsMonotonic:            true,
						AggregationTemporality: metricspb.AggregationTemporality_AGGREGATION_TEMPORALITY_CUMULATIVE,
					}},
				},
			}}},
		}}}, len(cpu) + len(requests)})
	}
	return batches
}

func (s *seeder) id(size int) []byte {
	var raw [16]byte
	binary.BigEndian.PutUint64(raw[:8], s.rng.Uint64()|1)
	binary.BigEndian.PutUint64(raw[8:], s.rng.Uint64())
	return raw[:size]
}

func resource(service string, pod int) *resourcepb.Resource {
	return &resourcepb.Resource{Attributes: []*commonpb.KeyValue{
		str("service.name", service),
		str("deployment.environment", "bench"),
		str("k8s.pod.name", service+"-"+strconv.Itoa(pod)),
		str("k8s.namespace.name", "shop"),
	}}
}

func scope() *commonpb.InstrumentationScope {
	return &commonpb.InstrumentationScope{Name: "loadtest"}
}

func str(key, value string) *commonpb.KeyValue {
	return &commonpb.KeyValue{Key: key, Value: &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: value}}}
}

func integer(key string, value int64) *commonpb.KeyValue {
	return &commonpb.KeyValue{Key: key, Value: &commonpb.AnyValue{Value: &commonpb.AnyValue_IntValue{IntValue: value}}}
}
