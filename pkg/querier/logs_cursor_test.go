package querier

import (
	"context"
	"testing"
	"time"

	cmock "github.com/SigNoz/clickhouse-go-mock"
	"github.com/SigNoz/signoz/pkg/instrumentation/instrumentationtest"
	"github.com/SigNoz/signoz/pkg/telemetrystore"
	"github.com/SigNoz/signoz/pkg/telemetrystore/telemetrystoretest"
	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type windowRecordingLogStmtBuilder struct {
	startMS uint64
	endMS   uint64
}

func (b *windowRecordingLogStmtBuilder) Build(_ context.Context, _ valuer.UUID, start, end uint64, _ qbtypes.RequestType, _ qbtypes.QueryBuilderQuery[qbtypes.LogAggregation], _ map[string]qbtypes.VariableItem) (*qbtypes.Statement, error) {
	b.startMS, b.endMS = start, end
	return &qbtypes.Statement{Query: "SELECT timestamp, id FROM logs"}, nil
}

func TestExecuteWindowList_LogsCursor(t *testing.T) {
	const windowStartMS, windowEndMS = uint64(1766732000000), uint64(1766732600000)
	cursorTime := time.UnixMilli(1766732300123).Add(456789 * time.Nanosecond)
	cursor := qbtypes.LogsCursor{TimestampNS: uint64(cursorTime.UnixNano()), ID: "log-1"}

	testCases := []struct {
		name            string
		direction       qbtypes.OrderDirection
		cursor          string
		expectedStartMS uint64
		expectedEndMS   uint64
	}{
		{name: "NoCursor_WholeWindow", direction: qbtypes.OrderDirectionDesc, expectedStartMS: windowStartMS, expectedEndMS: windowEndMS},
		{name: "Desc_EndsWithCursorMillisecond", direction: qbtypes.OrderDirectionDesc, cursor: cursor.String(), expectedStartMS: windowStartMS, expectedEndMS: 1766732300124},
		{name: "Asc_StartsAtCursorMillisecond", direction: qbtypes.OrderDirectionAsc, cursor: cursor.String(), expectedStartMS: 1766732300123, expectedEndMS: windowEndMS},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			telemetryStore := telemetrystoretest.New(telemetrystore.Config{}, &queryMatcherAny{})
			telemetryStore.Mock().
				ExpectQuery("SELECT any").
				WillReturnRows(cmock.NewRows(
					[]cmock.ColumnType{{Name: "timestamp", Type: "UInt64"}, {Name: "id", Type: "String"}},
					[][]any{{uint64(cursorTime.UnixNano()), "log-2"}},
				))

			stmtBuilder := &windowRecordingLogStmtBuilder{}
			query := newBuilderQuery[qbtypes.LogAggregation](
				instrumentationtest.New().Logger(),
				telemetryStore,
				valuer.GenerateUUID(),
				stmtBuilder,
				qbtypes.QueryTypeBuilder,
				qbtypes.QueryBuilderQuery[qbtypes.LogAggregation]{
					Signal: telemetrytypes.SignalLogs,
					Limit:  1,
					Cursor: testCase.cursor,
					Order: []qbtypes.OrderBy{
						{Key: qbtypes.OrderByKey{TelemetryFieldKey: telemetrytypes.TelemetryFieldKey{Name: "timestamp"}}, Direction: testCase.direction},
						{Key: qbtypes.OrderByKey{TelemetryFieldKey: telemetrytypes.TelemetryFieldKey{Name: "id"}}, Direction: testCase.direction},
					},
				},
				qbtypes.TimeRange{From: windowStartMS, To: windowEndMS},
				qbtypes.RequestTypeRaw,
				nil,
				builderConfig{},
			)

			result, err := query.Execute(context.Background())
			require.NoError(t, err)

			assert.Equal(t, testCase.expectedStartMS, stmtBuilder.startMS)
			assert.Equal(t, testCase.expectedEndMS, stmtBuilder.endMS)

			next, err := qbtypes.NewLogsCursorFromString(result.Value.(*qbtypes.RawData).NextCursor)
			require.NoError(t, err)
			assert.Equal(t, qbtypes.LogsCursor{TimestampNS: uint64(cursorTime.UnixNano()), ID: "log-2"}, next)
		})
	}
}
