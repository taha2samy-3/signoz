package querybuilder

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestToNanoSecs(t *testing.T) {
	tests := []struct {
		name     string
		epoch    uint64
		expected uint64
	}{
		{
			name:     "10-digit Unix timestamp (seconds) - 2023-01-01 00:00:00 UTC",
			epoch:    1672531200,          // January 1, 2023 00:00:00 UTC
			expected: 1672531200000000000, // 1672531200 * 10^9
		},
		{
			name:     "13-digit Unix timestamp (milliseconds) - 2023-01-01 00:00:00 UTC",
			epoch:    1672531200000,       // January 1, 2023 00:00:00.000 UTC
			expected: 1672531200000000000, // 1672531200000 * 10^6
		},
		{
			name:     "16-digit Unix timestamp (microseconds) - 2023-01-01 00:00:00 UTC",
			epoch:    1672531200000000,    // January 1, 2023 00:00:00.000000 UTC
			expected: 1672531200000000000, // 1672531200000000 * 10^3
		},
		{
			name:     "19-digit Unix timestamp (nanoseconds) - 2023-01-01 00:00:00 UTC",
			epoch:    1672531200000000000, // January 1, 2023 00:00:00.000000000 UTC
			expected: 1672531200000000000, // 1672531200000000000 * 10^0
		},
		{
			name:     "Unix epoch start - 1970-01-01 00:00:00 UTC",
			epoch:    0,
			expected: 0,
		},
		{
			name:     "Recent timestamp - 2024-05-25 12:00:00 UTC",
			epoch:    1716638400,          // May 25, 2024 12:00:00 UTC
			expected: 1716638400000000000, // 1716638400 * 10^9
		},

		{
			name:     "Large valid timestamp - 2025-05-15 10:30:45 UTC",
			epoch:    1747204245,          // May 15, 2025 10:30:45 UTC
			expected: 1747204245000000000, // 1747204245 * 10^9
		},
		{
			name:     "18-digit microsecond timestamp",
			epoch:    1672531200123456,    // Jan 1, 2023 with microseconds
			expected: 1672531200123456000, // 1672531200123456 * 10^3
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToNanoSecs(tt.epoch)
			if result != tt.expected {
				t.Errorf("ToNanoSecs(%d) = %d, want %d", tt.epoch, result, tt.expected)
			}
		})
	}
}

func TestMinAllowedStepIntervalForMetric(t *testing.T) {
	testCases := []struct {
		name              string
		timeRange         time.Duration
		reportingInterval time.Duration
		expected          uint64
	}{
		{name: "FiveMinutes_UnknownInterval_AMinute", timeRange: 5 * time.Minute, expected: 60},
		{name: "FiveMinutes_EverySecond_FiveSeconds", timeRange: 5 * time.Minute, reportingInterval: time.Second, expected: 5},
		{name: "FiveMinutes_EveryTenSeconds_TenSeconds", timeRange: 5 * time.Minute, reportingInterval: 10 * time.Second, expected: 10},
		{name: "FiveMinutes_LateSamples_TenSeconds", timeRange: 5 * time.Minute, reportingInterval: 10*time.Second + 40*time.Millisecond, expected: 10},
		{name: "FiveMinutes_EverySevenSeconds_RoundsUp", timeRange: 5 * time.Minute, reportingInterval: 7 * time.Second, expected: 10},
		{name: "FiveMinutes_EveryFiveMinutes_AMinute", timeRange: 5 * time.Minute, reportingInterval: 5 * time.Minute, expected: 60},
		{name: "FourHours_EverySecond_BoundedByPoints", timeRange: 4 * time.Hour, reportingInterval: time.Second, expected: 5},
		{name: "SixHours_EveryTenSeconds_AMinute", timeRange: 6 * time.Hour, reportingInterval: 10 * time.Second, expected: 60},
		{name: "OneWeek_EveryTenSeconds_ThirtyMinutes", timeRange: 7 * 24 * time.Hour, reportingInterval: 10 * time.Second, expected: 1800},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			end := uint64(1705311930000)
			start := end - uint64(testCase.timeRange.Milliseconds())

			assert.Equal(t, testCase.expected, MinAllowedStepIntervalForMetric(start, end, testCase.reportingInterval))
		})
	}
}
