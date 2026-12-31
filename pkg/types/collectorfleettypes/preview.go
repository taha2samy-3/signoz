package collectorfleettypes

import (
	"fmt"
	"hash/fnv"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/SigNoz/signoz/pkg/errors"
	"gopkg.in/yaml.v3"
)

const (
	MaxPreviewSamples     = 50
	DefaultPreviewSamples = 20

	SampleSourceLive     = "live"
	SampleSourceProvided = "provided"

	MetricRuleDropMetric  = "drop_metric"
	MetricRuleKeepMetric  = "keep_metric"
	MetricRuleDropLabel   = "drop_label"
	MetricRuleKeepLabel   = "keep_label"
	MetricRuleRenameLabel = "rename_label"
	MetricRuleSetLabel    = "set_label"

	TraceRuleDropSpan        = "drop_span"
	TraceRuleKeepSpan        = "keep_span"
	TraceRuleSetAttribute    = "set_attribute"
	TraceRuleRemoveAttribute = "remove_attribute"
	TraceRuleRenameAttribute = "rename_attribute"
	TraceRuleRedactAttribute = "redact_attribute"
	TraceRuleTailSample      = "tail_sample"
)

type MetricSample struct {
	Name      string            `json:"name"`
	Labels    map[string]string `json:"labels,omitempty"`
	Value     float64           `json:"value"`
	Timestamp time.Time         `json:"timestamp"`
}

type MetricProcessingRule struct {
	Type   string `json:"type"`
	Match  string `json:"match,omitempty"`
	Label  string `json:"label,omitempty"`
	Target string `json:"target,omitempty"`
	Value  string `json:"value,omitempty"`
}

type MetricPreviewRequest struct {
	Window      string                 `json:"window,omitempty"`
	Limit       int                    `json:"limit,omitempty"`
	MetricName  string                 `json:"metricName,omitempty"`
	JobName     string                 `json:"jobName,omitempty"`
	ClusterName string                 `json:"clusterName,omitempty"`
	Samples     []MetricSample         `json:"samples,omitempty"`
	Rules       []MetricProcessingRule `json:"rules"`
}

type MetricSampleDiff struct {
	Before  MetricSample  `json:"before"`
	After   *MetricSample `json:"after,omitempty"`
	Dropped bool          `json:"dropped"`
	Changes []string      `json:"changes,omitempty"`
}

type MetricPreviewResponse struct {
	SampleSource       string             `json:"sampleSource"`
	BeforeCount        int                `json:"beforeCount"`
	AfterCount         int                `json:"afterCount"`
	DroppedCount       int                `json:"droppedCount"`
	UniqueSeriesBefore int                `json:"uniqueSeriesBefore"`
	UniqueSeriesAfter  int                `json:"uniqueSeriesAfter"`
	ReductionPercent   float64            `json:"reductionPercent"`
	Diffs              []MetricSampleDiff `json:"diffs"`
	GeneratedYAML      string             `json:"generatedYaml,omitempty"`
	Error              string             `json:"error,omitempty"`
}

type TraceSampleSpan struct {
	TraceID     string         `json:"traceId"`
	SpanID      string         `json:"spanId"`
	ServiceName string         `json:"serviceName"`
	Name        string         `json:"name"`
	Kind        string         `json:"kind,omitempty"`
	DurationMs  float64        `json:"durationMs"`
	StatusCode  string         `json:"statusCode"`
	Attributes  map[string]any `json:"attributes,omitempty"`
	Timestamp   time.Time      `json:"timestamp"`
}

type TraceProcessingRule struct {
	Type          string  `json:"type"`
	Service       string  `json:"service,omitempty"`
	NameMatch     string  `json:"nameMatch,omitempty"`
	Key           string  `json:"key,omitempty"`
	Target        string  `json:"target,omitempty"`
	Value         string  `json:"value,omitempty"`
	KeepErrors    bool    `json:"keepErrors,omitempty"`
	MinDurationMs float64 `json:"minDurationMs,omitempty"`
	SamplePercent float64 `json:"samplePercent,omitempty"`
}

type TracePreviewRequest struct {
	Window  string                `json:"window,omitempty"`
	Limit   int                   `json:"limit,omitempty"`
	Service string                `json:"service,omitempty"`
	Filter  string                `json:"filter,omitempty"`
	Spans   []TraceSampleSpan     `json:"spans,omitempty"`
	Rules   []TraceProcessingRule `json:"rules"`
}

