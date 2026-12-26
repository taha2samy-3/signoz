package sqlmigration

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/factory/factorytest"
	"github.com/SigNoz/signoz/pkg/sqlschema"
	"github.com/SigNoz/signoz/pkg/sqlschema/sqlitesqlschema"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/SigNoz/signoz/pkg/sqlstore/sqlitesqlstore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddFactorTOTP(t *testing.T) {
	ctx := t.Context()
	settings := factorytest.NewSettings()
	store, err := sqlitesqlstore.New(ctx, settings, sqlstore.Config{
		Provider:   "sqlite",
		Connection: sqlstore.ConnectionConfig{MaxOpenConns: 1},
		Sqlite: sqlstore.SqliteConfig{
			Path:            filepath.Join(t.TempDir(), "test.db"),
			Mode:            "wal",
			BusyTimeout:     5 * time.Second,
			TransactionMode: "deferred",
		},
	})
	require.NoError(t, err)

	db := store.BunDB()
	_, err = db.ExecContext(ctx, `CREATE TABLE users (id TEXT PRIMARY KEY)`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO users (id) VALUES ('user-1')`)
	require.NoError(t, err)

	schema, err := sqlitesqlschema.New(ctx, settings, sqlschema.Config{}, store)
	require.NoError(t, err)
	migration, err := NewAddFactorTOTPFactory(store, schema).New(ctx, settings, Config{})
	require.NoError(t, err)

	require.NoError(t, migration.Up(ctx, db))
	require.NoError(t, migration.Up(ctx, db), "the migration must be idempotent")

	insertFactor := `INSERT INTO factor_totp (id, user_id, secret, confirmed, last_used_step, attempts, last_attempt_at, created_at, updated_at) VALUES (?, ?, 'secret', FALSE, 0, 0, '2026-01-01', '2026-01-01', '2026-01-01')`
	insertRecoveryCode := `INSERT INTO factor_totp_recovery_code (id, factor_totp_id, code_hash, created_at, updated_at) VALUES (?, ?, ?, '2026-01-01', '2026-01-01')`

	testCases := []struct {
		name  string
		query string
		args  []any
		pass  bool
	}{
		{name: "Factor", query: insertFactor, args: []any{"factor-1", "user-1"}, pass: true},
		{name: "SecondFactorOfUser", query: insertFactor, args: []any{"factor-2", "user-1"}, pass: false},
		{name: "FactorOfUnknownUser", query: insertFactor, args: []any{"factor-3", "user-2"}, pass: false},
		{name: "RecoveryCode", query: insertRecoveryCode, args: []any{"code-1", "factor-1", "hash-1"}, pass: true},
		{name: "SecondRecoveryCode", query: insertRecoveryCode, args: []any{"code-2", "factor-1", "hash-2"}, pass: true},
		{name: "SameRecoveryCode", query: insertRecoveryCode, args: []any{"code-3", "factor-1", "hash-1"}, pass: false},
		{name: "RecoveryCodeOfUnknownFactor", query: insertRecoveryCode, args: []any{"code-4", "factor-2", "hash-3"}, pass: false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := db.ExecContext(ctx, testCase.query, testCase.args...)
			assert.Equal(t, testCase.pass, err == nil, "error: %v", err)
		})
	}
}
