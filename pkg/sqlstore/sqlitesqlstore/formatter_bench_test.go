package sqlitesqlstore

import (
	"testing"

	"github.com/uptrace/bun/dialect/sqlitedialect"
)

func BenchmarkSQLiteFormatter(b *testing.B) {
	f := newFormatter(sqlitedialect.New())

	b.Run("JSONExtractString", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = f.JSONExtractString("dashboard.data", "$.spec.display.name")
		}
	})
	b.Run("JSONExtractMapValue", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = f.JSONExtractMapValue("rule.data", "labels", "service.name")
		}
	})
	b.Run("EscapeLikePattern", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = f.EscapeLikePattern(`100%_checkout\api/orders`)
		}
	})
}
