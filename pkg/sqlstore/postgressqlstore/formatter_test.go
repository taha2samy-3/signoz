package postgressqlstore

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/uptrace/bun/dialect/pgdialect"
)

func TestFormatter(t *testing.T) {
	f := newFormatter(pgdialect.New())

	t.Run("JSONExtractString", func(t *testing.T) {
		assert.Equal(t, `"rule"."data"::jsonb->'labels'->>'severity'`, string(f.JSONExtractString("rule.data", "$.labels.severity")))
		assert.Equal(t, `"dashboard"."data"::jsonb->'spec'->'display'->>'name'`, string(f.JSONExtractString("dashboard.data", "$.spec.display.name")))
		assert.Equal(t, `"data"::jsonb#>>'{}'`, string(f.JSONExtractString("data", "$")))
		assert.Equal(t, `"rule"."data"::jsonb->'labels'->>'k.with.dot'`, string(f.JSONExtractString("rule.data", `$.labels."k.with.dot"`)))
	})

	t.Run("JSONExtractMapValue", func(t *testing.T) {
		assert.Equal(t, `"rule"."data"::jsonb->'labels'->>'service.name'`, string(f.JSONExtractMapValue("rule.data", "labels", "service.name")))
		assert.Equal(t, `"rule"."data"::jsonb->'labels'->>'it''s'`, string(f.JSONExtractMapValue("rule.data", "labels", "it's")))
	})

	t.Run("JSONTypeAndIsArray", func(t *testing.T) {
		assert.Equal(t, `jsonb_typeof("data"::jsonb->'labels')`, string(f.JSONType("data", "$.labels")))
		assert.Equal(t, `jsonb_typeof("data"::jsonb->'labels') = 'array'`, string(f.JSONIsArray("data", "$.labels")))
	})

	t.Run("JSONArrayElements", func(t *testing.T) {
		from, col := f.JSONArrayElements("rule.data", "$.condition.thresholds.spec", "threshold")
		assert.Equal(t, `jsonb_array_elements(CASE WHEN jsonb_typeof("rule"."data"::jsonb->'condition'->'thresholds'->'spec') = 'array' THEN "rule"."data"::jsonb->'condition'->'thresholds'->'spec' ELSE '[]'::jsonb END) AS "threshold"(value)`, string(from))
		assert.Equal(t, `threshold.value`, string(col))
	})

	t.Run("JSONArrayOfStrings", func(t *testing.T) {
		from, col := f.JSONArrayOfStrings("data", "$.tags", "tag")
		assert.Equal(t, `jsonb_array_elements_text(CASE WHEN jsonb_typeof("data"::jsonb->'tags') = 'array' THEN "data"::jsonb->'tags' ELSE '[]'::jsonb END) AS "tag"(value)`, string(from))
		assert.Equal(t, `tag.value`, string(col))
	})

	t.Run("JSONKeys", func(t *testing.T) {
		from, col := f.JSONKeys("data", "$.labels", "lbl")
		assert.Equal(t, `jsonb_object_keys(CASE WHEN jsonb_typeof("data"::jsonb->'labels') = 'object' THEN "data"::jsonb->'labels' ELSE '{}'::jsonb END) AS "lbl"(key)`, string(from))
		assert.Equal(t, `lbl.key`, string(col))
	})

	t.Run("Helpers", func(t *testing.T) {
		assert.Equal(t, `jsonb_agg(name)`, string(f.JSONArrayAgg("name")))
		assert.Equal(t, `jsonb_build_array('a', 'b''c')`, string(f.JSONArrayLiteral("a", "b'c")))
		assert.Equal(t, `"data"::jsonb`, string(f.TextToJsonColumn("data")))
		assert.Equal(t, `lower(display_name)`, string(f.LowerExpression("display_name")))
		assert.Equal(t, `100\%\_\\ok`, f.EscapeLikePattern(`100%_\ok`))
	})
}
