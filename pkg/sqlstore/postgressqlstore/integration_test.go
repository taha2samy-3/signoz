package postgressqlstore_test

import (
	"database/sql"
	"os"
	"testing"

	"github.com/SigNoz/signoz/pkg/authz"
	"github.com/SigNoz/signoz/pkg/authz/openfgaserver"
	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory/factorytest"
	"github.com/SigNoz/signoz/pkg/sqlmigration"
	"github.com/SigNoz/signoz/pkg/sqlschema"
	"github.com/SigNoz/signoz/pkg/sqlschema/postgressqlschema"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/SigNoz/signoz/pkg/sqlstore/postgressqlstore"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPostgresIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("TEST_POSTGRES_DSN is not set")
	}

	ctx := t.Context()
	settings := factorytest.NewSettings()
	store, err := postgressqlstore.New(ctx, settings, sqlstore.Config{
		Provider:   "postgres",
		Connection: sqlstore.ConnectionConfig{MaxOpenConns: 5},
		Postgres:   sqlstore.PostgresConfig{DSN: dsn},
	})
	require.NoError(t, err)
	defer func() { _ = store.SQLDB().Close() }()

	schema, err := postgressqlschema.New(ctx, settings, sqlschema.Config{}, store)
	require.NoError(t, err)

	db := store.BunDB()
	_, err = db.ExecContext(ctx, `
		DROP TABLE IF EXISTS factor_totp_recovery_code, factor_totp, pg_test_items, users CASCADE;
		CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT NOT NULL, status TEXT NOT NULL);
		CREATE UNIQUE INDEX puq_users_email_active ON users (email) WHERE status <> 'deleted';
		INSERT INTO users (id, email, status) VALUES ('u1', 'a@example.com', 'active');
	`)
	require.NoError(t, err)

	// Verify WrapNotFoundErrf and WrapAlreadyExistsErrf.
	var email string
	err = db.NewRaw(`SELECT email FROM users WHERE id = 'missing'`).Scan(ctx, &email)
	wrapped := store.WrapNotFoundErrf(err, errors.CodeNotFound, "missing user")
	assert.True(t, errors.Ast(wrapped, errors.TypeNotFound))

	_, err = db.ExecContext(ctx, `INSERT INTO users (id, email, status) VALUES ('u1', 'b@example.com', 'active')`)
	wrapped = store.WrapAlreadyExistsErrf(err, errors.CodeAlreadyExists, "duplicate user")
	assert.True(t, errors.Ast(wrapped, errors.TypeAlreadyExists))

	_, err = db.ExecContext(ctx, `DELETE FROM users WHERE id = 'nonexistent'`)
	require.NoError(t, err)
	assert.NotNil(t, store.WrapNotFoundErrf(sql.ErrNoRows, errors.CodeNotFound, "x"))

	// Verify schema introspection on users.
	usersTable, _, err := schema.GetTable(ctx, sqlschema.TableName("users"))
	require.NoError(t, err)
	require.Len(t, usersTable.Columns, 3)
	require.NotNil(t, usersTable.PrimaryKeyConstraint)
	assert.Equal(t, []sqlschema.ColumnName{"id"}, usersTable.PrimaryKeyConstraint.Columns())

	indices, err := schema.GetIndices(ctx, sqlschema.TableName("users"))
	require.NoError(t, err)
	require.Len(t, indices, 1)
	assert.Equal(t, "puq_users_email_active", indices[0].Name())

	// Verify fork migration 9001 (factor_totp) runs idempotently on Postgres.
	migration, err := sqlmigration.NewAddFactorTOTPFactory(store, schema).New(ctx, settings, sqlmigration.Config{})
	require.NoError(t, err)
	require.NoError(t, migration.Up(ctx, db))
	require.NoError(t, migration.Up(ctx, db))

	totpTable, _, err := schema.GetTable(ctx, sqlschema.TableName("factor_totp"))
	require.NoError(t, err)
	require.Len(t, totpTable.Columns, 9)
	require.Len(t, totpTable.ForeignKeyConstraints, 1)

	// Verify dialect helpers.
	exists, err := store.Dialect().ColumnExists(ctx, db, "factor_totp", "secret")
	require.NoError(t, err)
	assert.True(t, exists)
	require.NoError(t, store.Dialect().AddColumn(ctx, db, "users", "score", "INTEGER"))
	require.NoError(t, store.Dialect().IntToBoolean(ctx, db, "users", "score"))
	colType, err := store.Dialect().GetColumnType(ctx, db, "users", "score")
	require.NoError(t, err)
	assert.Equal(t, "boolean", colType)

	// Verify JSONB formatter executes validly in Postgres.
	_, err = db.ExecContext(ctx, `CREATE TABLE pg_test_items (id TEXT PRIMARY KEY, data TEXT NOT NULL)`)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO pg_test_items (id, data) VALUES ('1', '{"labels":{"service.name":"api"},"tags":["a","b"],"condition":{"thresholds":{"spec":[{"name":"high"}]}}}')`)
	require.NoError(t, err)

	f := store.Formatter()
	var svc string
	err = db.NewRaw(`SELECT `+string(f.JSONExtractMapValue("pg_test_items.data", "labels", "service.name"))+` FROM pg_test_items WHERE id = '1'`).Scan(ctx, &svc)
	require.NoError(t, err)
	assert.Equal(t, "api", svc)

	from, col := f.JSONArrayElements("pg_test_items.data", "$.condition.thresholds.spec", "threshold")
	var found int
	err = db.NewRaw(`SELECT COUNT(*) FROM pg_test_items WHERE EXISTS (SELECT 1 FROM `+string(from)+` WHERE `+string(f.LowerExpression(string(f.JSONExtractString(string(col), "$.name"))))+` = 'high')`).Scan(ctx, &found)
	require.NoError(t, err)
	assert.Equal(t, 1, found)

	// Verify OpenFGA can attach to the shared pgxpool.Pool.
	openfgaStore, err := openfgaserver.NewSQLStore(store, authz.Config{OpenFGA: authz.OpenFGAConfig{MaxTuplesPerWrite: 100}})
	require.NoError(t, err)
	assert.NotNil(t, openfgaStore)
	openfgaStore.Close()
}
