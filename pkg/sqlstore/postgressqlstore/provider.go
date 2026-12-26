package postgressqlstore

import (
	"context"
	"database/sql"
	stderrors "errors"
	"log/slog"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
)

const (
	pgCodeUniqueViolation     = "23505"
	pgCodeForeignKeyViolation = "23503"
)

type provider struct {
	settings  factory.ScopedProviderSettings
	pool      *pgxpool.Pool
	sqldb     *sql.DB
	bundb     *sqlstore.BunDB
	dialect   *dialect
	formatter sqlstore.SQLFormatter
}

func NewFactory(hookFactories ...factory.ProviderFactory[sqlstore.SQLStoreHook, sqlstore.Config]) factory.ProviderFactory[sqlstore.SQLStore, sqlstore.Config] {
	return factory.NewProviderFactory(factory.MustNewName("postgres"), func(ctx context.Context, providerSettings factory.ProviderSettings, config sqlstore.Config) (sqlstore.SQLStore, error) {
		hooks := make([]sqlstore.SQLStoreHook, len(hookFactories))
		for i, hookFactory := range hookFactories {
			hook, err := hookFactory.New(ctx, providerSettings, config)
			if err != nil {
				return nil, err
			}

			hooks[i] = hook
		}

		return New(ctx, providerSettings, config, hooks...)
	})
}

func New(ctx context.Context, providerSettings factory.ProviderSettings, config sqlstore.Config, hooks ...sqlstore.SQLStoreHook) (sqlstore.SQLStore, error) {
	settings := factory.NewScopedProviderSettings(providerSettings, "github.com/SigNoz/signoz/pkg/sqlstore/postgressqlstore")

	if config.Postgres.DSN == "" {
		return nil, errors.NewInvalidInputf(errors.CodeInvalidInput, "postgres dsn is required")
	}

	poolConfig, err := pgxpool.ParseConfig(config.Postgres.DSN)
	if err != nil {
		return nil, errors.WrapInvalidInputf(err, errors.CodeInvalidInput, "invalid postgres dsn")
	}

	if config.Connection.MaxOpenConns > 0 {
		poolConfig.MaxConns = int32(config.Connection.MaxOpenConns)
	}
	if config.Connection.MaxConnLifetime > 0 {
		poolConfig.MaxConnLifetime = config.Connection.MaxConnLifetime
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, err
	}

	sqldb := stdlib.OpenDBFromPool(pool)
	if config.Connection.MaxOpenConns > 0 {
		sqldb.SetMaxOpenConns(config.Connection.MaxOpenConns)
	}
	if config.Connection.MaxConnLifetime > 0 {
		sqldb.SetConnMaxLifetime(config.Connection.MaxConnLifetime)
	}

	settings.Logger().InfoContext(
		ctx,
		"connected to postgres",
		slog.String("host", poolConfig.ConnConfig.Host),
		slog.Uint64("port", uint64(poolConfig.ConnConfig.Port)),
		slog.String("database", poolConfig.ConnConfig.Database),
	)

	bunDB := sqlstore.NewBunDB(settings, sqldb, pgdialect.New(), hooks)
	return &provider{
		settings:  settings,
		pool:      pool,
		sqldb:     sqldb,
		bundb:     bunDB,
		dialect:   new(dialect),
		formatter: newFormatter(bunDB.Dialect()),
	}, nil
}

// Pool returns the underlying pgxpool.Pool so PostgreSQL-backed components
// such as OpenFGA can share the same connection pool.
func (provider *provider) Pool() *pgxpool.Pool {
	return provider.pool
}

func (provider *provider) BunDB() *bun.DB {
	return provider.bundb.DB
}

func (provider *provider) SQLDB() *sql.DB {
	return provider.sqldb
}

func (provider *provider) Dialect() sqlstore.SQLDialect {
	return provider.dialect
}

func (provider *provider) Formatter() sqlstore.SQLFormatter {
	return provider.formatter
}

func (provider *provider) BunDBCtx(ctx context.Context) bun.IDB {
	return provider.bundb.BunDBCtx(ctx)
}

func (provider *provider) RunInTxCtx(ctx context.Context, opts *sql.TxOptions, cb func(ctx context.Context) error) error {
	return provider.bundb.RunInTxCtx(ctx, opts, cb)
}

func (provider *provider) WrapNotFoundErrf(err error, code errors.Code, format string, args ...any) error {
	if stderrors.Is(err, sql.ErrNoRows) {
		return errors.Wrapf(err, errors.TypeNotFound, code, format, args...)
	}

	return err
}

func (provider *provider) WrapAlreadyExistsErrf(err error, code errors.Code, format string, args ...any) error {
	var pgErr *pgconn.PgError
	if stderrors.As(err, &pgErr) && (pgErr.Code == pgCodeUniqueViolation || pgErr.Code == pgCodeForeignKeyViolation) {
		return errors.Wrapf(err, errors.TypeAlreadyExists, code, format, args...)
	}

	return err
}
