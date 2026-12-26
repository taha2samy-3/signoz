package querybuilder

import (
	"strconv"

	qbtypes "github.com/SigNoz/signoz/pkg/types/querybuildertypes/querybuildertypesv5"
	"github.com/huandu/go-sqlbuilder"
)

// AddLogsCursorCondition keeps only the rows after the query's cursor. Rows that
// arrive late in the window cannot shift the page, unlike with an offset.
func AddLogsCursorCondition(sb *sqlbuilder.SelectBuilder, query qbtypes.QueryBuilderQuery[qbtypes.LogAggregation]) {
	cursor, ok := query.LogsCursor()
	if !ok {
		return
	}

	after := sb.L
	if query.Order[0].Direction == qbtypes.OrderDirectionAsc {
		after = sb.G
	}

	timestamp := strconv.FormatUint(cursor.TimestampNS, 10)
	sb.Where(sb.Or(
		after("timestamp", timestamp),
		sb.And(sb.E("timestamp", timestamp), after("id", cursor.ID)),
	))
}
