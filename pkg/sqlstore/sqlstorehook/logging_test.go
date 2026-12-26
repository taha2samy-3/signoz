package sqlstorehook

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/bun"
)

func TestLoggingAfterQuery_Sensitive(t *testing.T) {
	buffer := new(bytes.Buffer)
	hook := &logging{logger: slog.New(slog.NewTextHandler(buffer, nil)), level: slog.LevelInfo}
	event := &bun.QueryEvent{Query: "INSERT INTO factor_totp VALUES ('JBSWY3DP')"}

	hook.AfterQuery(t.Context(), event)
	assert.Contains(t, buffer.String(), "JBSWY3DP")

	buffer.Reset()
	hook.AfterQuery(sqlstore.NewContextWithSensitiveQuery(t.Context()), event)
	assert.Contains(t, buffer.String(), "INSERT")
	assert.NotContains(t, buffer.String(), "JBSWY3DP")
}
