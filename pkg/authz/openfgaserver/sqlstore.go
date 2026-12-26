package openfgaserver

import (
	"github.com/SigNoz/signoz/pkg/authz"
	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/openfga/openfga/pkg/logger"
	"github.com/openfga/openfga/pkg/storage"
	"github.com/openfga/openfga/pkg/storage/postgres"
	"github.com/openfga/openfga/pkg/storage/sqlcommon"
	"github.com/openfga/openfga/pkg/storage/sqlite"
)

type pgPoolProvider interface {
	Pool() *pgxpool.Pool
}

// sharedDatastore uses a database that other services use too. They stop at the
// same time as the authz server, so it must not close the database under them.
type sharedDatastore struct {
	storage.OpenFGADatastore
}

func (*sharedDatastore) Close() {}

func NewSQLStore(store sqlstore.SQLStore, config authz.Config) (storage.OpenFGADatastore, error) {
	switch store.BunDB().Dialect().Name().String() {
	case "sqlite":
		datastore, err := sqlite.NewWithDB(store.SQLDB(), &sqlcommon.Config{
			MaxTuplesPerWriteField: config.OpenFGA.MaxTuplesPerWrite,
			MaxTypesPerModelField:  100,
		})
		if err != nil {
			return nil, err
		}

		return &sharedDatastore{OpenFGADatastore: datastore}, nil
	case "pg":
		poolStore, ok := store.(pgPoolProvider)
		if !ok {
			return nil, errors.Newf(errors.TypeInternal, errors.CodeInternal, "postgres store does not provide a pgxpool.Pool")
		}

		datastore, err := postgres.NewWithDB(poolStore.Pool(), nil, &sqlcommon.Config{
			MaxTuplesPerWriteField: config.OpenFGA.MaxTuplesPerWrite,
			MaxTypesPerModelField:  100,
			Logger:                 logger.NewNoopLogger(),
		})
		if err != nil {
			return nil, err
		}

		return &sharedDatastore{OpenFGADatastore: datastore}, nil
	}
	return nil, errors.Newf(errors.TypeInvalidInput, errors.CodeInvalidInput, "invalid store type: %s", store.BunDB().Dialect().Name().String())
}
