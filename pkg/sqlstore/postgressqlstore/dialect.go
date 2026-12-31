package postgressqlstore

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/schema"
)

const (
	identityCol = "id"
	textType    = "text"
)

var symbolicFKReferences = map[string]string{
	"org":                  `("org_id") REFERENCES "organizations" ("id")`,
	"user":                 `("user_id") REFERENCES "users" ("id") ON DELETE CASCADE ON UPDATE CASCADE`,
	"user_no_cascade":      `("user_id") REFERENCES "users" ("id")`,
	"factor_password":      `("password_id") REFERENCES "factor_password" ("id")`,
	"cloud_integration":    `("cloud_integration_id") REFERENCES "cloud_integration" ("id") ON DELETE CASCADE`,
	"agent_config_version": `("version_id") REFERENCES "agent_config_version" ("id")`,
}

type dialect struct{}

func quoteIdent(db bun.IDB, ident string) string {
	return string(schema.NewFormatter(db.Dialect()).AppendIdent(nil, ident))
}

func isIntegerType(columnType string) bool {
	switch strings.ToLower(columnType) {
	case "integer", "bigint", "smallint", "int", "int2", "int4", "int8":
		return true
	default:
		return false
	}
}

func resolveFKReference(reference string) (string, bool) {
	if fk, ok := symbolicFKReferences[reference]; ok {
		return fk, true
	}
	if strings.Contains(strings.ToUpper(reference), "REFERENCES") {
		return reference, true
	}
	return "", false
}

func (d *dialect) GetColumnType(ctx context.Context, db bun.IDB, table string, column string) (string, error) {
	var columnType string
	err := db.
		NewSelect().
		Column("data_type").
		TableExpr("information_schema.columns").
		Where("table_schema = current_schema()").
		Where("table_name = ?", table).
		Where("column_name = ?", column).
		Scan(ctx, &columnType)
	if err != nil {
		return "", err
	}

	return columnType, nil
}

// The integer default cannot be cast to the new type, so both conversions drop it, as SQLite does.
func (d *dialect) IntToTimestamp(ctx context.Context, db bun.IDB, table string, column string) error {
	columnType, err := d.GetColumnType(ctx, db, table, column)
	if err != nil {
		return err
	}

	if !isIntegerType(columnType) {
		return nil
	}

	qTable := quoteIdent(db, table)
	qCol := quoteIdent(db, column)
	query := fmt.Sprintf(
		"ALTER TABLE %s ALTER COLUMN %s DROP DEFAULT, ALTER COLUMN %s TYPE TIMESTAMPTZ USING to_timestamp(%s)",
		qTable, qCol, qCol, qCol,
	)
	_, err = db.ExecContext(ctx, query)
	return err
}

func (d *dialect) IntToBoolean(ctx context.Context, db bun.IDB, table string, column string) error {
	exists, err := d.ColumnExists(ctx, db, table, column)
	if err != nil || !exists {
		return err
	}

	columnType, err := d.GetColumnType(ctx, db, table, column)
	if err != nil {
		return err
	}

	if !isIntegerType(columnType) {
		return nil
	}

	qTable := quoteIdent(db, table)
	qCol := quoteIdent(db, column)
	query := fmt.Sprintf(
		"ALTER TABLE %s ALTER COLUMN %s DROP DEFAULT, ALTER COLUMN %s TYPE BOOLEAN USING (%s <> 0)",
		qTable, qCol, qCol, qCol,
	)
	_, err = db.ExecContext(ctx, query)
	return err
}

func (d *dialect) AddNotNullDefaultToColumn(ctx context.Context, db bun.IDB, table string, column, columnType, defaultValue string) error {
	qTable := quoteIdent(db, table)
	qCol := quoteIdent(db, column)

	if _, err := db.ExecContext(ctx, fmt.Sprintf("UPDATE %s SET %s = %s WHERE %s IS NULL", qTable, qCol, defaultValue, qCol)); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET DEFAULT %s", qTable, qCol, defaultValue)); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s SET NOT NULL", qTable, qCol)); err != nil {
		return err
	}

	return nil
}

