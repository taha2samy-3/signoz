package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"sync"
	"time"
)

const (
	email    = "admin@bench.test"
	password = "Benchmark123Z$"
)

type scenario struct {
	name   string
	method string
	path   string
	body   any
}

type result struct {
	Requests int            `json:"requests"`
	Errors   map[string]int `json:"errors,omitempty"`
	P50      float64        `json:"p50Ms"`
	P95      float64        `json:"p95Ms"`
	P99      float64        `json:"p99Ms"`
	PerSec   float64        `json:"perSecond"`
	Bytes    int            `json:"responseBytes"`
	Empty    bool           `json:"empty"`
	// AllocBytes is the memory the server allocated per request.
	AllocBytes float64 `json:"allocBytes,omitempty"`
	// Hash identifies the data in the response, without order and timing.
	Hash string `json:"hash"`
}

func run(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	target := fs.String("target", "http://127.0.0.1:8080", "SigNoz server")
	manifestPath := fs.String("manifest", "manifest.json", "file written by the seed command")
	pprof := fs.String("pprof", "http://127.0.0.1:6060", "pprof address of the server, to measure the memory per request")
	duration := fs.Duration("duration", 4*time.Second, "time per scenario")
	concurrency := fs.Int("concurrency", 4, "number of parallel requests")
	out := fs.String("out", "result.json", "file to write the results to")
	list := fs.Bool("list", false, "print the number of scenarios and exit")
	tokenOnly := fs.Bool("token", false, "print access and refresh token and exit")
	if err := fs.Parse(args); err != nil {
		return err
	}

	raw, err := os.ReadFile(*manifestPath)
	if err != nil {
		return err
	}
	var m manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return err
	}
	all := scenarios(m)
	if *list {
		fmt.Println(len(all))
		return nil
	}

	c := &client{base: *target, http: &http.Client{
		Timeout:   60 * time.Second,
		Transport: &http.Transport{MaxIdleConnsPerHost: *concurrency},
	}}
	if err := c.login(); err != nil {
		return err
	}
	if *tokenOnly {
		fmt.Println(c.token)
		fmt.Println(c.refresh)
		return nil
	}

	// One unmeasured request each, to fill caches and open connections.
	for _, s := range all {
		_, _, _ = c.do(s)
	}

	results := map[string]result{}
	for _, s := range all {
		before, beforeErr := totalAlloc(*pprof)
		r := c.measure(s, *duration, *concurrency)
		after, afterErr := totalAlloc(*pprof)
		if err := errors.Join(beforeErr, afterErr); err != nil {
			return err
		}
		r.AllocBytes = float64(after-before) / float64(max(r.Requests, 1))
		results[s.name] = r
		fmt.Printf("%-34s n=%-6d p50=%8.1fms p95=%8.1fms p99=%8.1fms errors=%d empty=%t\n", s.name, r.Requests, r.P50, r.P95, r.P99, total(r.Errors), r.Empty)
	}

	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(*out, data, 0o644)
}

