package telemetrymetadata

import (
	"fmt"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
)

func BenchmarkEvolutionCache_Get(b *testing.B) {
	now := time.Unix(1000, 0)
	selectors := make([]*telemetrytypes.EvolutionSelector, 8)
	entries := make([]*telemetrytypes.EvolutionEntry, 0, len(selectors))
	for i := range selectors {
		name := fmt.Sprintf("attr_%d", i)
		selectors[i] = &telemetrytypes.EvolutionSelector{
			Signal:       telemetrytypes.SignalLogs,
			FieldContext: telemetrytypes.FieldContextAttribute,
			FieldName:    name,
		}
		entries = append(entries, &telemetrytypes.EvolutionEntry{
			Signal:       telemetrytypes.SignalLogs,
			FieldContext: telemetrytypes.FieldContextAttribute,
			FieldName:    name,
		})
	}
	noopFetch := func(missing []*telemetrytypes.EvolutionSelector) ([]*telemetrytypes.EvolutionEntry, error) {
		return entries[:min(len(missing), len(entries))], nil
	}

	b.Run("hit", func(b *testing.B) {
		cache := newEvolutionCache()
		_, _ = cache.get(selectors, now, noopFetch)
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			_, _ = cache.get(selectors, now, noopFetch)
		}
	})

	b.Run("full_miss", func(b *testing.B) {
		cache := newEvolutionCache()
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			_, _ = cache.get(selectors, now, noopFetch)
			b.StopTimer()
			cache.clear()
			b.StartTimer()
		}
	})

	b.Run("expired_refetch", func(b *testing.B) {
		cache := newEvolutionCache()
		_, _ = cache.get(selectors, now, noopFetch)
		tick := now
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			tick = tick.Add(evolutionCacheTTL + time.Second)
			_, _ = cache.get(selectors, tick, noopFetch)
		}
	})

	b.Run("concurrent_hit", func(b *testing.B) {
		cache := newEvolutionCache()
		_, _ = cache.get(selectors, now, noopFetch)
		b.ReportAllocs()
		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				_, _ = cache.get(selectors, now, noopFetch)
			}
		})
	})
}
