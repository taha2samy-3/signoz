package telemetrymetadata

import (
	"context"
	"regexp"
	"testing"
	"time"

	cmock "github.com/SigNoz/clickhouse-go-mock"
	"github.com/SigNoz/signoz/pkg/flagger/flaggertest"
	"github.com/SigNoz/signoz/pkg/instrumentation/instrumentationtest"
	"github.com/SigNoz/signoz/pkg/telemetrystore"
	"github.com/SigNoz/signoz/pkg/telemetrystore/telemetrystoretest"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFetchMetricReportingIntervalMulti(t *testing.T) {
	end := uint64(1730000000000)
	testCases := []struct {
		name          string
		start         uint64
		expectedStart uint64
	}{
		{name: "LongRange_ReadsItsLastTenMinutes", start: end - 3*3600*1000, expectedStart: end - 600*1000},
		{name: "ShortRange_ReadsAllOfIt", start: end - 300*1000, expectedStart: end - 300*1000},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			telemetryStore := telemetrystoretest.New(telemetrystore.Config{}, &regexMatcher{})
			metadata := NewTelemetryMetaStore(instrumentationtest.New().ToProviderSettings(), telemetryStore, flaggertest.New(t))
			telemetryStore.Mock().
				ExpectQuery(regexp.QuoteMeta("SELECT metric_name, toInt64(max(series_interval)) AS reporting_interval FROM (SELECT metric_name, arrayReduce('quantileExact(0.5)', arrayPopFront(arrayDifference(arraySort(groupUniqArray(unix_milli))))) AS series_interval FROM signoz_metrics.distributed_samples_v4 WHERE metric_name IN (?) AND unix_milli >= ? AND unix_milli < ? GROUP BY metric_name, fingerprint HAVING uniqExact(unix_milli) > 1) AS series GROUP BY metric_name")).
				WithArgs([]string{"requests", "errors"}, testCase.expectedStart, end).
				WillReturnRows(cmock.NewRows(
					[]cmock.ColumnType{{Name: "metric_name", Type: "String"}, {Name: "reporting_interval", Type: "Int64"}},
					[][]any{{"requests", int64(10_000)}},
				))

			intervals, err := metadata.FetchMetricReportingIntervalMulti(context.Background(), valuer.GenerateUUID(), testCase.start, end, "requests", "errors")

			require.NoError(t, err)
			assert.Equal(t, map[string]time.Duration{"requests": 10 * time.Second}, intervals)
			require.NoError(t, telemetryStore.Mock().ExpectationsWereMet())
		})
	}
}