type TraceSpanDiff struct {
	Before  TraceSampleSpan  `json:"before"`
	After   *TraceSampleSpan `json:"after,omitempty"`
	Dropped bool             `json:"dropped"`
	Reason  string           `json:"reason,omitempty"`
	Changes []string         `json:"changes,omitempty"`
}

type TracePreviewResponse struct {
	SampleSource     string          `json:"sampleSource"`
	BeforeCount      int             `json:"beforeCount"`
	AfterCount       int             `json:"afterCount"`
	DroppedCount     int             `json:"droppedCount"`
	ReductionPercent float64         `json:"reductionPercent"`
	Diffs            []TraceSpanDiff `json:"diffs"`
	GeneratedYAML    string          `json:"generatedYaml,omitempty"`
	Notes            []string        `json:"notes,omitempty"`
	Error            string          `json:"error,omitempty"`
}

func NormalizePreviewLimit(limit int) int {
	if limit <= 0 {
		return DefaultPreviewSamples
	}
	if limit > MaxPreviewSamples {
		return MaxPreviewSamples
	}
	return limit
}

type compiledMetricRule struct {
	rule    MetricProcessingRule
	nameRe  *regexp.Regexp
	labelRe *regexp.Regexp
}

func compileMetricRules(rules []MetricProcessingRule) ([]compiledMetricRule, error) {
	out := make([]compiledMetricRule, 0, len(rules))
	for i, r := range rules {
		for _, field := range []string{r.Type, r.Match, r.Label, r.Target, r.Value} {
			if containsExpansion(field) {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d: variable expansion syntax (${...}) is not allowed", i+1)
			}
		}
		cr := compiledMetricRule{rule: r}
		switch r.Type {
		case MetricRuleDropMetric, MetricRuleKeepMetric:
			if strings.TrimSpace(r.Match) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (%s): match regex is required", i+1, r.Type)
			}
			re, err := regexp.Compile(r.Match)
			if err != nil {
				return nil, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "rule %d (%s): invalid match regex", i+1, r.Type)
			}
			cr.nameRe = re
		case MetricRuleDropLabel:
			if strings.TrimSpace(r.Label) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (drop_label): label is required", i+1)
			}
			if r.Match != "" {
				re, err := regexp.Compile(r.Match)
				if err != nil {
					return nil, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "rule %d (drop_label): invalid match regex", i+1)
				}
				cr.nameRe = re
			}
		case MetricRuleKeepLabel:
			if strings.TrimSpace(r.Label) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (keep_label): label regex is required", i+1)
			}
			re, err := regexp.Compile(r.Label)
			if err != nil {
				return nil, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "rule %d (keep_label): invalid label regex", i+1)
			}
			cr.labelRe = re
			if r.Match != "" {
				nameRe, err := regexp.Compile(r.Match)
				if err != nil {
					return nil, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "rule %d (keep_label): invalid match regex", i+1)
				}
				cr.nameRe = nameRe
			}
		case MetricRuleRenameLabel:
			if strings.TrimSpace(r.Label) == "" || strings.TrimSpace(r.Target) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (rename_label): label and target are required", i+1)
			}
			if r.Match != "" {
				re, err := regexp.Compile(r.Match)
				if err != nil {
					return nil, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "rule %d (rename_label): invalid match regex", i+1)
				}
				cr.nameRe = re
			}
		case MetricRuleSetLabel:
			if strings.TrimSpace(r.Label) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (set_label): label is required", i+1)
			}
			if r.Match != "" {
				re, err := regexp.Compile(r.Match)
				if err != nil {
					return nil, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "rule %d (set_label): invalid match regex", i+1)
				}
				cr.nameRe = re
			}
		default:
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d: unsupported metric rule type %q", i+1, r.Type)
		}
		out = append(out, cr)
	}
	return out, nil
}

