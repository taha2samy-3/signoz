package main

import (
	"encoding/hex"
	"encoding/json"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
)

func newSeeder() *seeder {
	start := time.Unix(1700000000, 0)
	return &seeder{rng: rand.New(rand.NewSource(1)), start: start, end: start.Add(window)}
}

func TestFingerprint(t *testing.T) {
	base := `{"status":"success","data":{"meta":{"durationMs":12},"rows":[{"a":1.00000001,"b":"x"},{"a":2,"b":"y"}]}}`

	testCases := []struct {
		name string
		text string
		same bool
	}{
		{"OtherTiming", `{"status":"success","data":{"meta":{"durationMs":99},"rows":[{"a":1.00000001,"b":"x"},{"a":2,"b":"y"}]}}`, true},
		{"OtherOrder", `{"status":"success","data":{"meta":{},"rows":[{"b":"y","a":2},{"b":"x","a":1}]}}`, true},
		{"OtherValue", `{"status":"success","data":{"meta":{},"rows":[{"a":1,"b":"x"},{"a":3,"b":"y"}]}}`, false},
		{"MissingRow", `{"status":"success","data":{"meta":{},"rows":[{"a":1,"b":"x"}]}}`, false},
		{"OtherType", `{"status":"success","data":{"meta":{},"rows":[{"a":"1","b":"x"},{"a":2,"b":"y"}]}}`, false},
	}

	want, empty := fingerprint([]byte(base))
	assert.False(t, empty)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got, _ := fingerprint([]byte(testCase.text))
			assert.Equal(t, testCase.same, want == got)
		})
	}
}

func TestFingerprintEmpty(t *testing.T) {
	for _, text := range []string{`{"data":null}`, `{"data":{"rows":[]}}`, `not json`, `[]`} {
		_, empty := fingerprint([]byte(text))
		assert.True(t, empty, text)
	}
	_, empty := fingerprint([]byte(`[{"serviceName":"frontend"}]`))
	assert.False(t, empty, "a response without an envelope is not empty")
}

func TestPercentile(t *testing.T) {
	values := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	assert.Equal(t, 6.0, percentile(values, 0.50))
	assert.Equal(t, 10.0, percentile(values, 0.95))
	assert.Equal(t, 7.0, percentile([]float64{7}, 0.99))
}

func TestMeasureCountsErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/broken" {
			http.Error(rw, "boom", http.StatusInternalServerError)
			return
		}
		_, _ = rw.Write([]byte(`{"data":[1]}`))
	}))
	defer server.Close()
	c := &client{base: server.URL, http: server.Client()}

	broken := c.measure(scenario{method: http.MethodGet, path: "/broken"}, 20*time.Millisecond, 2)
	require.Positive(t, broken.Requests)
	assert.Equal(t, broken.Requests, total(broken.Errors))
	assert.Empty(t, broken.Hash)

	working := c.measure(scenario{method: http.MethodGet, path: "/"}, 20*time.Millisecond, 2)
	assert.Zero(t, total(working.Errors))
	assert.False(t, working.Empty)
	assert.NotEmpty(t, working.Hash)
}

func TestScenarioNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range scenarios(manifest{StartMs: 1, EndMs: 2}) {
		assert.False(t, seen[s.name], s.name)
		seen[s.name] = true
	}
}

func TestPhase2ScenariosAreValid(t *testing.T) {
	all := scenarios(manifest{StartMs: 1000, EndMs: 2000, SmallTraceID: "small", LargeTraceID: "large"})
	byName := make(map[string]scenario, len(all))
	for _, s := range all {
		assert.Contains(t, []string{http.MethodGet, http.MethodPost}, s.method, s.name)
		assert.True(t, strings.HasPrefix(s.path, "/api/"), "%s: %s", s.name, s.path)
		if s.body != nil {
			_, err := json.Marshal(s.body)
			require.NoError(t, err, s.name)
		}
		byName[s.name] = s
	}
	assert.Len(t, all, 33)
	for _, required := range []string{
		"traces: attribute filter",
		"traces: count over time by service",
		"services: top operations",
		"services: dependency graph",
		"fields: trace field names",
		"fields: metric field names",
		"fields: trace values of service.name",
		"alerts: list rules",
		"saved views: list",
	} {
		assert.Contains(t, byName, required)
	}
}

