package totptest

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/SigNoz/signoz/pkg/factory/factorytest"
	"github.com/SigNoz/signoz/pkg/sqlmigration"
	"github.com/SigNoz/signoz/pkg/sqlschema"
	"github.com/SigNoz/signoz/pkg/sqlschema/sqlitesqlschema"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/SigNoz/signoz/pkg/sqlstore/sqlitesqlstore"
	"github.com/SigNoz/signoz/pkg/types"
	"github.com/SigNoz/signoz/pkg/types/authtypes"
	"github.com/SigNoz/signoz/pkg/types/preferencetypes"
	"github.com/SigNoz/signoz/pkg/valuer"
	"github.com/stretchr/testify/require"
)

const Password = "password123Z$"

// NewSQLStore returns a SQLite store with the tables of a user, and those of the migration that adds two-factor codes.
func NewSQLStore(t *testing.T, hooks ...sqlstore.SQLStoreHook) sqlstore.SQLStore {
	t.Helper()

	settings := factorytest.NewSettings()
	store, err := sqlitesqlstore.New(t.Context(), settings, sqlstore.Config{
		Provider:   "sqlite",
		Connection: sqlstore.ConnectionConfig{MaxOpenConns: 20},
		Sqlite: sqlstore.SqliteConfig{
			Path:            filepath.Join(t.TempDir(), "test.db"),
			Mode:            "wal",
			BusyTimeout:     10 * time.Second,
			TransactionMode: "immediate",
		},
	}, hooks...)
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.SQLDB().Close() })

	for _, model := range []any{
		new(types.User),
		new(types.FactorPassword),
		new(types.ResetPasswordToken),
		new(preferencetypes.StorableUserPreference),
		new(authtypes.StorableToken),
		new(authtypes.Role),
		new(authtypes.UserRole),
	} {
		_, err := store.BunDB().NewCreateTable().Model(model).Exec(t.Context())
		require.NoError(t, err)
	}

	schema, err := sqlitesqlschema.New(t.Context(), settings, sqlschema.Config{}, store)
	require.NoError(t, err)

	migration, err := sqlmigration.NewAddFactorTOTPFactory(store, schema).New(t.Context(), settings, sqlmigration.Config{})
	require.NoError(t, err)
	require.NoError(t, migration.Up(t.Context(), store.BunDB()))

	return store
}

// CreateUser inserts the user, with Password as the password.
func CreateUser(t *testing.T, store sqlstore.SQLStore, user *types.User) *types.User {
	t.Helper()

	_, err := store.BunDB().NewInsert().Model(user).Exec(t.Context())
	require.NoError(t, err)

	factorPassword, err := types.NewFactorPassword(Password, user.ID.StringValue())
	require.NoError(t, err)

	_, err = store.BunDB().NewInsert().Model(factorPassword).Exec(t.Context())
	require.NoError(t, err)

	return user
}

func CreateActiveUser(t *testing.T, store sqlstore.SQLStore, email string, orgID valuer.UUID) *types.User {
	t.Helper()

	user, err := types.NewUser("Jane", valuer.MustNewEmail(email), orgID, types.UserStatusActive)
	require.NoError(t, err)

	return CreateUser(t, store, user)
}