func SimulateMetricsPreview(samples []MetricSample, rules []MetricProcessingRule, sampleSource string) (*MetricPreviewResponse, error) {
	compiled, err := compileMetricRules(rules)
	if err != nil {
		return nil, err
	}
	if len(samples) > MaxPreviewSamples {
		samples = samples[:MaxPreviewSamples]
	}

	beforeSeries := make(map[string]struct{}, len(samples))
	afterSeries := make(map[string]struct{}, len(samples))
	diffs := make([]MetricSampleDiff, 0, len(samples))
	droppedCount := 0

	for _, s := range samples {
		beforeCopy := cloneMetricSample(s)
		beforeSeries[metricSeriesKey(beforeCopy)] = struct{}{}

		cur := cloneMetricSample(s)
		dropped := false
		var changes []string

		for _, cr := range compiled {
			r := cr.rule
			switch r.Type {
			case MetricRuleDropMetric:
				if cr.nameRe.MatchString(cur.Name) {
					dropped = true
					changes = append(changes, fmt.Sprintf("dropped by drop_metric(%s)", r.Match))
				}
			case MetricRuleKeepMetric:
				if !cr.nameRe.MatchString(cur.Name) {
					dropped = true
					changes = append(changes, fmt.Sprintf("dropped by keep_metric(%s)", r.Match))
				}
			case MetricRuleDropLabel:
				if cr.nameRe != nil && !cr.nameRe.MatchString(cur.Name) {
					continue
				}
				if _, ok := cur.Labels[r.Label]; ok {
					delete(cur.Labels, r.Label)
					changes = append(changes, fmt.Sprintf("removed label %s", r.Label))
				}
			case MetricRuleKeepLabel:
				if cr.nameRe != nil && !cr.nameRe.MatchString(cur.Name) {
					continue
				}
				var removed []string
				for k := range cur.Labels {
					if !cr.labelRe.MatchString(k) {
						delete(cur.Labels, k)
						removed = append(removed, k)
					}
				}
				if len(removed) > 0 {
					sort.Strings(removed)
					changes = append(changes, fmt.Sprintf("dropped labels %s", strings.Join(removed, ", ")))
				}
			case MetricRuleRenameLabel:
				if cr.nameRe != nil && !cr.nameRe.MatchString(cur.Name) {
					continue
				}
				if val, ok := cur.Labels[r.Label]; ok {
					delete(cur.Labels, r.Label)
					if cur.Labels == nil {
						cur.Labels = map[string]string{}
					}
					cur.Labels[r.Target] = val
					changes = append(changes, fmt.Sprintf("renamed %s -> %s", r.Label, r.Target))
				}
			case MetricRuleSetLabel:
				if cr.nameRe != nil && !cr.nameRe.MatchString(cur.Name) {
					continue
				}
				if cur.Labels == nil {
					cur.Labels = map[string]string{}
				}
				if prev, ok := cur.Labels[r.Label]; !ok || prev != r.Value {
					cur.Labels[r.Label] = r.Value
					changes = append(changes, fmt.Sprintf("set %s=%q", r.Label, r.Value))
				}
			}
			if dropped {
				break
			}
		}

		if len(cur.Labels) == 0 {
			cur.Labels = nil
		}
		if dropped {
			droppedCount++
			diffs = append(diffs, MetricSampleDiff{
				Before:  beforeCopy,
				Dropped: true,
				Changes: changes,
			})
		} else {
			afterSeries[metricSeriesKey(cur)] = struct{}{}
			afterPtr := cur
			diffs = append(diffs, MetricSampleDiff{
				Before:  beforeCopy,
				After:   &afterPtr,
				Changes: changes,
			})
		}
	}

	uniqueBefore := len(beforeSeries)
	uniqueAfter := len(afterSeries)
	reduction := 0.0
	if uniqueBefore > 0 {
		reduction = math.Round((float64(uniqueBefore-uniqueAfter)/float64(uniqueBefore))*1000) / 10
	}

	yamlStr, err := buildMetricRelabelYAML(rules)
	if err != nil {
		return nil, err
	}
	return &MetricPreviewResponse{
		SampleSource:       sampleSource,
		BeforeCount:        len(samples),
		AfterCount:         len(samples) - droppedCount,
		DroppedCount:       droppedCount,
		UniqueSeriesBefore: uniqueBefore,
		UniqueSeriesAfter:  uniqueAfter,
		ReductionPercent:   reduction,
		Diffs:              diffs,
		GeneratedYAML:      yamlStr,
	}, nil
}