// scenarios are the requests that the main pages of the interface send.
func scenarios(m manifest) []scenario {
	field := func(name, context, dataType string) map[string]any {
		return map[string]any{"name": name, "fieldContext": context, "fieldDataType": dataType}
	}
	service := field("service.name", "resource", "string")
	newest := []any{
		map[string]any{"key": map[string]any{"name": "timestamp"}, "direction": "desc"},
		map[string]any{"key": map[string]any{"name": "id"}, "direction": "desc"},
	}
	aggregation := func(expression string) []any { return []any{map[string]any{"expression": expression}} }

	query := func(name, requestType string, cached bool, specs ...map[string]any) scenario {
		queries := make([]any, len(specs))
		for i, spec := range specs {
			spec["name"] = string(rune('A' + i))
			queries[i] = map[string]any{"type": "builder_query", "spec": spec}
		}
		return scenario{name, http.MethodPost, "/api/v5/query_range", map[string]any{
			"schemaVersion":  "v1",
			"start":          m.StartMs,
			"end":            m.EndMs,
			"requestType":    requestType,
			"compositeQuery": map[string]any{"queries": queries},
			"formatOptions":  map[string]any{"formatTableResultForUI": false, "fillGaps": false},
			"noCache":        !cached,
		}}
	}
	filter := func(expression string) map[string]any { return map[string]any{"expression": expression} }
	get := func(name, path string, params url.Values) scenario {
		return scenario{name, http.MethodGet, path + "?" + params.Encode(), nil}
	}
	start, end := strconv.FormatInt(m.StartMs, 10), strconv.FormatInt(m.EndMs, 10)
	requestRate := map[string]any{"metricName": "bench.http.requests", "timeAggregation": "rate", "spaceAggregation": "sum", "temporality": "cumulative"}

	return []scenario{
		query("logs: newest 100", "raw", false, map[string]any{"signal": "logs", "limit": 100, "order": newest}),
		query("logs: newest 1000", "raw", false, map[string]any{"signal": "logs", "limit": 1000, "order": newest}),
		query("logs: attribute filter", "raw", false, map[string]any{"signal": "logs", "limit": 100, "order": newest,
			"filter": filter("service.name = 'payment' AND severity_text = 'ERROR'")}),
		query("logs: text search", "raw", false, map[string]any{"signal": "logs", "limit": 100, "order": newest,
			"filter": filter("body CONTAINS 'connection timeout'")}),
		query("logs: rare text search", "raw", false, map[string]any{"signal": "logs", "limit": 100, "order": newest,
			"filter": filter("body CONTAINS 'no log has this text'")}),
		query("logs: count over time by service", "time_series", false, map[string]any{"signal": "logs", "stepInterval": 60,
			"aggregations": aggregation("count()"), "groupBy": []any{service}}),
		query("logs: count over time, cached", "time_series", true, map[string]any{"signal": "logs", "stepInterval": 60,
			"aggregations": aggregation("count()"), "groupBy": []any{service}}),
		query("logs: count every 5 seconds", "time_series", false, map[string]any{"signal": "logs", "stepInterval": 5,
			"aggregations": aggregation("count()"), "groupBy": []any{service}}),
		query("logs: top 100 users", "scalar", false, map[string]any{"signal": "logs", "limit": 100,
			"aggregations": aggregation("count()"), "groupBy": []any{field("user.id", "attribute", "string")}}),

		query("traces: newest 100 spans", "raw", false, map[string]any{"signal": "traces", "limit": 100,
			"order": []any{map[string]any{"key": map[string]any{"name": "timestamp"}, "direction": "desc"}}}),
		query("traces: failed spans", "raw", false, map[string]any{"signal": "traces", "limit": 100, "filter": filter("has_error = true"),
			"order": []any{map[string]any{"key": map[string]any{"name": "timestamp"}, "direction": "desc"}}}),
		query("traces: attribute filter", "raw", false, map[string]any{"signal": "traces", "limit": 100,
			"filter": filter("http.response.status_code >= 500 AND db.system.name = 'postgresql'"),
			"order":  []any{map[string]any{"key": map[string]any{"name": "timestamp"}, "direction": "desc"}}}),
		query("traces: count over time by service", "time_series", false, map[string]any{"signal": "traces", "stepInterval": 60,
			"aggregations": aggregation("count()"), "groupBy": []any{service}}),
		query("traces: p99 over time by service", "time_series", false, map[string]any{"signal": "traces", "stepInterval": 60,
			"aggregations": aggregation("p99(duration_nano)"), "groupBy": []any{service}}),
		{"traces: open small trace", http.MethodPost, "/api/v4/traces/" + m.SmallTraceID + "/waterfall", map[string]any{"selectedSpanId": "", "uncollapsedSpans": []string{}}},
		{"traces: open 5000-span trace", http.MethodPost, "/api/v4/traces/" + m.LargeTraceID + "/waterfall", map[string]any{"selectedSpanId": "", "uncollapsedSpans": []string{}}},
		{"traces: flame graph, 5000 spans", http.MethodPost, "/api/v3/traces/" + m.LargeTraceID + "/flamegraph", map[string]any{"selectedSpanId": ""}},
		{"services: list", http.MethodPost, "/api/v2/services", map[string]any{"start": start + "000000", "end": end + "000000", "tags": []any{}}},
		{"services: top operations", http.MethodPost, "/api/v2/service/top_operations", map[string]any{"start": start + "000000", "end": end + "000000", "service": "frontend", "tags": []any{}, "limit": 20}},
		{"services: dependency graph", http.MethodPost, "/api/v1/dependency_graph", map[string]any{"start": start + "000000", "end": end + "000000", "tags": []any{}}},

		query("metrics: average CPU by pod", "time_series", false, map[string]any{"signal": "metrics", "stepInterval": 60, "groupBy": []any{field("k8s.pod.name", "resource", "string")},
			"aggregations": []any{map[string]any{"metricName": "bench.cpu.utilization", "timeAggregation": "avg", "spaceAggregation": "avg", "temporality": "unspecified"}}}),
		query("metrics: request rate by route", "time_series", false, map[string]any{"signal": "metrics", "stepInterval": 60, "groupBy": []any{field("http.route", "attribute", "string")},
			"aggregations": []any{requestRate}}),
		query("metrics: request rate, cached", "time_series", true, map[string]any{"signal": "metrics", "stepInterval": 60, "groupBy": []any{field("http.route", "attribute", "string")},
			"aggregations": []any{requestRate}}),
		query("dashboards: panel with 4 queries", "time_series", false,
			map[string]any{"signal": "metrics", "stepInterval": 60, "groupBy": []any{field("http.route", "attribute", "string")}, "aggregations": []any{requestRate}},
			map[string]any{"signal": "logs", "stepInterval": 60, "aggregations": aggregation("count()"), "groupBy": []any{service}},
			map[string]any{"signal": "traces", "stepInterval": 60, "aggregations": aggregation("count()"), "groupBy": []any{service}},
			map[string]any{"signal": "traces", "stepInterval": 60, "aggregations": aggregation("p99(duration_nano)"), "groupBy": []any{service}}),
		get("metrics: list names", "/api/v2/metrics", url.Values{"start": {start}, "end": {end}, "limit": {"100"}}),

		get("fields: log field names", "/api/v1/fields/keys", url.Values{"signal": {"logs"}, "limit": {"100"}}),
		get("fields: trace field names", "/api/v1/fields/keys", url.Values{"signal": {"traces"}, "limit": {"100"}}),
		get("fields: metric field names", "/api/v1/fields/keys", url.Values{"signal": {"metrics"}, "limit": {"100"}}),
		get("fields: values of service.name", "/api/v1/fields/values", url.Values{"signal": {"logs"}, "name": {"service.name"}, "startUnixMilli": {start}, "endUnixMilli": {end}}),
		get("fields: trace values of service.name", "/api/v1/fields/values", url.Values{"signal": {"traces"}, "name": {"service.name"}, "startUnixMilli": {start}, "endUnixMilli": {end}}),
		get("dashboards: list", "/api/v2/dashboards", url.Values{}),
		get("alerts: list rules", "/api/v3/rules", url.Values{}),
		get("saved views: list", "/api/v2/saved_views", url.Values{}),
	}
}

