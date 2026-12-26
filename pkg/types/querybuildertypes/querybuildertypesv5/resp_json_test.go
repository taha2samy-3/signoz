package querybuildertypesv5

import (
	"encoding/json"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// marshalValueWithEncoder describes the format of a point with encoding/json.
func marshalValueWithEncoder(t *testing.T, value *TimeSeriesValue) string {
	t.Helper()
	if value == nil {
		return "null"
	}
	out := struct {
		Timestamp int64 `json:"timestamp"`
		Partial   bool  `json:"partial,omitempty"`
		Value     any   `json:"value,omitempty"`
		Values    any   `json:"values,omitempty"`
	}{Timestamp: value.Timestamp, Partial: value.Partial}
	if value.Values == nil {
		out.Value = sanitizeValue(value.Value)
	} else {
		out.Values = sanitizeValue(value.Values)
	}
	raw, err := json.Marshal(out)
	require.NoError(t, err)
	return string(raw)
}

func TestTimeSeriesValueJSONMatchesEncoder(t *testing.T) {
	floats := []float64{
		0, math.Copysign(0, -1), 1, -1, 0.1, 1.0005, 123.4567, -99.9999, 1e6, 123456789.987, 1e20, 1e21, -1.5e21, 1e22, 1e100,
		1e-5, 1e-6, 9.99e-7, 1.234567e-7, 1e-9, 1.5e-10, -2.5e-12, 1e-100, math.MaxFloat64, math.SmallestNonzeroFloat64,
		math.NaN(), math.Inf(1), math.Inf(-1),
	}
	random := rand.New(rand.NewPCG(1, 2))
	for range 20_000 {
		floats = append(floats, math.Float64frombits(random.Uint64()), random.NormFloat64()*math.Pow(10, float64(random.IntN(30)-15)))
	}

	for i, f := range floats {
		value := &TimeSeriesValue{Timestamp: int64(i) - 5, Value: f, Partial: i%3 == 0}
		got, err := json.Marshal(value)
		require.NoError(t, err)
		require.Equal(t, marshalValueWithEncoder(t, value), string(got), "value %v", f)
	}

	for _, values := range [][]float64{{}, {1}, floats[:28]} {
		value := &TimeSeriesValue{Timestamp: 1, Value: 7, Values: values}
		got, err := json.Marshal(value)
		require.NoError(t, err)
		require.Equal(t, marshalValueWithEncoder(t, value), string(got))
	}
}

func TestTimeSeriesJSON(t *testing.T) {
	label := &Label{Key: telemetrytypes.TelemetryFieldKey{Name: "service.name"}, Value: `<a> "b" & c`}
	labels, err := json.Marshal([]*Label{label})
	require.NoError(t, err)

	testCases := []struct {
		name   string
		series TimeSeries
		want   string
	}{
		{"nothing", TimeSeries{}, `{"values":null}`},
		{"no points", TimeSeries{Labels: []*Label{}, Values: []*TimeSeriesValue{}}, `{"values":[]}`},
		{
			"labels, a missing point and a partial one",
			TimeSeries{Labels: []*Label{label}, Values: []*TimeSeriesValue{{Timestamp: 1, Value: 2.5}, nil, {Timestamp: 3, Partial: true}}},
			`{"labels":` + string(labels) + `,"values":[{"timestamp":1,"value":2.5},null,{"timestamp":3,"partial":true,"value":0}]}`,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := json.Marshal(tc.series)
			require.NoError(t, err)
			assert.Equal(t, tc.want, string(got))

			var decoded TimeSeries
			require.NoError(t, json.Unmarshal(got, &decoded))
			assert.Len(t, decoded.Values, len(tc.series.Values))
		})
	}
}