func buildMetricRelabelYAML(rules []MetricProcessingRule) (string, error) {
	relabels := make([]map[string]any, 0, len(rules))
	for _, r := range rules {
		switch r.Type {
		case MetricRuleDropMetric:
			relabels = append(relabels, map[string]any{
				"source_labels": []string{"__name__"},
				"regex":         EscapeCollectorDollar(r.Match),
				"action":        "drop",
			})
		case MetricRuleKeepMetric:
			relabels = append(relabels, map[string]any{
				"source_labels": []string{"__name__"},
				"regex":         EscapeCollectorDollar(r.Match),
				"action":        "keep",
			})
		case MetricRuleDropLabel:
			relabels = append(relabels, map[string]any{
				"regex":  "^" + regexp.QuoteMeta(EscapeCollectorDollar(r.Label)) + "$",
				"action": "labeldrop",
			})
		case MetricRuleKeepLabel:
			relabels = append(relabels, map[string]any{
				"regex":  EscapeCollectorDollar(r.Label),
				"action": "labelkeep",
			})
		case MetricRuleRenameLabel:
			relabels = append(relabels, map[string]any{
				"source_labels": []string{EscapeCollectorDollar(r.Label)},
				"target_label":  EscapeCollectorDollar(r.Target),
				"action":        "replace",
			})
		case MetricRuleSetLabel:
			entry := map[string]any{
				"target_label": EscapeCollectorDollar(r.Label),
				"replacement":  EscapeCollectorDollar(r.Value),
				"action":       "replace",
			}
			if r.Match != "" {
				entry["source_labels"] = []string{"__name__"}
				entry["regex"] = EscapeCollectorDollar(r.Match)
			}
			relabels = append(relabels, entry)
		}
	}
	doc := map[string]any{
		"receivers": map[string]any{
			"prometheus": map[string]any{
				"config": map[string]any{
					"scrape_configs": []any{
						map[string]any{
							"metric_relabel_configs": relabels,
						},
					},
				},
			},
		},
	}
	b, err := yaml.Marshal(doc)
	if err != nil {
		return "", errors.WrapInternalf(err, errors.CodeInternal, "failed to marshal metric rules yaml")
	}
	return string(b), nil
}

type compiledTraceRule struct {
	rule   TraceProcessingRule
	nameRe *regexp.Regexp
}

func compileTraceRules(rules []TraceProcessingRule) ([]compiledTraceRule, error) {
	out := make([]compiledTraceRule, 0, len(rules))
	for i, r := range rules {
		for _, field := range []string{r.Type, r.Service, r.NameMatch, r.Key, r.Target, r.Value} {
			if containsExpansion(field) {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d: variable expansion syntax (${...}) is not allowed", i+1)
			}
		}
		cr := compiledTraceRule{rule: r}
		if r.NameMatch != "" {
			re, err := regexp.Compile(r.NameMatch)
			if err != nil {
				return nil, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "rule %d (%s): invalid nameMatch regex", i+1, r.Type)
			}
			cr.nameRe = re
		}
		switch r.Type {
		case TraceRuleDropSpan, TraceRuleKeepSpan:
			if strings.TrimSpace(r.Service) == "" && strings.TrimSpace(r.NameMatch) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (%s): service or nameMatch is required", i+1, r.Type)
			}
		case TraceRuleSetAttribute:
			if strings.TrimSpace(r.Key) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (set_attribute): key is required", i+1)
			}
		case TraceRuleRemoveAttribute, TraceRuleRedactAttribute:
			if strings.TrimSpace(r.Key) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (%s): key is required", i+1, r.Type)
			}
		case TraceRuleRenameAttribute:
			if strings.TrimSpace(r.Key) == "" || strings.TrimSpace(r.Target) == "" {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (rename_attribute): key and target are required", i+1)
			}
		case TraceRuleTailSample:
			if r.MinDurationMs < 0 {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (tail_sample): minDurationMs cannot be negative", i+1)
			}
			if r.SamplePercent < 0 || r.SamplePercent > 100 {
				return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d (tail_sample): samplePercent must be between 0 and 100", i+1)
			}
		default:
			return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "rule %d: unsupported trace rule type %q", i+1, r.Type)
		}
		out = append(out, cr)
	}
	return out, nil
}

func spanMatches(span TraceSampleSpan, cr compiledTraceRule) bool {
	if cr.rule.Service != "" && span.ServiceName != cr.rule.Service {
		return false
	}
	if cr.nameRe != nil && !cr.nameRe.MatchString(span.Name) {
		return false
	}
	return true
}

