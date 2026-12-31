package sqlmigration

import (
	"context"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/sqlschema"
	"github.com/SigNoz/signoz/pkg/sqlstore"
)

type addCollectorFleet struct {
	sqlstore  sqlstore.SQLStore
	sqlschema sqlschema.SQLSchema
}

func NewAddCollectorFleetFactory(sqlstore sqlstore.SQLStore, sqlschema sqlschema.SQLSchema) factory.ProviderFactory[SQLMigration, Config] {
	return factory.NewProviderFactory(factory.MustNewName("add_collector_fleet"), func(_ context.Context, _ factory.ProviderSettings, _ Config) (SQLMigration, error) {
		return &addCollectorFleet{sqlstore: sqlstore, sqlschema: sqlschema}, nil
	})
}

func (migration *addCollectorFleet) Register(migrations *migrate.Migrations) error {
	return migrations.Register(migration.Up, migration.Down)
}

func (migration *addCollectorFleet) Up(ctx context.Context, db *bun.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	op := migration.sqlschema.Operator()
	sqls := op.CreateTable(&sqlschema.Table{
		Name: "collector_cluster",
		Columns: []*sqlschema.Column{
			{Name: "id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "org_id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "name", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "token_hash", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "data_endpoint", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "created_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
			{Name: "updated_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
		},
		PrimaryKeyConstraint: &sqlschema.PrimaryKeyConstraint{ColumnNames: []sqlschema.ColumnName{"id"}},
		ForeignKeyConstraints: []*sqlschema.ForeignKeyConstraint{
			{
				ReferencingColumnName: sqlschema.ColumnName("org_id"),
				ReferencedTableName:   sqlschema.TableName("organizations"),
				ReferencedColumnName:  sqlschema.ColumnName("id"),
			},
		},
	})

	sqls = append(sqls, op.CreateTable(&sqlschema.Table{
		Name: "collector_instance",
		Columns: []*sqlschema.Column{
			{Name: "id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "cluster_id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "instance_uid", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "version", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "state", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "last_seen_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
			{Name: "last_error", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "created_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
			{Name: "updated_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
		},
		PrimaryKeyConstraint: &sqlschema.PrimaryKeyConstraint{ColumnNames: []sqlschema.ColumnName{"id"}},
		ForeignKeyConstraints: []*sqlschema.ForeignKeyConstraint{
			{
				ReferencingColumnName: sqlschema.ColumnName("cluster_id"),
				ReferencedTableName:   sqlschema.TableName("collector_cluster"),
				ReferencedColumnName:  sqlschema.ColumnName("id"),
			},
		},
	})...)

	sqls = append(sqls, op.CreateTable(&sqlschema.Table{
		Name: "collector_source",
		Columns: []*sqlschema.Column{
			{Name: "id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "org_id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "kind", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "name", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "spec", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "enabled", DataType: sqlschema.DataTypeBoolean, Nullable: false},
			{Name: "created_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
			{Name: "updated_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
		},
		PrimaryKeyConstraint: &sqlschema.PrimaryKeyConstraint{ColumnNames: []sqlschema.ColumnName{"id"}},
		ForeignKeyConstraints: []*sqlschema.ForeignKeyConstraint{
			{
				ReferencingColumnName: sqlschema.ColumnName("org_id"),
				ReferencedTableName:   sqlschema.TableName("organizations"),
				ReferencedColumnName:  sqlschema.ColumnName("id"),
			},
		},
	})...)

	sqls = append(sqls, op.CreateTable(&sqlschema.Table{
		Name: "collector_source_cluster",
		Columns: []*sqlschema.Column{
			{Name: "source_id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "cluster_id", DataType: sqlschema.DataTypeText, Nullable: false},
		},
		PrimaryKeyConstraint: &sqlschema.PrimaryKeyConstraint{ColumnNames: []sqlschema.ColumnName{"source_id", "cluster_id"}},
		ForeignKeyConstraints: []*sqlschema.ForeignKeyConstraint{
			{
				ReferencingColumnName: sqlschema.ColumnName("source_id"),
				ReferencedTableName:   sqlschema.TableName("collector_source"),
				ReferencedColumnName:  sqlschema.ColumnName("id"),
			},
			{
				ReferencingColumnName: sqlschema.ColumnName("cluster_id"),
				ReferencedTableName:   sqlschema.TableName("collector_cluster"),
				ReferencedColumnName:  sqlschema.ColumnName("id"),
			},
		},
	})...)

	sqls = append(sqls, op.CreateTable(&sqlschema.Table{
		Name: "collector_secret",
		Columns: []*sqlschema.Column{
			{Name: "id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "org_id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "name", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "kind", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "file_name", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "ciphertext", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "created_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
			{Name: "updated_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
		},
		PrimaryKeyConstraint: &sqlschema.PrimaryKeyConstraint{ColumnNames: []sqlschema.ColumnName{"id"}},
		ForeignKeyConstraints: []*sqlschema.ForeignKeyConstraint{
			{
				ReferencingColumnName: sqlschema.ColumnName("org_id"),
				ReferencedTableName:   sqlschema.TableName("organizations"),
				ReferencedColumnName:  sqlschema.ColumnName("id"),
			},
		},
	})...)

	sqls = append(sqls, op.CreateTable(&sqlschema.Table{
		Name: "collector_config_version",
		Columns: []*sqlschema.Column{
			{Name: "id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "cluster_id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "version", DataType: sqlschema.DataTypeInteger, Nullable: false},
			{Name: "yaml", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "hash", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "state", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "created_by", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "created_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
			{Name: "updated_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
		},
		PrimaryKeyConstraint: &sqlschema.PrimaryKeyConstraint{ColumnNames: []sqlschema.ColumnName{"id"}},
		ForeignKeyConstraints: []*sqlschema.ForeignKeyConstraint{
			{
				ReferencingColumnName: sqlschema.ColumnName("cluster_id"),
				ReferencedTableName:   sqlschema.TableName("collector_cluster"),
				ReferencedColumnName:  sqlschema.ColumnName("id"),
			},
		},
	})...)

	for _, index := range []*sqlschema.UniqueIndex{
		{TableName: "collector_cluster", ColumnNames: []sqlschema.ColumnName{"org_id", "name"}},
		{TableName: "collector_cluster", ColumnNames: []sqlschema.ColumnName{"token_hash"}},
		{TableName: "collector_instance", ColumnNames: []sqlschema.ColumnName{"cluster_id", "instance_uid"}},
		{TableName: "collector_source", ColumnNames: []sqlschema.ColumnName{"org_id", "name"}},
		{TableName: "collector_secret", ColumnNames: []sqlschema.ColumnName{"org_id", "name"}},
		{TableName: "collector_config_version", ColumnNames: []sqlschema.ColumnName{"cluster_id", "version"}},
	} {
		sqls = append(sqls, op.CreateIndex(index)...)
	}

	for _, sql := range sqls {
		if _, err := tx.ExecContext(ctx, string(sql)); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (migration *addCollectorFleet) Down(context.Context, *bun.DB) error {
	return nil
}
