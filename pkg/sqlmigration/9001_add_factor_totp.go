package sqlmigration

import (
	"context"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"

	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/sqlschema"
	"github.com/SigNoz/signoz/pkg/sqlstore"
)

type addFactorTOTP struct {
	sqlstore  sqlstore.SQLStore
	sqlschema sqlschema.SQLSchema
}

func NewAddFactorTOTPFactory(sqlstore sqlstore.SQLStore, sqlschema sqlschema.SQLSchema) factory.ProviderFactory[SQLMigration, Config] {
	return factory.NewProviderFactory(factory.MustNewName("add_factor_totp"), func(_ context.Context, _ factory.ProviderSettings, _ Config) (SQLMigration, error) {
		return &addFactorTOTP{sqlstore: sqlstore, sqlschema: sqlschema}, nil
	})
}

func (migration *addFactorTOTP) Register(migrations *migrate.Migrations) error {
	return migrations.Register(migration.Up, migration.Down)
}

func (migration *addFactorTOTP) Up(ctx context.Context, db *bun.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	sqls := migration.sqlschema.Operator().CreateTable(&sqlschema.Table{
		Name: "factor_totp",
		Columns: []*sqlschema.Column{
			{Name: "id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "user_id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "secret", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "confirmed", DataType: sqlschema.DataTypeBoolean, Nullable: false},
			{Name: "last_used_step", DataType: sqlschema.DataTypeBigInt, Nullable: false},
			{Name: "attempts", DataType: sqlschema.DataTypeInteger, Nullable: false},
			{Name: "last_attempt_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
			{Name: "created_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
			{Name: "updated_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
		},
		PrimaryKeyConstraint: &sqlschema.PrimaryKeyConstraint{ColumnNames: []sqlschema.ColumnName{"id"}},
		ForeignKeyConstraints: []*sqlschema.ForeignKeyConstraint{
			{
				ReferencingColumnName: sqlschema.ColumnName("user_id"),
				ReferencedTableName:   sqlschema.TableName("users"),
				ReferencedColumnName:  sqlschema.ColumnName("id"),
			},
		},
	})

	sqls = append(sqls, migration.sqlschema.Operator().CreateTable(&sqlschema.Table{
		Name: "factor_totp_recovery_code",
		Columns: []*sqlschema.Column{
			{Name: "id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "factor_totp_id", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "code_hash", DataType: sqlschema.DataTypeText, Nullable: false},
			{Name: "created_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
			{Name: "updated_at", DataType: sqlschema.DataTypeTimestamp, Nullable: false},
		},
		PrimaryKeyConstraint: &sqlschema.PrimaryKeyConstraint{ColumnNames: []sqlschema.ColumnName{"id"}},
		ForeignKeyConstraints: []*sqlschema.ForeignKeyConstraint{
			{
				ReferencingColumnName: sqlschema.ColumnName("factor_totp_id"),
				ReferencedTableName:   sqlschema.TableName("factor_totp"),
				ReferencedColumnName:  sqlschema.ColumnName("id"),
			},
		},
	})...)

	for _, index := range []*sqlschema.UniqueIndex{
		{TableName: "factor_totp", ColumnNames: []sqlschema.ColumnName{"user_id"}},
		{TableName: "factor_totp_recovery_code", ColumnNames: []sqlschema.ColumnName{"factor_totp_id", "code_hash"}},
	} {
		sqls = append(sqls, migration.sqlschema.Operator().CreateIndex(index)...)
	}

	for _, sql := range sqls {
		if _, err := tx.ExecContext(ctx, string(sql)); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (migration *addFactorTOTP) Down(context.Context, *bun.DB) error {
	return nil
}