func SimulateTracesPreview(spans []TraceSampleSpan, rules []TraceProcessingRule, sampleSource string) (*TracePreviewResponse, error) {
	compiled, err := compileTraceRules(rules)
	if err != nil {
		return nil, err
	}
	if len(spans) > MaxPreviewSamples {
		spans = spans[:MaxPreviewSamples]
	}

	diffs := make([]TraceSpanDiff, 0, len(spans))
	droppedCount := 0
	hasTailSample := false

	for _, s := range spans {
		beforeCopy := cloneTraceSpan(s)
		cur := cloneTraceSpan(s)
		dropped := false
		reason := ""
		var changes []string

		for _, cr := range compiled {
			r := cr.rule
			switch r.Type {
			case TraceRuleDropSpan:
				if spanMatches(cur, cr) {
					dropped = true
					reason = "matched drop_span rule"
				}
			case TraceRuleKeepSpan:
				if !spanMatches(cur, cr) {
					dropped = true
					reason = "excluded by keep_span rule"
				}
			case TraceRuleSetAttribute:
				if !spanMatches(cur, cr) {
					continue
				}
				if cur.Attributes == nil {
					cur.Attributes = map[string]any{}
				}
				cur.Attributes[r.Key] = r.Value
				changes = append(changes, fmt.Sprintf("set %s=%q", r.Key, r.Value))
			case TraceRuleRemoveAttribute:
				if !spanMatches(cur, cr) {
					continue
				}
				if _, ok := cur.Attributes[r.Key]; ok {
					delete(cur.Attributes, r.Key)
					changes = append(changes, fmt.Sprintf("removed %s", r.Key))
				}
			case TraceRuleRenameAttribute:
				if !spanMatches(cur, cr) {
					continue
				}
				if val, ok := cur.Attributes[r.Key]; ok {
					delete(cur.Attributes, r.Key)
					if cur.Attributes == nil {
						cur.Attributes = map[string]any{}
					}
					cur.Attributes[r.Target] = val
					changes = append(changes, fmt.Sprintf("renamed %s -> %s", r.Key, r.Target))
				}
			case TraceRuleRedactAttribute:
				if !spanMatches(cur, cr) {
					continue
				}
				if _, ok := cur.Attributes[r.Key]; ok {
					cur.Attributes[r.Key] = "[REDACTED]"
					changes = append(changes, fmt.Sprintf("redacted %s", r.Key))
				}
			case TraceRuleTailSample:
				hasTailSample = true
				switch {
				case r.KeepErrors && strings.EqualFold(cur.StatusCode, "ERROR"):
					reason = "kept: error span"
				case r.MinDurationMs > 0 && cur.DurationMs >= r.MinDurationMs:
					reason = fmt.Sprintf("kept: slow span (>= %.0f ms)", r.MinDurationMs)
				case r.SamplePercent > 0 && traceHashBucket(cur.TraceID, cur.SpanID) < r.SamplePercent:
					reason = fmt.Sprintf("kept: sampled (%.0f%%)", r.SamplePercent)
				default:
					dropped = true
					reason = "dropped by tail_sample"
				}
			}
			if dropped {
				break
			}
		}

		if len(cur.Attributes) == 0 {
			cur.Attributes = nil
		}
		if dropped {
			droppedCount++
			diffs = append(diffs, TraceSpanDiff{
				Before:  beforeCopy,
				Dropped: true,
				Reason:  reason,
				Changes: changes,
			})
		} else {
			afterPtr := cur
			diffs = append(diffs, TraceSpanDiff{
				Before:  beforeCopy,
				After:   &afterPtr,
				Reason:  reason,
				Changes: changes,
			})
		}
	}

	reduction := 0.0
	if len(spans) > 0 {
		reduction = math.Round((float64(droppedCount)/float64(len(spans)))*1000) / 10
	}

	yamlStr, err := buildTraceProcessorsYAML(rules)
	if err != nil {
		return nil, err
	}
	notes := []string{
		"For AI (gen_ai.*) span mapping rules, SigNoz also exposes POST /api/v1/span_mapper_groups/test.",
	}
	if hasTailSample {
		notes = append([]string{"tail_sampling requires all spans of a trace to reach a single collector."}, notes...)
	}

	return &TracePreviewResponse{
		SampleSource:     sampleSource,
		BeforeCount:      len(spans),
		AfterCount:       len(spans) - droppedCount,
		DroppedCount:     droppedCount,
		ReductionPercent: reduction,
		Diffs:            diffs,
		GeneratedYAML:    yamlStr,
		Notes:            notes,
	}, nil
}