func TestSeededTraces(t *testing.T) {
	batches, small, large := newSeeder().traces(100)
	spans := map[string]int{}
	roots := map[string]int{}
	records := 0
	for _, b := range batches {
		records += b.records
		assert.LessOrEqual(t, b.records, batchRecords)
		for _, resourceSpans := range b.message.(*tracepb.TracesData).ResourceSpans {
			for _, span := range resourceSpans.ScopeSpans[0].Spans {
				id := hex.EncodeToString(span.TraceId)
				spans[id]++
				if len(span.ParentSpanId) == 0 {
					roots[id]++
				}
				assert.Greater(t, span.EndTimeUnixNano, span.StartTimeUnixNano)
			}
		}
	}

	total := 0
	for id, count := range spans {
		total += count
		assert.Equal(t, 1, roots[id], "a trace has one root span")
	}
	assert.Len(t, spans, 101)
	assert.Equal(t, records, total)
	assert.Equal(t, largeTrace, spans[large])
	assert.NotZero(t, spans[small])
}

func TestSeededLogs(t *testing.T) {
	s := newSeeder()
	seen := map[uint64]bool{}
	for _, b := range s.logs(12000) {
		for _, resourceLogs := range b.message.(*logspb.LogsData).ResourceLogs {
			for _, record := range resourceLogs.ScopeLogs[0].LogRecords {
				assert.False(t, seen[record.TimeUnixNano], "timestamps are unique")
				seen[record.TimeUnixNano] = true
				assert.Less(t, record.TimeUnixNano, uint64(s.end.UnixNano()))
			}
		}
	}
	assert.Len(t, seen, 12000)
}

func TestTotalAlloc(t *testing.T) {
	body := "heap profile: 1: 2 [3: 4] @ heap/1048576\n# runtime.MemStats\n# Alloc = 5\n# TotalAlloc = 123456\n# Sys = 7\n"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) }))
	defer server.Close()

	got, err := totalAlloc(server.URL)
	if err != nil || got != 123456 {
		t.Fatalf("got %d, %v", got, err)
	}

	body = "404 page not found"
	if _, err := totalAlloc(server.URL); err == nil {
		t.Fatal("expected an error")
	}
}

func fakeClickHouse(t *testing.T, answer func(sql string) (int, string)) *seeder {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sql, _ := io.ReadAll(r.Body)
		status, text := answer(string(sql))
		w.WriteHeader(status)
		_, _ = io.WriteString(w, text)
	}))
	t.Cleanup(server.Close)
	return &seeder{clickhouse: server.URL}
}

func TestSettleMergesUntilOnePartIsLeft(t *testing.T) {
	left := map[string]int{"signoz_logs.logs_v2": 2, "signoz_traces.signoz_index_v3": 1}
	s := fakeClickHouse(t, func(sql string) (int, string) {
		if table, ok := strings.CutPrefix(sql, "OPTIMIZE TABLE "); ok {
			left[strings.TrimSuffix(table, " FINAL")]--
			return http.StatusOK, ""
		}
		var tables string
		for table, rounds := range left {
			if rounds > 0 {
				tables += table + "\n"
			}
		}
		return http.StatusOK, tables
	})
	if err := s.settle(time.Minute); err != nil {
		t.Fatal(err)
	}
	for table, rounds := range left {
		if rounds != 0 {
			t.Errorf("%s: %d merges left", table, rounds)
		}
	}
}

func TestSettleFails(t *testing.T) {
	s := fakeClickHouse(t, func(string) (int, string) { return http.StatusOK, "signoz_logs.logs_v2\n" })
	if err := s.settle(0); err == nil || !strings.Contains(err.Error(), "signoz_logs.logs_v2") {
		t.Errorf("timeout: %v", err)
	}
	s = fakeClickHouse(t, func(string) (int, string) { return http.StatusInternalServerError, "broken" })
	if err := s.settle(time.Minute); err == nil || !strings.Contains(err.Error(), "broken") {
		t.Errorf("failed query: %v", err)
	}
}