type client struct {
	base    string
	token   string
	refresh string
	http    *http.Client
}

func (c *client) login() error {
	// Fails when the account exists, which is fine: the login decides.
	status, text, err := c.do(scenario{method: http.MethodPost, path: "/api/v1/register", body: map[string]string{
		"name": "admin", "orgName": "", "email": email, "password": password}})
	if err != nil {
		return err
	}
	registration := fmt.Sprintf("registration returned %d: %.200s", status, text)

	var session struct {
		Data struct {
			Orgs []struct {
				ID string `json:"id"`
			} `json:"orgs"`
		} `json:"data"`
	}
	query := url.Values{"email": {email}, "ref": {c.base}}
	_, text, err = c.do(scenario{method: http.MethodGet, path: "/api/v2/sessions/context?" + query.Encode()})
	if err != nil {
		return err
	}
	if err := json.Unmarshal(text, &session); err != nil || len(session.Data.Orgs) == 0 {
		return fmt.Errorf("no organization in session context: %.200s (%s)", text, registration)
	}

	var tokens struct {
		Data struct {
			AccessToken  string `json:"accessToken"`
			RefreshToken string `json:"refreshToken"`
		} `json:"data"`
	}
	status, text, err = c.do(scenario{method: http.MethodPost, path: "/api/v2/sessions/email_password", body: map[string]string{
		"email": email, "password": password, "orgId": session.Data.Orgs[0].ID}})
	if err != nil {
		return err
	}
	if err := json.Unmarshal(text, &tokens); err != nil || tokens.Data.AccessToken == "" {
		return fmt.Errorf("login failed with status %d (%s)", status, registration)
	}
	c.token, c.refresh = tokens.Data.AccessToken, tokens.Data.RefreshToken
	return nil
}

func (c *client) do(s scenario) (int, []byte, error) {
	var body io.Reader
	if s.body != nil {
		raw, err := json.Marshal(s.body)
		if err != nil {
			return 0, nil, err
		}
		body = bytes.NewReader(raw)
	}
	request, err := http.NewRequest(s.method, c.base+s.path, body)
	if err != nil {
		return 0, nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}
	response, err := c.http.Do(request)
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()
	text, err := io.ReadAll(response.Body)
	return response.StatusCode, text, err
}

