package querybuilder

import (
	"testing"

	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/huandu/go-sqlbuilder"
	"github.com/stretchr/testify/assert"
)

func TestAddLogsCursorCondition(t *testing.T) {
	cursor := qbtypes.LogsCursor{TimestampNS: 1766732617019123457, ID: "log-1"}

	testCases := []struct {
		name          string
		direction     qbtypes.OrderDirection
		cursor        string
		expectedQuery string
		expectedArgs  []any
	}{
		{
			name:          "NoCursor_Unchanged",
			direction:     qbtypes.OrderDirectionDesc,
			expectedQuery: "SELECT id FROM logs WHERE a = ?",
			expectedArgs:  []any{1},
		},
		{
			name:          "Desc_OlderRows",
			direction:     qbtypes.OrderDirectionDesc,
			cursor:        cursor.String(),
			expectedQuery: "SELECT id FROM logs WHERE a = ? AND (timestamp < ? OR (timestamp = ? AND id < ?))",
			expectedArgs:  []any{1, "1766732617019123457", "1766732617019123457", "log-1"},
		},
		{
			name:          "Asc_NewerRows",
			direction:     qbtypes.OrderDirectionAsc,
			cursor:        cursor.String(),
			expectedQuery: "SELECT id FROM logs WHERE a = ? AND (timestamp > ? OR (timestamp = ? AND id > ?))",
			expectedArgs:  []any{1, "1766732617019123457", "1766732617019123457", "log-1"},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			sb := sqlbuilder.NewSelectBuilder()
			sb.Select("id").From("logs").Where(sb.E("a", 1))

			AddLogsCursorCondition(sb, qbtypes.QueryBuilderQuery[qbtypes.LogAggregation]{
				Signal: telemetrytypes.SignalLogs,
				Cursor: testCase.cursor,
				Order: []qbtypes.OrderBy{
					{Key: qbtypes.OrderByKey{TelemetryFieldKey: telemetrytypes.TelemetryFieldKey{Name: "timestamp"}}, Direction: testCase.direction},
					{Key: qbtypes.OrderByKey{TelemetryFieldKey: telemetrytypes.TelemetryFieldKey{Name: "id"}}, Direction: testCase.direction},
				},
			})

			query, args := sb.BuildWithFlavor(sqlbuilder.ClickHouse)
			assert.Equal(t, testCase.expectedQuery, query)
			assert.Equal(t, testCase.expectedArgs, args)
		})
	}
}
