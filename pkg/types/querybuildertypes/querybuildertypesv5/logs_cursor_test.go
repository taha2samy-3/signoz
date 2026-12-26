package querybuildertypesv5

import (
	"encoding/base64"
	"testing"

	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLogsCursor_RoundTrip(t *testing.T) {
	cursor := LogsCursor{TimestampNS: 1766732617019123457, ID: "37PcQJm0MZcrCmdK5SGLGUOqKF1"}

	decoded, err := NewLogsCursorFromString(cursor.String())
	require.NoError(t, err)
	assert.Equal(t, cursor, decoded)
}

func TestNewLogsCursorFromString_Invalid(t *testing.T) {
	testCases := []struct {
		name    string
		encoded string
	}{
		{name: "NotBase64", encoded: "%%%"},
		{name: "MillisecondsOnly", encoded: base64.StdEncoding.EncodeToString([]byte("1766732617019"))},
		{name: "NoID", encoded: base64.StdEncoding.EncodeToString([]byte("1766732617019000000:"))},
		{name: "TimestampNotANumber", encoded: base64.StdEncoding.EncodeToString([]byte("yesterday:abc"))},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := NewLogsCursorFromString(testCase.encoded)
			assert.Error(t, err)
		})
	}
}

func TestQueryBuilderQuery_LogsCursor(t *testing.T) {
	cursor := LogsCursor{TimestampNS: 10, ID: "a"}
	order := func(name string, direction OrderDirection) OrderBy {
		return OrderBy{
			Key:       OrderByKey{TelemetryFieldKey: telemetrytypes.TelemetryFieldKey{Name: name}},
			Direction: direction,
		}
	}

	testCases := []struct {
		name   string
		signal telemetrytypes.Signal
		order  []OrderBy
		cursor string
		used   bool
	}{
		{name: "TimestampThenID_Used", signal: telemetrytypes.SignalLogs, order: []OrderBy{order("timestamp", OrderDirectionDesc), order("id", OrderDirectionDesc)}, cursor: cursor.String(), used: true},
		{name: "NoCursor_Ignored", signal: telemetrytypes.SignalLogs, order: []OrderBy{order("timestamp", OrderDirectionDesc), order("id", OrderDirectionDesc)}},
		{name: "MixedDirections_Ignored", signal: telemetrytypes.SignalLogs, order: []OrderBy{order("timestamp", OrderDirectionDesc), order("id", OrderDirectionAsc)}, cursor: cursor.String()},
		{name: "OtherOrder_Ignored", signal: telemetrytypes.SignalLogs, order: []OrderBy{order("severity_text", OrderDirectionDesc), order("id", OrderDirectionDesc)}, cursor: cursor.String()},
		{name: "Traces_Ignored", signal: telemetrytypes.SignalTraces, order: []OrderBy{order("timestamp", OrderDirectionDesc), order("id", OrderDirectionDesc)}, cursor: cursor.String()},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			query := QueryBuilderQuery[LogAggregation]{Signal: testCase.signal, Order: testCase.order, Cursor: testCase.cursor}

			got, used := query.LogsCursor()
			assert.Equal(t, testCase.used, used)
			if testCase.used {
				assert.Equal(t, cursor, got)
			}
		})
	}
}
