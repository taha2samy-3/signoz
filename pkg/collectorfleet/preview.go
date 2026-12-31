package collectorfleet

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types/collectorfleettypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/SigNoz/signoz/pkg/valuer"
)

func (s *service) PreviewMetricsRules(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.MetricPreviewRequest) (*collectorfleettypes.MetricPreviewResponse, error) {
	if req == nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "request body is required")
	}
	limit := collectorfleettypes.NormalizePreviewLimit(req.Limit)

	if len(req.Samples) > 0 {
		samples := req.Samples
		if len(samples) > limit {
			samples = samples[:limit]
		}
		return collectorfleettypes.SimulateMetricsPreview(samples, req.Rules, collectorfleettypes.SampleSourceProvided)
	}

	_, duration, err := collectorfleettypes.ParseStatusWindow(req.Window)
	if err != nil {
		return nil, err
	}
	for _, field := range []string{req.MetricName, req.JobName, req.ClusterName} {
		if strings.Contains(field, "${") {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
		}
	}

	s.mu.RLock()
	q := s.querier
	s.mu.RUnlock()
	if q == nil {
		resp, err := collectorfleettypes.SimulateMetricsPreview(nil, req.Rules, collectorfleettypes.SampleSourceLive)
		if err != nil {
			return nil, err
		}
		resp.Error = "metrics querier is not configured"
		return resp, nil
	}

	var matchers []string
	if m := strings.TrimSpace(req.MetricName); m != "" {
		matchers = append(matchers, "__name__="+strconv.Quote(m))
	}
	if j := strings.TrimSpace(req.JobName); j != "" {
		matchers = append(matchers, "job="+strconv.Quote(j))
	}
	if c := strings.TrimSpace(req.ClusterName); c != "" {
		matchers = append(matchers, `"k8s.cluster.name"=`+strconv.Quote(c))
	}
	if len(matchers) == 0 {
		matchers = append(matchers, `__name__!=""`)
	}

	now := s.now()
	series, err := runPromQuery(ctx, q, orgID, uint64(now.Add(-duration).UnixMilli()), uint64(now.UnixMilli()), "{"+strings.Join(matchers, ",")+"}")
	if err != nil {
		resp, simErr := collectorfleettypes.SimulateMetricsPreview(nil, req.Rules, collectorfleettypes.SampleSourceLive)
		if simErr != nil {
			return nil, simErr
		}
		resp.Error = err.Error()
		return resp, nil
	}

	samples := make([]collectorfleettypes.MetricSample, 0, min(len(series), limit))
	for _, ts := range series {
		name := labelValue(ts.Labels, "__name__")
		if name == "" {
			continue
		}
		val, tsTime, ok := latestValidPoint(ts)
		if !ok {
			continue
		}
		labels := map[string]string{}
		for _, lbl := range ts.Labels {
			if lbl == nil || lbl.Key.Name == "__name__" {
				continue
			}
			if str, ok := lbl.Value.(string); ok {
				labels[lbl.Key.Name] = str
			}
		}
		if len(labels) == 0 {
			labels = nil
		}
		samples = append(samples, collectorfleettypes.MetricSample{
			Name:      name,
			Labels:    labels,
			Value:     val,
			Timestamp: tsTime,
		})
		if len(samples) >= limit {
			break
		}
	}
	return collectorfleettypes.SimulateMetricsPreview(samples, req.Rules, collectorfleettypes.SampleSourceLive)
}

