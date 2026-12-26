package telemetrymetadata

import (
	"sync"
	"time"

	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
)

const (
	// Another process can add evolutions at any time, so entries expire soon.
	// Most fields have none, and that is what makes the lookup worth caching.
	evolutionCacheTTL = 10 * time.Second

	// Field names come from user queries, so their number has no limit.
	evolutionCacheMaxEntries = 10_000
)

// evolutionCache holds the evolutions of a field by the qualified name of its selector.
type evolutionCache struct {
	mtx     sync.Mutex
	entries map[string]cachedEvolutions
	// generation changes with every clear, so that a fetch that started before
	// a clear does not store what it read.
	generation uint64
}

func newEvolutionCache() *evolutionCache {
	return &evolutionCache{entries: make(map[string]cachedEvolutions)}
}

func (c *evolutionCache) clear() {
	c.mtx.Lock()
	defer c.mtx.Unlock()

	clear(c.entries)
	c.generation++
}

// get returns the evolutions of the selected fields and of their whole columns,
// and calls fetch for the selectors that are not cached.
func (c *evolutionCache) get(
	selectors []*telemetrytypes.EvolutionSelector,
	now time.Time,
	fetch func(missing []*telemetrytypes.EvolutionSelector) ([]*telemetrytypes.EvolutionEntry, error),
) (map[string][]*telemetrytypes.EvolutionEntry, error) {
	found := make(map[string][]*telemetrytypes.EvolutionEntry, 2*len(selectors))
	missing := make([]*telemetrytypes.EvolutionSelector, 0)

	c.mtx.Lock()
	generation := c.generation
	for _, selector := range selectors {
		field, fieldOk := c.entries[selector.QualifiedName()]
		column, columnOk := c.entries[wholeColumn(selector).QualifiedName()]
		if !fieldOk || !columnOk || now.Sub(field.fetchedAt) >= evolutionCacheTTL || now.Sub(column.fetchedAt) >= evolutionCacheTTL {
			missing = append(missing, selector)
			continue
		}
		found[selector.QualifiedName()] = field.entries
		found[wholeColumn(selector).QualifiedName()] = column.entries
	}
	c.mtx.Unlock()

	if len(missing) == 0 {
		return found, nil
	}

	entries, err := fetch(missing)
	if err != nil {
		return nil, err
	}

	fetched := make(map[string][]*telemetrytypes.EvolutionEntry, 2*len(missing))
	for _, selector := range missing {
		fetched[selector.QualifiedName()] = nil
		fetched[wholeColumn(selector).QualifiedName()] = nil
	}
	for _, entry := range entries {
		selector := &telemetrytypes.EvolutionSelector{Signal: entry.Signal, FieldContext: entry.FieldContext, FieldName: entry.FieldName}
		if _, ok := fetched[selector.QualifiedName()]; ok {
			fetched[selector.QualifiedName()] = append(fetched[selector.QualifiedName()], entry)
		}
	}

	c.mtx.Lock()
	defer c.mtx.Unlock()
	if len(c.entries)+len(fetched) > evolutionCacheMaxEntries {
		clear(c.entries)
	}
	for name, entries := range fetched {
		found[name] = entries
		if generation == c.generation {
			c.entries[name] = cachedEvolutions{entries: entries, fetchedAt: now}
		}
	}
	return found, nil
}

func wholeColumn(selector *telemetrytypes.EvolutionSelector) *telemetrytypes.EvolutionSelector {
	return &telemetrytypes.EvolutionSelector{
		Signal:       selector.Signal,
		FieldContext: selector.FieldContext,
		FieldName:    telemetrytypes.EvolutionFieldNameAll,
	}
}
