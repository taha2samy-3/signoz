package spantypes

import (
	"fmt"
	"testing"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/chcol"

	"github.com/SigNoz/signoz/pkg/types/telemetrystoretypes"
)

func BenchmarkWaterfallFromStorableSpans(b *testing.B) {
	attributes := chcol.NewJSON()
	for path, value := range map[string]any{
		"http.request.method":       "GET",
		"http.route":                "/api/v1/cart/{id}",
		"http.response.status_code": int64(200),
		"url.path":                  "/api/v1/cart/1234",
		"server.address":            "cart.shop.svc.cluster.local",
		"server.port":               int64(8080),
		"user.id":                   "user-4821",
		"cart.total":                129.95,
		"cache.hit":                 true,
		"db.system":                 chcol.Variant{},
	} {
		attributes.SetValueAtPath(path, chcol.NewVariant(value))
	}
	resource := chcol.NewJSON()
	for path, value := range map[string]string{
		"service.name":           "cart",
		"k8s.pod.name":           "cart-7d9f8b6c5-x2k4q",
		"k8s.namespace.name":     "shop",
		"deployment.environment": "production",
	} {
		resource.SetValueAtPath(path, chcol.NewVariant(value))
	}

	rows := make([]StorableSpan, 5000)
	for i := range rows {
		rows[i] = StorableSpan{
			Span:           Span{SpanID: fmt.Sprintf("%016x", i), Name: "GET /api/v1/cart/{id}"},
			StartTime:      time.UnixMilli(int64(1767225600000 + i)),
			ServiceName:    "cart",
			AttributesJSON: telemetrystoretypes.NewJSONValue(*attributes),
			ResourceJSON:   telemetrystoretypes.NewJSONValue(*resource),
		}
	}

	b.ReportAllocs()
	for b.Loop() {
		for i := range rows {
			NewWaterfallSpanFromStorable("trace", &rows[i])
		}
	}
}