func buildTraceProcessorsYAML(rules []TraceProcessingRule) (string, error) {
	processors := map[string]any{}
	var filterConds []string
	var attrActions []map[string]any
	var tailPolicies []map[string]any

	for i, r := range rules {
		switch r.Type {
		case TraceRuleDropSpan, TraceRuleKeepSpan:
			var parts []string
			if r.Service != "" {
				parts = append(parts, fmt.Sprintf(`resource.attributes["service.name"] == %q`, EscapeCollectorDollar(r.Service)))
			}
			if r.NameMatch != "" {
				parts = append(parts, fmt.Sprintf(`IsMatch(name, %q)`, EscapeCollectorDollar(r.NameMatch)))
			}
			expr := strings.Join(parts, " and ")
			if r.Type == TraceRuleKeepSpan {
				expr = "not (" + expr + ")"
			}
			filterConds = append(filterConds, expr)
		case TraceRuleSetAttribute:
			attrActions = append(attrActions, map[string]any{
				"key":    EscapeCollectorDollar(r.Key),
				"value":  EscapeCollectorDollar(r.Value),
				"action": "upsert",
			})
		case TraceRuleRemoveAttribute:
			attrActions = append(attrActions, map[string]any{
				"key":    EscapeCollectorDollar(r.Key),
				"action": "delete",
			})
		case TraceRuleRenameAttribute:
			attrActions = append(attrActions,
				map[string]any{
					"key":            EscapeCollectorDollar(r.Target),
					"from_attribute": EscapeCollectorDollar(r.Key),
					"action":         "insert",
				},
				map[string]any{
					"key":    EscapeCollectorDollar(r.Key),
					"action": "delete",
				},
			)
		case TraceRuleRedactAttribute:
			attrActions = append(attrActions, map[string]any{
				"key":    EscapeCollectorDollar(r.Key),
				"value":  "[REDACTED]",
				"action": "update",
			})
		case TraceRuleTailSample:
			if r.KeepErrors {
				tailPolicies = append(tailPolicies, map[string]any{
					"name":        fmt.Sprintf("errors-%d", i+1),
					"type":        "status_code",
					"status_code": map[string]any{"status_codes": []string{"ERROR"}},
				})
			}
			if r.MinDurationMs > 0 {
				tailPolicies = append(tailPolicies, map[string]any{
					"name":    fmt.Sprintf("slow-%d", i+1),
					"type":    "latency",
					"latency": map[string]any{"threshold_ms": int64(r.MinDurationMs)},
				})
			}
			if r.SamplePercent > 0 {
				tailPolicies = append(tailPolicies, map[string]any{
					"name":          fmt.Sprintf("sample-%d", i+1),
					"type":          "probabilistic",
					"probabilistic": map[string]any{"sampling_percentage": r.SamplePercent},
				})
			}
		}
	}

	if len(filterConds) > 0 {
		processors["filter/traces"] = map[string]any{
			"traces": map[string]any{"span": filterConds},
		}
	}
	if len(attrActions) > 0 {
		processors["attributes/traces"] = map[string]any{
			"actions": attrActions,
		}
	}
	if len(tailPolicies) > 0 {
		processors["tail_sampling"] = map[string]any{
			"policies": tailPolicies,
		}
	}

	doc := map[string]any{"processors": processors}
	b, err := yaml.Marshal(doc)
	if err != nil {
		return "", errors.WrapInternalf(err, errors.CodeInternal, "failed to marshal trace rules yaml")
	}
	return string(b), nil
}

func cloneMetricSample(s MetricSample) MetricSample {
	cp := s
	if s.Labels != nil {
		cp.Labels = make(map[string]string, len(s.Labels))
		for k, v := range s.Labels {
			cp.Labels[k] = v
		}
	}
	return cp
}

func cloneTraceSpan(s TraceSampleSpan) TraceSampleSpan {
	cp := s
	if s.Attributes != nil {
		cp.Attributes = make(map[string]any, len(s.Attributes))
		for k, v := range s.Attributes {
			cp.Attributes[k] = v
		}
	}
	return cp
}

func metricSeriesKey(s MetricSample) string {
	if len(s.Labels) == 0 {
		return s.Name
	}
	keys := make([]string, 0, len(s.Labels))
	for k := range s.Labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(s.Name)
	for _, k := range keys {
		b.WriteByte(0)
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(s.Labels[k])
	}
	return b.String()
}

func traceHashBucket(traceID, spanID string) float64 {
	id := traceID
	if id == "" {
		id = spanID
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(id))
	return float64(h.Sum64()%10000) / 100.0
}
