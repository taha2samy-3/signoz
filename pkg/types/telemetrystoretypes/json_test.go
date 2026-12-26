package telemetrystoretypes

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/chcol"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func jsonValue(paths map[string]any) JSONValue {
	j := chcol.NewJSON()
	for path, value := range paths {
		j.SetValueAtPath(path, value)
	}
	return JSONValue{column: *j}
}

func TestFlatten(t *testing.T) {
	testCases := []struct {
		name  string
		value JSONValue
		want  map[string]any
	}{
		{
			name:  "ScalarAndObjectKeyBothSurvive",
			value: jsonValue(map[string]any{"db.function": "refresh", "db.function.arg": int64(2)}),
			want:  map[string]any{"db.function": "refresh", "db.function.arg": float64(2)},
		},
		{
			name:  "DropsNullPaths",
			value: jsonValue(map[string]any{"gen_ai.request.model": "gpt-4o", "gen_ai.output.messages": chcol.Variant{}}),
			want:  map[string]any{"gen_ai.request.model": "gpt-4o"},
		},
		{
			name:  "Empty",
			value: jsonValue(map[string]any{}),
			want:  map[string]any{},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, testCase.value.Flatten())
		})
	}
}

func TestNest(t *testing.T) {
	value := jsonValue(map[string]any{
		"gen_ai.request.model":    "gpt-4o",
		"gen_ai.prompt.0.content": "hi",
		"gen_ai.prompt.0.role":    "user",
		"gen_ai.output.messages":  chcol.Variant{},
	})
	want := map[string]any{
		"gen_ai": map[string]any{
			"request": map[string]any{"model": "gpt-4o"},
			"prompt":  map[string]any{"0": map[string]any{"content": "hi", "role": "user"}},
		},
	}
	assert.Equal(t, want, value.Nest())
}

func TestMarshalJSON(t *testing.T) {
	value := jsonValue(map[string]any{
		"gen_ai.request.model":   "gpt-4o",
		"gen_ai.output.messages": chcol.Variant{},
	})

	raw, err := json.Marshal(value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"gen_ai.request.model":"gpt-4o"}`, string(raw))
}

// The conversion must give exactly what decoding the document as JSON gives.
func TestUnwrapMatchesJSON(t *testing.T) {
	var nilMap map[string]any
	var nilObject *chcol.JSON
	values := map[string]any{
		"string":         "GET /cart",
		"html":           "<a href=\"x\">&\u2028</a>",
		"control":        "\x00\n\t\u007f",
		"invalidUTF8":    "a\xff\xfeb",
		"emoji":          "\U0001F600",
		"bytes":          []byte("raw"),
		"bool":           true,
		"nil":            nil,
		"float64":        0.1,
		"bigFloat64":     math.MaxFloat64,
		"smallFloat64":   math.SmallestNonzeroFloat64,
		"float32":        float32(0.1),
		"int8":           int8(-8),
		"int64":          int64(math.MinInt64),
		"int64Rounded":   int64(1<<53 + 1),
		"int64HalfEven":  int64(1<<54 + 6),
		"uint64":         uint64(math.MaxUint64),
		"variant":        chcol.NewVariant("x"),
		"nestedVariant":  chcol.NewVariant(chcol.NewVariant(int64(3))),
		"nilVariant":     chcol.Variant{},
		"variantPointer": &chcol.Variant{},
		"strings":        []string{"a", "b"},
		"variants":       []chcol.Variant{chcol.NewVariant("a"), chcol.NewVariant(int64(1)), {}},
		"map":            map[string]any{"a": chcol.NewVariant(int64(1)), "b": map[string]any{}},
		"nilMap":         nilMap,
		"stringMap":      map[string]string{"a": "b"},
		"invalidKey":     map[string]any{"a\xff": 1, "a\ufffd": 1},
		"time":           time.Date(2026, 1, 2, 3, 4, 5, 6, time.UTC),
		"json":           jsonValue(map[string]any{"a.b": int64(1), "c": chcol.Variant{}}),
		"nilJSON":        nilObject,
	}
	viaJSON := func(t *testing.T, doc map[string]any) map[string]any {
		raw, err := json.Marshal(doc)
		require.NoError(t, err)
		out := map[string]any{}
		require.NoError(t, json.Unmarshal(raw, &out))
		return out
	}

	for name, value := range values {
		t.Run(name, func(t *testing.T) {
			doc := map[string]any{"key": value, "variant": chcol.NewVariant(value)}
			assert.Equal(t, viaJSON(t, doc), unwrap(doc))
		})
	}
	t.Run("all", func(t *testing.T) {
		assert.Equal(t, viaJSON(t, values), unwrap(values))
	})
}

func TestUnwrapReturnsWhatJSONCannotHold(t *testing.T) {
	for name, value := range map[string]any{
		"NaN":       math.NaN(),
		"infinity":  math.Inf(1),
		"nestedNaN": map[string]any{"a": chcol.NewVariant(math.NaN())},
		"function":  func() {},
	} {
		t.Run(name, func(t *testing.T) {
			doc := map[string]any{"wrapped": chcol.NewVariant("x"), "value": value}
			assert.Equal(t, chcol.NewVariant("x"), unwrap(doc)["wrapped"])
		})
	}
}

func TestUnwrapDoesNotChangeTheDocument(t *testing.T) {
	inner := map[string]any{"a": chcol.NewVariant(int64(1))}
	unwrap(map[string]any{"inner": inner})["inner"].(map[string]any)["b"] = true
	assert.Equal(t, map[string]any{"a": chcol.NewVariant(int64(1))}, inner)
}