func (d *dialect) ColumnExists(ctx context.Context, db bun.IDB, table string, column string) (bool, error) {
	var count int
	err := db.
		NewSelect().
		ColumnExpr("COUNT(*)").
		TableExpr("information_schema.columns").
		Where("table_schema = current_schema()").
		Where("table_name = ?", table).
		Where("column_name = ?", column).
		Scan(ctx, &count)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (d *dialect) AddColumn(ctx context.Context, db bun.IDB, table string, column string, columnExpr string) error {
	exists, err := d.ColumnExists(ctx, db, table, column)
	if err != nil || exists {
		return err
	}

	_, err = db.
		NewAddColumn().
		IfNotExists().
		Table(table).
		ColumnExpr(quoteIdent(db, column) + " " + columnExpr).
		Exec(ctx)
	return err
}

func (d *dialect) DropColumn(ctx context.Context, db bun.IDB, table string, column string) error {
	exists, err := d.ColumnExists(ctx, db, table, column)
	if err != nil || !exists {
		return err
	}

	_, err = db.ExecContext(ctx, fmt.Sprintf("ALTER TABLE %s DROP COLUMN IF EXISTS %s", quoteIdent(db, table), quoteIdent(db, column)))
	return err
}

func (d *dialect) RenameColumn(ctx context.Context, db bun.IDB, table string, oldColumnName string, newColumnName string) (bool, error) {
	oldExists, err := d.ColumnExists(ctx, db, table, oldColumnName)
	if err != nil {
		return false, err
	}

	newExists, err := d.ColumnExists(ctx, db, table, newColumnName)
	if err != nil {
		return false, err
	}

	if newExists {
		return true, nil
	}

	if !oldExists {
		return false, errors.Newf(errors.TypeInvalidInput, errors.CodeInvalidInput, "old column: %s doesn't exist", oldColumnName)
	}

	query := fmt.Sprintf("ALTER TABLE %s RENAME COLUMN %s TO %s", quoteIdent(db, table), quoteIdent(db, oldColumnName), quoteIdent(db, newColumnName))
	if _, err := db.ExecContext(ctx, query); err != nil {
		return false, err
	}

	return true, nil
}

func (d *dialect) TableExists(ctx context.Context, db bun.IDB, table interface{}) (bool, error) {
	tableName := db.Dialect().Tables().Get(reflect.TypeOf(table)).Name
	var count int
	err := db.
		NewSelect().
		ColumnExpr("COUNT(*)").
		TableExpr("information_schema.tables").
		Where("table_schema = current_schema()").
		Where("table_name = ?", tableName).
		Scan(ctx, &count)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (d *dialect) RenameTableAndModifyModel(ctx context.Context, db bun.IDB, oldModel interface{}, newModel interface{}, references []string, cb func(context.Context) error) error {
	if len(references) == 0 {
		return errors.Newf(errors.TypeInvalidInput, errors.CodeInvalidInput, "cannot run migration without reference")
	}

	exists, err := d.TableExists(ctx, db, newModel)
	if err != nil || exists {
		return err
	}

	var fkReferences []string
	for _, reference := range references {
		if fk, ok := resolveFKReference(reference); ok && !slices.Contains(fkReferences, fk) {
			fkReferences = append(fkReferences, fk)
		}
	}

	createTable := db.NewCreateTable().IfNotExists().Model(newModel)
	for _, fk := range fkReferences {
		createTable = createTable.ForeignKey(fk)
	}
	if _, err := createTable.Exec(ctx); err != nil {
		return err
	}

	if err := cb(ctx); err != nil {
		return err
	}

	_, err = db.NewDropTable().IfExists().Model(oldModel).Exec(ctx)
	return err
}

func (d *dialect) recreateWithModel(ctx context.Context, db bun.IDB, oldModel interface{}, newModel interface{}, reference string, cb func(context.Context) error) error {
	oldTableName := db.Dialect().Tables().Get(reflect.TypeOf(oldModel)).Name
	newTableName := db.Dialect().Tables().Get(reflect.TypeOf(newModel)).Name

	createTable := db.NewCreateTable().IfNotExists().Model(newModel)
	if fk, ok := resolveFKReference(reference); ok {
		createTable = createTable.ForeignKey(fk)
	}
	if _, err := createTable.Exec(ctx); err != nil {
		return err
	}

	if err := cb(ctx); err != nil {
		return err
	}

	if _, err := db.NewDropTable().IfExists().Model(oldModel).Exec(ctx); err != nil {
		return err
	}

	_, err := db.ExecContext(ctx, fmt.Sprintf("ALTER TABLE %s RENAME TO %s", quoteIdent(db, newTableName), quoteIdent(db, oldTableName)))
	return err
}

func (d *dialect) UpdatePrimaryKey(ctx context.Context, db bun.IDB, oldModel interface{}, newModel interface{}, reference string, cb func(context.Context) error) error {
	if reference == "" {
		return errors.Newf(errors.TypeInvalidInput, errors.CodeInvalidInput, "cannot run migration without reference")
	}

	oldTableName := db.Dialect().Tables().Get(reflect.TypeOf(oldModel)).Name
	columnType, err := d.GetColumnType(ctx, db, oldTableName, identityCol)
	if err != nil {
		return err
	}
	if strings.EqualFold(columnType, textType) {
		return nil
	}

	return d.recreateWithModel(ctx, db, oldModel, newModel, reference, cb)
}

func (d *dialect) AddPrimaryKey(ctx context.Context, db bun.IDB, oldModel interface{}, newModel interface{}, reference string, cb func(context.Context) error) error {
	if reference == "" {
		return errors.Newf(errors.TypeInvalidInput, errors.CodeInvalidInput, "cannot run migration without reference")
	}

	oldTableName := db.Dialect().Tables().Get(reflect.TypeOf(oldModel)).Name
	identityExists, err := d.ColumnExists(ctx, db, oldTableName, identityCol)
	if err != nil || identityExists {
		return err
	}

	return d.recreateWithModel(ctx, db, oldModel, newModel, reference, cb)
}

func (d *dialect) DropColumnWithForeignKeyConstraint(ctx context.Context, db bun.IDB, model interface{}, column string) error {
	tableName := db.Dialect().Tables().Get(reflect.TypeOf(model)).Name
	exists, err := d.ColumnExists(ctx, db, tableName, column)
	if err != nil || !exists {
		return err
	}

	var constraintNames []string
	err = db.
		NewSelect().
		ColumnExpr("tc.constraint_name").
		TableExpr("information_schema.table_constraints AS tc").
		Join("JOIN information_schema.key_column_usage AS kcu ON tc.constraint_name = kcu.constraint_name AND tc.table_schema = kcu.table_schema AND tc.table_name = kcu.table_name").
		Where("tc.table_schema = current_schema()").
		Where("tc.table_name = ?", tableName).
		Where("tc.constraint_type = 'FOREIGN KEY'").
		Where("kcu.column_name = ?", column).
		Scan(ctx, &constraintNames)
	if err != nil {
		return err
	}

	qTable := quoteIdent(db, tableName)
	for _, constraintName := range constraintNames {
		if _, err := db.ExecContext(ctx, fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT IF EXISTS %s", qTable, quoteIdent(db, constraintName))); err != nil {
			return err
		}
	}

	_, err = db.ExecContext(ctx, fmt.Sprintf("ALTER TABLE %s DROP COLUMN IF EXISTS %s", qTable, quoteIdent(db, column)))
	return err
}

func (d *dialect) ToggleForeignKeyConstraint(_ context.Context, _ *bun.DB, _ bool) error {
	// PostgreSQL does not have a SQLite-style PRAGMA foreign_keys toggle, and
	// managed PostgreSQL services typically forbid session_replication_role for
	// non-superuser accounts.
	return nil
}