func (c *client) measure(s scenario, duration time.Duration, concurrency int) result {
	var mu sync.Mutex
	var latencies []float64
	var sample []byte
	failures := map[string]int{}
	requests := 0

	started := time.Now()
	deadline := started.Add(duration)
	var wg sync.WaitGroup
	for range concurrency {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for time.Now().Before(deadline) {
				begin := time.Now()
				status, text, err := c.do(s)
				elapsed := float64(time.Since(begin).Microseconds()) / 1000

				mu.Lock()
				requests++
				switch {
				case err != nil:
					failures[reason(err)]++
				case status != http.StatusOK:
					failures[fmt.Sprintf("HTTP %d: %.200s", status, text)]++
				default:
					latencies = append(latencies, elapsed)
					sample = text
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	r := result{Requests: requests, Errors: failures, PerSec: float64(len(latencies)) / time.Since(started).Seconds(), Bytes: len(sample)}
	if len(latencies) > 0 {
		slices.Sort(latencies)
		r.P50, r.P95, r.P99 = percentile(latencies, 0.50), percentile(latencies, 0.95), percentile(latencies, 0.99)
		r.Hash, r.Empty = fingerprint(sample)
	}
	return r
}

// totalAlloc returns how many bytes the server has allocated since it started.
func totalAlloc(pprof string) (uint64, error) {
	response, err := http.Get(pprof + "/debug/pprof/allocs?debug=1")
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	text, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, err
	}
	_, rest, found := bytes.Cut(text, []byte("\n# TotalAlloc = "))
	if !found {
		return 0, fmt.Errorf("no TotalAlloc in the memory profile, status %d", response.StatusCode)
	}
	number, _, _ := bytes.Cut(rest, []byte("\n"))
	return strconv.ParseUint(string(number), 10, 64)
}

func reason(err error) string {
	var urlError *url.Error
	if errors.As(err, &urlError) {
		if urlError.Timeout() {
			return "timeout"
		}
		return urlError.Err.Error()
	}
	return err.Error()
}

func percentile(sorted []float64, p float64) float64 {
	return sorted[min(len(sorted)-1, int(p*float64(len(sorted))))]
}

func total(counts map[string]int) (sum int) {
	for _, count := range counts {
		sum += count
	}
	return sum
}

// fingerprint hashes the data in a response. Two servers that return the same
// data in a different order, or with other timing information, get the same hash.
func fingerprint(text []byte) (hash string, empty bool) {
	var response struct {
		Data any `json:"data"`
	}
	if err := json.Unmarshal(text, &response); err != nil {
		var plain any
		if json.Unmarshal(text, &plain) != nil {
			return "", true
		}
		response.Data = plain
	}
	if response.Data == nil {
		// Some older endpoints return the data without an envelope.
		_ = json.Unmarshal(text, &response.Data)
	}
	leaves := 0
	canonical := canonicalize(response.Data, &leaves)
	sum := sha256.Sum256([]byte(canonical))
	return hex.EncodeToString(sum[:8]), leaves == 0
}

// volatile fields differ between two identical requests.
var volatile = map[string]bool{"meta": true, "durationMs": true, "rowsScanned": true, "bytesScanned": true, "stepIntervals": true}

func canonicalize(value any, leaves *int) string {
	switch typed := value.(type) {
	case map[string]any:
		keys := make([]string, 0, len(typed))
		for key := range typed {
			if !volatile[key] {
				keys = append(keys, key)
			}
		}
		slices.Sort(keys)
		out := "{"
		for _, key := range keys {
			out += strconv.Quote(key) + ":" + canonicalize(typed[key], leaves) + ","
		}
		return out + "}"
	case []any:
		items := make([]string, len(typed))
		for i, item := range typed {
			*leaves++
			items[i] = canonicalize(item, leaves)
		}
		slices.Sort(items)
		out := bytes.NewBufferString("[")
		for _, item := range items {
			out.WriteString(item)
			out.WriteByte(',')
		}
		return out.String() + "]"
	case float64:
		// Parallel aggregation can change the last digits of a float.
		return strconv.FormatFloat(typed, 'g', 6, 64)
	default:
		return fmt.Sprintf("%#v", typed)
	}
}
