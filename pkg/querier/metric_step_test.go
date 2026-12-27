package querier

import (
	"context"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/flagger"
	"github.com/SigNoz/signoz/pkg/flagger/flaggertest"
	"github.com/SigNoz/signoz/pkg/instrumentation/instrumentationtest"
	"github.com/SigNoz/signoz/pkg/types/metrictypes"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/SigNoz/signoz/pkg/types/telemetrytypes/telemetrytypestest"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMetricStepInterval(t *testing.T) {
	testCases := []struct {
		name               string
		timeRange          time.Duration
		step               time.Duration
		reportingIntervals map[string]time.Duration
		reduced            map[string]bool
		expectedStep       time.Duration
		expectedWarnings   int
	}{
		{
			name:               "StepOfTheReportingInterval_IsKept",
			timeRange:          15 * time.Minute,
			step:               10 * time.Second,
			reportingIntervals: map[string]time.Duration{"k8s.pod.cpu.usage": 10 * time.Second},
			expectedStep:       10 * time.Second,
		},
		{
			name:               "StepBelowTheReportingInterval_IsRaisedToIt",
			timeRange:          15 * time.Minute,
			step:               5 * time.Second,
			reportingIntervals: map[string]time.Duration{"k8s.pod.cpu.usage": 30 * time.Second},
			expectedStep:       30 * time.Second,
			expectedWarnings:   1,
		},
		{
			name:      "SlowerNameOfTheFamily_SetsTheMinimum",
			timeRange: 15 * time.Minute,
			step:      10 * time.Second,
			reportingIntervals: map[string]time.Duration{
				"k8s.pod.cpu.usage":       10 * time.Second,
				"k8s.pod.cpu.utilization": 30 * time.Second,
			},
			expectedStep:     30 * time.Second,
			expectedWarnings: 1,
		},
		{
			name:             "UnknownReportingInterval_IsRaisedToAMinute",
			timeRange:        15 * time.Minute,
			step:             10 * time.Second,
			expectedStep:     time.Minute,
			expectedWarnings: 1,
		},
		{
			name:               "LongRange_IsRaisedToAMinute",
			timeRange:          6 * time.Hour,
			step:               10 * time.Second,
			reportingIntervals: map[string]time.Duration{"k8s.pod.cpu.usage": 10 * time.Second},
			expectedStep:       time.Minute,
			expectedWarnings:   1,
		},
		{
			name:               "NoStep_StaysAtAMinute",
			timeRange:          15 * time.Minute,
			reportingIntervals: map[string]time.Duration{"k8s.pod.cpu.usage": 10 * time.Second},
			expectedStep:       time.Minute,
		},
		{
			name:               "ReducedMetric_IsRaisedToItsBuckets",
			timeRange:          15 * time.Minute,
			step:               10 * time.Second,
			reportingIntervals: map[string]time.Duration{"k8s.pod.cpu.usage": 10 * time.Second},
			reduced:            map[string]bool{"k8s.pod.cpu.usage": true},
			expectedStep:       time.Minute,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			metadataStore := telemetrytypestest.NewMockMetadataStore()
			metadataStore.TypeMap = map[string]metrictypes.Type{"k8s.pod.cpu.usage": metrictypes.GaugeType}
			metadataStore.ReportingIntervalMap = testCase.reportingIntervals
			metadataStore.ReducedMap = testCase.reduced
			q := &querier{
				logger:        instrumentationtest.New().Logger(),
				metadataStore: metadataStore,
				fl: flaggertest.WithBooleanFlags(t, map[string]bool{
					flagger.FeatureResolveSemconvMetricFamilies.String(): true,
				}),
			}
			queries := []qbtypes.QueryEnvelope{{
				Type: qbtypes.QueryTypeBuilder,
				Spec: qbtypes.QueryBuilderQuery[qbtypes.MetricAggregation]{
					Name:         "A",
					Signal:       telemetrytypes.SignalMetrics,
					StepInterval: qbtypes.Step{Duration: testCase.step},
					Aggregations: []qbtypes.MetricAggregation{{
						MetricName:       "k8s.pod.cpu.usage",
						TimeAggregation:  metrictypes.TimeAggregationAvg,
						SpaceAggregation: metrictypes.SpaceAggregationAvg,
					}},
				},
			}}
			end := uint64(1705311930000)
			start := end - uint64(testCase.timeRange.Milliseconds())
			orgID := valuer.GenerateUUID()

			intervals := q.fetchReportingIntervals(context.Background(), orgID, queries, start, end)
			warnings := q.adjustStepInterval(queries, start, end, intervals)
			_, _, err := q.resolveMetricMetadata(context.Background(), orgID, queries, start, end, qbtypes.RequestTypeTimeSeries)

			require.NoError(t, err)
			assert.Equal(t, testCase.expectedStep, queries[0].GetStepInterval().Duration)
			assert.Len(t, warnings, testCase.expectedWarnings)
		})
	}
}

func TestPromQLStepInterval(t *testing.T) {
	testCases := []struct {
		name              string
		timeRange         time.Duration
		step              time.Duration
		skipStepAlignment bool
		expectedStep      time.Duration
		expectedWarnings  int
	}{
		{
			name:         "UnsetStep_UsesMetricRecommended",
			timeRange:    15 * time.Minute,
			expectedStep: time.Minute,
		},
		{
			name:         "ShortRange_FiveSecondsKept",
			timeRange:    15 * time.Minute,
			step:         5 * time.Second,
			expectedStep: 5 * time.Second,
		},
		{
			name:             "LongRange_OneSecondClamped",
			timeRange:        24 * time.Hour,
			step:             time.Second,
			expectedStep:     55 * time.Second,
			expectedWarnings: 1,
		},
		{
			name:              "SkipStepAlignment_BypassesMinClamp",
			timeRange:         24 * time.Hour,
			step:              time.Second,
			skipStepAlignment: true,
			expectedStep:      time.Second,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			q := &querier{logger: instrumentationtest.New().Logger()}
			queries := []qbtypes.QueryEnvelope{{
				Type: qbtypes.QueryTypePromQL,
				Spec: qbtypes.PromQuery{
					Name:              "A",
					Query:             "up",
					Step:              qbtypes.Step{Duration: testCase.step},
					SkipStepAlignment: testCase.skipStepAlignment,
				},
			}}
			end := uint64(1705311930000)
			start := end - uint64(testCase.timeRange.Milliseconds())

			warnings := q.adjustStepInterval(queries, start, end, nil)

			assert.Equal(t, testCase.expectedStep, queries[0].GetStepInterval().Duration)
			assert.Len(t, warnings, testCase.expectedWarnings)
		})
	}
}
