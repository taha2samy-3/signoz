package querybuildertypesv5

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
)

func BenchmarkQueryRangeResponse_JSONMarshal(b *testing.B) {
	timeSeries := func(series, points int) any {
		bucket := &AggregationBucket{Alias: "__result_0"}
		for s := range series {
			values := make([]*TimeSeriesValue, points)
			for i := range values {
				values[i] = &TimeSeriesValue{Timestamp: int64(1760000000000 + i*60000), Value: float64(i*7919%100000) / 97}
			}
			bucket.Series = append(bucket.Series, &TimeSeries{
				Labels: []*Label{{Key: telemetrytypes.TelemetryFieldKey{Name: "service.name"}, Value: fmt.Sprintf("service-%d", s)}},
				Values: values,
			})
		}
		return &TimeSeriesData{QueryName: "A", Aggregations: []*AggregationBucket{bucket}}
	}
	rows := make([]*RawRow, 100)
	for i := range rows {
		rows[i] = &RawRow{Timestamp: time.Unix(1760000000, 0), Data: map[string]any{
			"body": "connection timeout after 30s", "severity_text": "ERROR", "trace_id": "5b8aa5a2d2c872e8321cf37308d69df2",
			"attributes_number": map[string]float64{"http.status_code": 500, "duration": 12.345678},
			"resources_string":  map[string]string{"service.name": "payment", "k8s.pod.name": "payment-7d9c5b9c4-x2x7k"},
		}}
	}

	for _, benchmark := range []struct {
		name        string
		requestType RequestType
		result      any
	}{
		{"10_series_60_points", RequestTypeTimeSeries, timeSeries(10, 60)},
		{"100_series_300_points", RequestTypeTimeSeries, timeSeries(100, 300)},
		{"100_log_rows", RequestTypeRaw, &RawData{QueryName: "A", Rows: rows}},
	} {
		response := QueryRangeResponse{Type: benchmark.requestType, Data: QueryData{Results: []any{benchmark.result}}}
		b.Run(benchmark.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := json.Marshal(response); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
