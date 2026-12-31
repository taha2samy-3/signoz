package collectorfleet

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/querier/queriertest"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPreviewMetricsRules_AllRulesAndCardinalityCollapse(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)

	now := time.Now().UTC()
	samples := []collectorfleettypes.MetricSample{
		{Name: "http_requests_total", Labels: map[string]string{"pod": "p1", "env": "prod", "old": "v1"}, Value: 10, Timestamp: now},
		{Name: "http_requests_total", Labels: map[string]string{"pod": "p2", "env": "prod", "old": "v1"}, Value: 20, Timestamp: now},
		{Name: "debug_internal_gauge", Labels: map[string]string{"pod": "p1"}, Value: 1, Timestamp: now},
		{Name: "cpu_usage", Labels: map[string]string{"env": "prod", "extra": "x"}, Value: 0.4, Timestamp: now},
	}

	resp, err := svc.PreviewMetricsRules(ctx, orgA, &collectorfleettypes.MetricPreviewRequest{
		Samples: samples,
		Rules: []collectorfleettypes.MetricProcessingRule{
			{Type: collectorfleettypes.MetricRuleDropMetric, Match: "^debug_"},
			{Type: collectorfleettypes.MetricRuleDropLabel, Label: "pod"},
			{Type: collectorfleettypes.MetricRuleRenameLabel, Label: "old", Target: "version"},
			{Type: collectorfleettypes.MetricRuleSetLabel, Label: "tier", Value: "web$1"},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.SampleSourceProvided, resp.SampleSource)
	assert.Equal(t, 4, resp.BeforeCount)
	assert.Equal(t, 3, resp.AfterCount)
	assert.Equal(t, 1, resp.DroppedCount)
	// 4 unique series collapse to 2 (http_requests_total merges after dropping pod, debug dropped, cpu stays).
	assert.Equal(t, 4, resp.UniqueSeriesBefore)
	assert.Equal(t, 2, resp.UniqueSeriesAfter)
	assert.InDelta(t, 50.0, resp.ReductionPercent, 0.1)

	require.Len(t, resp.Diffs, 4)
	assert.False(t, resp.Diffs[0].Dropped)
	assert.Equal(t, map[string]string{"env": "prod", "version": "v1", "tier": "web$1"}, resp.Diffs[0].After.Labels)
	assert.True(t, resp.Diffs[2].Dropped)
	assert.Contains(t, resp.GeneratedYAML, "web$$1")
	assert.Contains(t, resp.GeneratedYAML, "metric_relabel_configs")

	// keep_metric and keep_label rules.
	keepResp, err := svc.PreviewMetricsRules(ctx, orgA, &collectorfleettypes.MetricPreviewRequest{
		Samples: samples,
		Rules: []collectorfleettypes.MetricProcessingRule{
			{Type: collectorfleettypes.MetricRuleKeepMetric, Match: "^cpu_"},
			{Type: collectorfleettypes.MetricRuleKeepLabel, Label: "^env$"},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, 1, keepResp.AfterCount)
	assert.Equal(t, 3, keepResp.DroppedCount)
	assert.Equal(t, map[string]string{"env": "prod"}, keepResp.Diffs[3].After.Labels)
}

func TestPreviewMetricsRules_LiveFetchAndValidation(t *testing.T) {
	ctx := t.Context()
	svc, _, orgA, _ := newTestFleet(t)

	nowMs := time.Now().UTC().UnixMilli()
	var capturedExpr string
	svc.SetQuerier(&queriertest.MockQuerier{
		QueryRangeFunc: func(_ context.Context, _ valuer.UUID, req *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
			capturedExpr = req.CompositeQuery.Queries[0].Spec.(qbtypes.PromQuery).Query
			return makeTSResp([]*qbtypes.TimeSeries{{
				Labels: []*qbtypes.Label{
					promLabel("__name__", "http_requests_total"),
					promLabel("job", "payments"),
					promLabel("k8s.cluster.name", "prod"),
				},
				Values: []*qbtypes.TimeSeriesValue{{Timestamp: nowMs, Value: 99}},
			}}), nil
		},
	})

	resp, err := svc.PreviewMetricsRules(ctx, orgA, &collectorfleettypes.MetricPreviewRequest{
		Window:      "1h",
		MetricName:  "http_requests_total",
		JobName:     "payments",
		ClusterName: "prod",
		Rules:       []collectorfleettypes.MetricProcessingRule{{Type: collectorfleettypes.MetricRuleDropLabel, Label: "job"}},
	})
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.SampleSourceLive, resp.SampleSource)
	assert.Equal(t, 1, resp.BeforeCount)
	assert.Contains(t, capturedExpr, `__name__="http_requests_total"`)
	assert.Contains(t, capturedExpr, `job="payments"`)
	assert.Contains(t, capturedExpr, `"k8s.cluster.name"="prod"`)

	// Invalid regex and ${...} are rejected.
	_, err = svc.PreviewMetricsRules(ctx, orgA, &collectorfleettypes.MetricPreviewRequest{
		Samples: []collectorfleettypes.MetricSample{{Name: "a"}},
		Rules:   []collectorfleettypes.MetricProcessingRule{{Type: collectorfleettypes.MetricRuleDropMetric, Match: "["}},
	})
	assert.Error(t, err)

	_, err = svc.PreviewMetricsRules(ctx, orgA, &collectorfleettypes.MetricPreviewRequest{
		MetricName: "${env:METRIC}",
	})
	assert.Error(t, err)
}

func TestPreviewTracesRules_AllRulesTailSampleAndLiveFetch(t *testing.T) {
	ctx := t.Context()
	svc, h, orgA, _ := newTestFleet(t)

	now := time.Now().UTC()
	spans := []collectorfleettypes.TraceSampleSpan{
		{TraceID: "t1", SpanID: "s1", ServiceName: "payments", Name: "GET /health", DurationMs: 5, StatusCode: "OK", Timestamp: now},
		{TraceID: "t2", SpanID: "s2", ServiceName: "payments", Name: "POST /charge", DurationMs: 120, StatusCode: "ERROR", Attributes: map[string]any{"user.email": "a@b.com", "old": "1", "drop_me": "bye"}, Timestamp: now},
		{TraceID: "t3", SpanID: "s3", ServiceName: "payments", Name: "GET /slow", DurationMs: 850, StatusCode: "OK", Timestamp: now},
		{TraceID: "t4", SpanID: "s4", ServiceName: "payments", Name: "GET /fast", DurationMs: 12, StatusCode: "OK", Timestamp: now},
	}

	resp, err := svc.PreviewTracesRules(ctx, orgA, &collectorfleettypes.TracePreviewRequest{
		Spans: spans,
		Rules: []collectorfleettypes.TraceProcessingRule{
			{Type: collectorfleettypes.TraceRuleDropSpan, NameMatch: "/health$"},
			{Type: collectorfleettypes.TraceRuleRedactAttribute, Key: "user.email"},
			{Type: collectorfleettypes.TraceRuleRemoveAttribute, Key: "drop_me"},
			{Type: collectorfleettypes.TraceRuleRenameAttribute, Key: "old", Target: "new"},
			{Type: collectorfleettypes.TraceRuleSetAttribute, Key: "env", Value: "prod$1"},
			{Type: collectorfleettypes.TraceRuleTailSample, KeepErrors: true, MinDurationMs: 500, SamplePercent: 0},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.SampleSourceProvided, resp.SampleSource)
	assert.Equal(t, 4, resp.BeforeCount)
	assert.Equal(t, 2, resp.AfterCount) // error span + slow span kept
	assert.Equal(t, 2, resp.DroppedCount)
	assert.InDelta(t, 50.0, resp.ReductionPercent, 0.1)

	assert.True(t, resp.Diffs[0].Dropped)
	assert.Equal(t, "matched drop_span rule", resp.Diffs[0].Reason)

	require.NotNil(t, resp.Diffs[1].After)
	assert.Equal(t, "kept: error span", resp.Diffs[1].Reason)
	assert.Equal(t, "[REDACTED]", resp.Diffs[1].After.Attributes["user.email"])
	assert.Equal(t, "1", resp.Diffs[1].After.Attributes["new"])
	assert.Equal(t, "prod$1", resp.Diffs[1].After.Attributes["env"])
	_, hasDrop := resp.Diffs[1].After.Attributes["drop_me"]
	assert.False(t, hasDrop)

	assert.Equal(t, "kept: slow span (>= 500 ms)", resp.Diffs[2].Reason)
	assert.True(t, resp.Diffs[3].Dropped)
	assert.Contains(t, resp.GeneratedYAML, "tail_sampling")
	assert.Contains(t, resp.GeneratedYAML, "from_attribute: old")
	assert.Contains(t, resp.GeneratedYAML, "prod$$1")
	require.GreaterOrEqual(t, len(resp.Notes), 2)
	assert.Contains(t, resp.Notes[0], "single collector")

	// Live raw span fetch via MockQuerier.
	svc.SetQuerier(&queriertest.MockQuerier{
		QueryRangeFunc: func(_ context.Context, _ valuer.UUID, req *qbtypes.QueryRangeRequest) (*qbtypes.QueryRangeResponse, error) {
			assert.Equal(t, qbtypes.RequestTypeRaw, req.RequestType)
			return &qbtypes.QueryRangeResponse{
				Type: qbtypes.RequestTypeRaw,
				Data: qbtypes.QueryData{
					Results: []any{
						&qbtypes.RawData{
							QueryName: "A",
							Rows: []*qbtypes.RawRow{{
								Timestamp: now,
								Data: map[string]any{
									"trace_id":           "abc",
									"span_id":            "def",
									"service.name":       "checkout",
									"name":               "POST /pay",
									"duration_nano":      float64(250_000_000),
									"status_code_string": "OK",
									"has_error":          true,
								},
							}},
						},
					},
				},
			}, nil
		},
	})
	liveResp, err := svc.PreviewTracesRules(ctx, orgA, &collectorfleettypes.TracePreviewRequest{
		Window:  "15m",
		Service: "checkout",
		Rules:   []collectorfleettypes.TraceProcessingRule{{Type: collectorfleettypes.TraceRuleTailSample, KeepErrors: true}},
	})
	require.NoError(t, err)
	assert.Equal(t, collectorfleettypes.SampleSourceLive, liveResp.SampleSource)
	assert.Equal(t, 1, liveResp.AfterCount)
	assert.Equal(t, "ERROR", liveResp.Diffs[0].Before.StatusCode)
	assert.InDelta(t, 250.0, liveResp.Diffs[0].Before.DurationMs, 0.01)

	// Viewer handler strips generatedYaml while preserving diff results.
	req := httptest.NewRequest(http.MethodPost, "/preview/traces", strings.NewReader(`{"spans":[{"traceId":"t1","spanId":"s1","serviceName":"a","name":"op","durationMs":10,"statusCode":"OK"}],"rules":[{"type":"set_attribute","key":"k","value":"v"}]}`))
	rctx := authtypes.NewContextWithClaims(req.Context(), authtypes.Claims{OrgID: orgA.StringValue(), UserID: "u1"})
	rr := httptest.NewRecorder()
	h.PreviewTracesRules(rr, req.WithContext(ContextWithCanViewYAML(rctx, false)))
	require.Equal(t, http.StatusOK, rr.Code)
	var env struct {
		Data collectorfleettypes.TracePreviewResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rr.Body.Bytes(), &env))
	assert.Empty(t, env.Data.GeneratedYAML)
	assert.Equal(t, 1, env.Data.AfterCount)

	// Invalid samplePercent and invalid regex are rejected.
	_, err = svc.PreviewTracesRules(ctx, orgA, &collectorfleettypes.TracePreviewRequest{
		Spans: spans,
		Rules: []collectorfleettypes.TraceProcessingRule{{Type: collectorfleettypes.TraceRuleTailSample, SamplePercent: 150}},
	})
	assert.Error(t, err)
	_, err = svc.PreviewTracesRules(ctx, orgA, &collectorfleettypes.TracePreviewRequest{
		Spans: spans,
		Rules: []collectorfleettypes.TraceProcessingRule{{Type: collectorfleettypes.TraceRuleDropSpan, NameMatch: "("}},
	})
	assert.Error(t, err)
}