func (s *service) PreviewTracesRules(ctx context.Context, orgID valuer.UUID, req *collectorfleettypes.TracePreviewRequest) (*collectorfleettypes.TracePreviewResponse, error) {
	if req == nil {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "request body is required")
	}
	limit := collectorfleettypes.NormalizePreviewLimit(req.Limit)

	if len(req.Spans) > 0 {
		spans := req.Spans
		if len(spans) > limit {
			spans = spans[:limit]
		}
		return collectorfleettypes.SimulateTracesPreview(spans, req.Rules, collectorfleettypes.SampleSourceProvided)
	}

	_, duration, err := collectorfleettypes.ParseStatusWindow(req.Window)
	if err != nil {
		return nil, err
	}
	for _, field := range []string{req.Service, req.Filter} {
		if strings.Contains(field, "${") {
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "variable expansion syntax (${...}) is not allowed")
		}
	}

	s.mu.RLock()
	q := s.querier
	s.mu.RUnlock()
	if q == nil {
		resp, err := collectorfleettypes.SimulateTracesPreview(nil, req.Rules, collectorfleettypes.SampleSourceLive)
		if err != nil {
			return nil, err
		}
		resp.Error = "traces querier is not configured"
		return resp, nil
	}

	var filterParts []string
	if svcName := strings.TrimSpace(req.Service); svcName != "" {
		escaped := strings.ReplaceAll(svcName, `'`, `\'`)
		filterParts = append(filterParts, fmt.Sprintf(`service.name = '%s'`, escaped))
	}
	if extra := strings.TrimSpace(req.Filter); extra != "" {
		filterParts = append(filterParts, "("+extra+")")
	}

	now := s.now()
	res, err := q.QueryRange(ctx, orgID, &qbtypes.QueryRangeRequest{
		SchemaVersion: "v1",
		Start:         uint64(now.Add(-duration).UnixMilli()),
		End:           uint64(now.UnixMilli()),
		RequestType:   qbtypes.RequestTypeRaw,
		NoCache:       true,
		CompositeQuery: qbtypes.CompositeQuery{
			Queries: []qbtypes.QueryEnvelope{{
				Type: qbtypes.QueryTypeBuilder,
				Spec: qbtypes.QueryBuilderQuery[qbtypes.TraceAggregation]{
					Name:   "A",
					Signal: telemetrytypes.SignalTraces,
					Filter: &qbtypes.Filter{Expression: strings.Join(filterParts, " AND ")},
					Limit:  limit,
					SelectFields: []telemetrytypes.TelemetryFieldKey{
						{Name: "service.name", FieldContext: telemetrytypes.FieldContextResource, FieldDataType: telemetrytypes.FieldDataTypeString},
						{Name: "name", FieldContext: telemetrytypes.FieldContextSpan, FieldDataType: telemetrytypes.FieldDataTypeString},
						{Name: "duration_nano", FieldContext: telemetrytypes.FieldContextSpan, FieldDataType: telemetrytypes.FieldDataTypeNumber},
						{Name: "status_code_string", FieldContext: telemetrytypes.FieldContextSpan, FieldDataType: telemetrytypes.FieldDataTypeString},
						{Name: "has_error", FieldContext: telemetrytypes.FieldContextSpan, FieldDataType: telemetrytypes.FieldDataTypeBool},
					},
				},
			}},
		},
	})
	if err != nil {
		resp, simErr := collectorfleettypes.SimulateTracesPreview(nil, req.Rules, collectorfleettypes.SampleSourceLive)
		if simErr != nil {
			return nil, simErr
		}
		resp.Error = err.Error()
		return resp, nil
	}

	spans := extractRawSpans(res, limit)
	return collectorfleettypes.SimulateTracesPreview(spans, req.Rules, collectorfleettypes.SampleSourceLive)
}

func extractRawSpans(res *qbtypes.QueryRangeResponse, limit int) []collectorfleettypes.TraceSampleSpan {
	if res == nil {
		return nil
	}
	var out []collectorfleettypes.TraceSampleSpan
	for _, r := range res.Data.Results {
		raw, ok := r.(*qbtypes.RawData)
		if !ok {
			continue
		}
		for _, row := range raw.Rows {
			if row == nil {
				continue
			}
			span := collectorfleettypes.TraceSampleSpan{
				Timestamp: row.Timestamp.UTC(),
			}
			hasError := false
			attrs := map[string]any{}
			for k, v := range row.Data {
				switch k {
				case "trace_id", "traceId":
					span.TraceID = fmt.Sprint(v)
				case "span_id", "spanId":
					span.SpanID = fmt.Sprint(v)
				case "service.name", "serviceName":
					span.ServiceName = fmt.Sprint(v)
				case "name":
					span.Name = fmt.Sprint(v)
				case "kind_string", "kind":
					span.Kind = fmt.Sprint(v)
				case "duration_nano":
					if ns, ok := toFloat64(v); ok {
						span.DurationMs = ns / 1e6
					}
				case "duration_ms", "durationMs":
					if ms, ok := toFloat64(v); ok {
						span.DurationMs = ms
					}
				case "status_code_string", "statusCode":
					span.StatusCode = fmt.Sprint(v)
				case "has_error":
					if b, ok := v.(bool); ok && b {
						hasError = true
					}
				case "timestamp":
					if span.Timestamp.IsZero() {
						if t, ok := v.(time.Time); ok {
							span.Timestamp = t.UTC()
						}
					}
				default:
					attrs[k] = v
				}
			}
			if hasError {
				span.StatusCode = "ERROR"
			} else if span.StatusCode == "" {
				span.StatusCode = "OK"
			}
			if len(attrs) > 0 {
				span.Attributes = attrs
			}
			out = append(out, span)
			if len(out) >= limit {
				return out
			}
		}
	}
	return out
}

func toFloat64(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case uint64:
		return float64(n), true
	case string:
		parsed, err := strconv.ParseFloat(n, 64)
		return parsed, err == nil
	default:
		return 0, false
	}
}
