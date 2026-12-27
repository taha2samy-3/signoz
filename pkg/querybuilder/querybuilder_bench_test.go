package querybuilder

import (
	"testing"
	"time"

	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/huandu/go-sqlbuilder"
)

func BenchmarkQueryStringToKeysSelectors(b *testing.B) {
	queries := []struct {
		name  string
		query string
	}{
		{"simple", `service.name = 'payment' AND severity_text = 'ERROR'`},
		{"complex", `resource.k8s.namespace.name = 'prod' AND service.name = 'checkout' AND http.response.status_code >= 500 AND body CONTAINS 'connection timeout' AND scope.name = 'otel'`},
	}

	for _, tc := range queries {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_ = QueryStringToKeysSelectors(tc.query)
			}
		})
	}
}

func BenchmarkAddLogsCursorCondition(b *testing.B) {
	cursor := qbtypes.LogsCursor{TimestampNS: 1760000000000000000, ID: "2sXk4L8pQ9rT1vW3yZ5aB7cD9eF"}.String()
	query := qbtypes.QueryBuilderQuery[qbtypes.LogAggregation]{
		Signal: telemetrytypes.SignalLogs,
		Cursor: cursor,
		Order: []qbtypes.OrderBy{
			{Key: qbtypes.OrderByKey{TelemetryFieldKey: telemetrytypes.TelemetryFieldKey{Name: "timestamp"}}, Direction: qbtypes.OrderDirectionDesc},
			{Key: qbtypes.OrderByKey{TelemetryFieldKey: telemetrytypes.TelemetryFieldKey{Name: "id"}}, Direction: qbtypes.OrderDirectionDesc},
		},
	}

	b.ReportAllocs()
	for b.Loop() {
		sb := sqlbuilder.NewSelectBuilder()
		AddLogsCursorCondition(sb, query)
	}
}

func BenchmarkStepIntervalForMetric(b *testing.B) {
	end := uint64(1760000000000)
	start1h := end - uint64(time.Hour/time.Millisecond)
	start24h := end - uint64(24*time.Hour/time.Millisecond)

	b.Run("recommended_1h", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = RecommendedStepIntervalForMetric(start1h, end)
		}
	})
	b.Run("recommended_24h", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = RecommendedStepIntervalForMetric(start24h, end)
		}
	})
	b.Run("min_allowed_1h_30s", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = MinAllowedStepIntervalForMetric(start1h, end, 30*time.Second)
		}
	})
}
