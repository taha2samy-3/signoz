package querybuildertypesv5

import (
	"encoding/base64"
	"strconv"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/types/telemetrytypes"
)

// LogsCursor is the last row of a page of logs ordered by timestamp, then id.
// The id is needed because many logs can share one timestamp.
type LogsCursor struct {
	TimestampNS uint64
	ID          string
}

// NewLogsCursorFromString decodes the opaque nextCursor of a logs page.
func NewLogsCursorFromString(encoded string) (LogsCursor, error) {
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return LogsCursor{}, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "invalid logs cursor")
	}

	timestamp, id, found := strings.Cut(string(decoded), ":")
	if !found || id == "" {
		return LogsCursor{}, errors.NewInvalidInputf(errors.CodeInvalidInput, "invalid logs cursor")
	}

	timestampNS, err := strconv.ParseUint(timestamp, 10, 64)
	if err != nil {
		return LogsCursor{}, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "invalid logs cursor")
	}

	return LogsCursor{TimestampNS: timestampNS, ID: id}, nil
}

func (c LogsCursor) String() string {
	return base64.StdEncoding.EncodeToString([]byte(strconv.FormatUint(c.TimestampNS, 10) + ":" + c.ID))
}

// IsLogsListByTime reports whether the query lists logs by timestamp then id in
// one direction, the only order a LogsCursor can continue.
func (q QueryBuilderQuery[T]) IsLogsListByTime() bool {
	return q.Signal == telemetrytypes.SignalLogs &&
		len(q.Order) == 2 &&
		q.Order[0].Key.Name == "timestamp" &&
		q.Order[1].Key.Name == "id" &&
		q.Order[0].Direction == q.Order[1].Direction
}

// LogsCursor returns the position the query continues from, if it has one.
func (q QueryBuilderQuery[T]) LogsCursor() (LogsCursor, bool) {
	if q.Cursor == "" || !q.IsLogsListByTime() {
		return LogsCursor{}, false
	}

	cursor, err := NewLogsCursorFromString(q.Cursor)
	return cursor, err == nil
}
