package telemetrymetadata

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type evolutionSource struct {
	entries []*telemetrytypes.EvolutionEntry
	err     error
	fetched [][]string
	during  func()
}

func (s *evolutionSource) fetch(missing []*telemetrytypes.EvolutionSelector) ([]*telemetrytypes.EvolutionEntry, error) {
	var names []string
	for _, selector := range missing {
		names = append(names, selector.FieldName)
	}
	s.fetched = append(s.fetched, names)
	entries := s.entries
	if s.during != nil {
		s.during()
	}
	return entries, s.err
}

func logAttribute(name string) *telemetrytypes.EvolutionSelector {
	return &telemetrytypes.EvolutionSelector{Signal: telemetrytypes.SignalLogs, FieldContext: telemetrytypes.FieldContextAttribute, FieldName: name}
}

func logAttributeEvolution(name string) *telemetrytypes.EvolutionEntry {
	return &telemetrytypes.EvolutionEntry{Signal: telemetrytypes.SignalLogs, FieldContext: telemetrytypes.FieldContextAttribute, FieldName: name}
}

func TestEvolutionCacheFetchesOnlyWhatIsMissing(t *testing.T) {
	now := time.Unix(1000, 0)
	source := &evolutionSource{entries: []*telemetrytypes.EvolutionEntry{logAttributeEvolution("__all__"), logAttributeEvolution("a")}}
	cache := newEvolutionCache()

	for range 2 {
		got, err := cache.get([]*telemetrytypes.EvolutionSelector{logAttribute("a"), logAttribute("b")}, now, source.fetch)
		require.NoError(t, err)
		assert.Len(t, got[logAttribute("a").QualifiedName()], 1)
		assert.Empty(t, got[logAttribute("b").QualifiedName()])
		assert.Len(t, got[logAttribute("__all__").QualifiedName()], 1)
	}
	_, err := cache.get([]*telemetrytypes.EvolutionSelector{logAttribute("a"), logAttribute("c")}, now, source.fetch)
	require.NoError(t, err)

	assert.Equal(t, [][]string{{"a", "b"}, {"c"}}, source.fetched)
}

func TestEvolutionCacheExpires(t *testing.T) {
	now := time.Unix(1000, 0)
	source := &evolutionSource{}
	cache := newEvolutionCache()
	get := func(now time.Time) int {
		got, err := cache.get([]*telemetrytypes.EvolutionSelector{logAttribute("a")}, now, source.fetch)
		require.NoError(t, err)
		return len(got[logAttribute("a").QualifiedName()])
	}

	assert.Equal(t, 0, get(now))
	source.entries = []*telemetrytypes.EvolutionEntry{logAttributeEvolution("a")}
	assert.Equal(t, 0, get(now.Add(evolutionCacheTTL-time.Millisecond)))
	assert.Equal(t, 1, get(now.Add(evolutionCacheTTL)))
}

func TestEvolutionCacheClear(t *testing.T) {
	now := time.Unix(1000, 0)
	source := &evolutionSource{}
	cache := newEvolutionCache()
	get := func() int {
		got, err := cache.get([]*telemetrytypes.EvolutionSelector{logAttribute("a")}, now, source.fetch)
		require.NoError(t, err)
		return len(got[logAttribute("a").QualifiedName()])
	}

	assert.Equal(t, 0, get())
	cache.clear()

	// The field is promoted while a query reads the state before it.
	source.during = func() {
		source.entries = []*telemetrytypes.EvolutionEntry{logAttributeEvolution("a")}
		cache.clear()
	}
	assert.Equal(t, 0, get())
	source.during = nil
	assert.Equal(t, 1, get(), "the old state must not be cached")
}

func TestEvolutionCacheDoesNotKeepErrors(t *testing.T) {
	source := &evolutionSource{err: errors.New("no connection")}
	cache := newEvolutionCache()
	_, err := cache.get([]*telemetrytypes.EvolutionSelector{logAttribute("a")}, time.Unix(1000, 0), source.fetch)
	require.Error(t, err)

	source.err = nil
	_, err = cache.get([]*telemetrytypes.EvolutionSelector{logAttribute("a")}, time.Unix(1000, 0), source.fetch)
	require.NoError(t, err)
	assert.Len(t, source.fetched, 2)
}

func TestEvolutionCacheIsBounded(t *testing.T) {
	source := &evolutionSource{}
	cache := newEvolutionCache()
	for i := range 2 * evolutionCacheMaxEntries {
		_, err := cache.get([]*telemetrytypes.EvolutionSelector{logAttribute(fmt.Sprint(i))}, time.Unix(1000, 0), source.fetch)
		require.NoError(t, err)
	}
	assert.LessOrEqual(t, len(cache.entries), evolutionCacheMaxEntries)
}
