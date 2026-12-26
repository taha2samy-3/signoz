package postgressqlschema

import (
	"context"
	"database/sql"
	"strings"

	"github.com/SigNoz/signoz/pkg/errors"
	"github.com/SigNoz/signoz/pkg/factory"
	"github.com/SigNoz/signoz/pkg/sqlschema"
	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/uptrace/bun"
)

type provider struct {
	settings factory.ScopedProviderSettings
	fmter    sqlschema.SQLFormatter
	sqlstore sqlstore.SQLStore
	operator sqlschema.SQLOperator
}

func NewFactory(sqlstore sqlstore.SQLStore) factory.ProviderFactory[sqlschema.SQLSchema, sqlschema.Config] {
	return factory.NewProviderFactory(factory.MustNewName("postgres"), func(ctx context.Context, providerSettings factory.ProviderSettings, config sqlschema.Config) (sqlschema.SQLSchema, error) {
		return New(ctx, providerSettings, config, sqlstore)
	})
}

func New(_ context.Context, providerSettings factory.ProviderSettings, _ sqlschema.Config, sqlstore sqlstore.SQLStore) (sqlschema.SQLSchema, error) {
	settings := factory.NewScopedProviderSettings(providerSettings, "github.com/SigNoz/signoz/pkg/sqlschema/postgressqlschema")
	fmter := Formatter{sqlschema.NewFormatter(sqlstore.BunDB().Dialect())}

	return &provider{
		fmter:    fmter,
		settings: settings,
		sqlstore: sqlstore,
		operator: sqlschema.NewOperator(fmter, sqlschema.OperatorSupport{
			SCreateAndDropConstraint:                        true,
			SAlterTableAddAndDropColumnIfNotExistsAndExists: true,
			SAlterTableAlterColumnSetAndDrop:                true,
		}),
	}, nil
}

func (provider *provider) Formatter() sqlschema.SQLFormatter {
	return provider.fmter
}

func (provider *provider) Operator() sqlschema.SQLOperator {
	return provider.operator
}

func (provider *provider) GetTable(ctx context.Context, tableName sqlschema.TableName) (*sqlschema.Table, []*sqlschema.UniqueConstraint, error) {
	columns, err := provider.getColumns(ctx, tableName)
	if err != nil {
		return nil, nil, err
	}
	if len(columns) == 0 {
		return nil, nil, provider.sqlstore.WrapNotFoundErrf(sql.ErrNoRows, errors.CodeNotFound, "table (%s) not found", tableName)
	}

	pk, uniqueConstraints, err := provider.getKeyConstraints(ctx, tableName)
	if err != nil {
		return nil, nil, err
	}

	fks, err := provider.getForeignKeys(ctx, tableName)
	if err != nil {
		return nil, nil, err
	}

	return &sqlschema.Table{
		Name:                  tableName,
		Columns:               columns,
		PrimaryKeyConstraint:  pk,
		ForeignKeyConstraints: fks,
	}, uniqueConstraints, nil
}

func (provider *provider) getColumns(ctx context.Context, tableName sqlschema.TableName) ([]*sqlschema.Column, error) {
	type columnRow struct {
		Name       string         `bun:"column_name"`
		DataType   string         `bun:"data_type"`
		IsNullable string         `bun:"is_nullable"`
		Default    sql.NullString `bun:"column_default"`
	}

	var rows []columnRow
	err := provider.
		sqlstore.
		BunDB().
		NewRaw(`
			SELECT column_name, data_type, is_nullable, column_default
			FROM information_schema.columns
			WHERE table_schema = current_schema() AND table_name = ?
			ORDER BY ordinal_position
		`, string(tableName)).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}

	columns := make([]*sqlschema.Column, 0, len(rows))
	for _, row := range rows {
		col := &sqlschema.Column{
			Name:     sqlschema.ColumnName(row.Name),
			DataType: provider.fmter.DataTypeOf(row.DataType),
			Nullable: strings.EqualFold(row.IsNullable, "YES"),
		}
		if row.Default.Valid && !strings.EqualFold(row.Default.String, "NULL") {
			col.Default = row.Default.String
		}
		columns = append(columns, col)
	}

	return columns, nil
}

func (provider *provider) getKeyConstraints(ctx context.Context, tableName sqlschema.TableName) (*sqlschema.PrimaryKeyConstraint, []*sqlschema.UniqueConstraint, error) {
	type constraintRow struct {
		Name       string `bun:"constraint_name"`
		Type       string `bun:"constraint_type"`
		ColumnName string `bun:"column_name"`
	}

	var rows []constraintRow
	err := provider.
		sqlstore.
		BunDB().
		NewRaw(`
			SELECT tc.constraint_name, tc.constraint_type, kcu.column_name
			FROM information_schema.table_constraints AS tc
			JOIN information_schema.key_column_usage AS kcu
				ON tc.constraint_name = kcu.constraint_name
				AND tc.table_schema = kcu.table_schema
				AND tc.table_name = kcu.table_name
			WHERE tc.table_schema = current_schema()
				AND tc.table_name = ?
				AND tc.constraint_type IN ('PRIMARY KEY', 'UNIQUE')
			ORDER BY tc.constraint_name, kcu.ordinal_position
		`, string(tableName)).
		Scan(ctx, &rows)
	if err != nil {
		return nil, nil, err
	}

	var pk *sqlschema.PrimaryKeyConstraint
	uniqueByName := make(map[string]*sqlschema.UniqueConstraint)
	var uniqueOrder []string

	for _, row := range rows {
		if row.Type == "PRIMARY KEY" {
			if pk == nil {
				pk = (&sqlschema.PrimaryKeyConstraint{}).Named(row.Name).(*sqlschema.PrimaryKeyConstraint)
			}
			pk.ColumnNames = append(pk.ColumnNames, sqlschema.ColumnName(row.ColumnName))
			continue
		}

		uq, exists := uniqueByName[row.Name]
		if !exists {
			uq = (&sqlschema.UniqueConstraint{}).Named(row.Name).(*sqlschema.UniqueConstraint)
			uniqueByName[row.Name] = uq
			uniqueOrder = append(uniqueOrder, row.Name)
		}
		uq.ColumnNames = append(uq.ColumnNames, sqlschema.ColumnName(row.ColumnName))
	}

	uniqueConstraints := make([]*sqlschema.UniqueConstraint, 0, len(uniqueOrder))
	for _, name := range uniqueOrder {
		uniqueConstraints = append(uniqueConstraints, uniqueByName[name])
	}

	return pk, uniqueConstraints, nil
}

func (provider *provider) getForeignKeys(ctx context.Context, tableName sqlschema.TableName) ([]*sqlschema.ForeignKeyConstraint, error) {
	type fkRow struct {
		Name                  string `bun:"constraint_name"`
		ReferencingColumnName string `bun:"referencing_column"`
		ReferencedTableName   string `bun:"referenced_table"`
		ReferencedColumnName  string `bun:"referenced_column"`
	}

	var rows []fkRow
	err := provider.
		sqlstore.
		BunDB().
		NewRaw(`
			SELECT
				c.conname AS constraint_name,
				src_att.attname AS referencing_column,
				ref_cls.relname AS referenced_table,
				ref_att.attname AS referenced_column
			FROM pg_constraint AS c
			JOIN pg_class AS src_cls ON src_cls.oid = c.conrelid
			JOIN pg_namespace AS ns ON ns.oid = src_cls.relnamespace
			JOIN pg_class AS ref_cls ON ref_cls.oid = c.confrelid
			JOIN unnest(c.conkey, c.confkey) AS cols(src_attnum, ref_attnum) ON true
			JOIN pg_attribute AS src_att ON src_att.attrelid = src_cls.oid AND src_att.attnum = cols.src_attnum
			JOIN pg_attribute AS ref_att ON ref_att.attrelid = ref_cls.oid AND ref_att.attnum = cols.ref_attnum
			WHERE c.contype = 'f'
				AND ns.nspname = current_schema()
				AND src_cls.relname = ?
			ORDER BY c.conname, cols.src_attnum
		`, string(tableName)).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}

	fks := make([]*sqlschema.ForeignKeyConstraint, 0, len(rows))
	for _, row := range rows {
		fk := (&sqlschema.ForeignKeyConstraint{
			ReferencingColumnName: sqlschema.ColumnName(row.ReferencingColumnName),
			ReferencedTableName:   sqlschema.TableName(row.ReferencedTableName),
			ReferencedColumnName:  sqlschema.ColumnName(row.ReferencedColumnName),
		}).Named(row.Name).(*sqlschema.ForeignKeyConstraint)
		fks = append(fks, fk)
	}

	return fks, nil
}

func (provider *provider) GetIndices(ctx context.Context, tableName sqlschema.TableName) ([]sqlschema.Index, error) {
	type indexRow struct {
		Name        string         `bun:"index_name"`
		Predicate   sql.NullString `bun:"predicate"`
		Expressions []string       `bun:"expressions,array"`
		Columns     []string       `bun:"columns,array"`
		HasExpr     bool           `bun:"has_expr"`
	}

	var rows []indexRow
	err := provider.
		sqlstore.
		BunDB().
		NewRaw(`
			SELECT
				idx_cls.relname AS index_name,
				pg_get_expr(i.indpred, i.indrelid) AS predicate,
				ARRAY(
					SELECT pg_get_indexdef(i.indexrelid, k.ord::int, true)
					FROM generate_subscripts(i.indkey, 1) AS k(ord)
					WHERE k.ord <= i.indnkeyatts
					ORDER BY k.ord
				) AS expressions,
				ARRAY(
					SELECT a.attname
					FROM generate_subscripts(i.indkey, 1) AS k(ord)
					JOIN pg_attribute AS a ON a.attrelid = i.indrelid AND a.attnum = i.indkey[k.ord]
					WHERE k.ord <= i.indnkeyatts AND i.indkey[k.ord] > 0
					ORDER BY k.ord
				) AS columns,
				EXISTS (
					SELECT 1
					FROM generate_subscripts(i.indkey, 1) AS k(ord)
					WHERE k.ord <= i.indnkeyatts AND i.indkey[k.ord] = 0
				) AS has_expr
			FROM pg_index AS i
			JOIN pg_class AS tbl_cls ON tbl_cls.oid = i.indrelid
			JOIN pg_class AS idx_cls ON idx_cls.oid = i.indexrelid
			JOIN pg_namespace AS ns ON ns.oid = tbl_cls.relnamespace
			WHERE ns.nspname = current_schema()
				AND tbl_cls.relname = ?
				AND i.indisunique = true
				AND i.indisprimary = false
				AND NOT EXISTS (
					SELECT 1
					FROM pg_constraint AS c
					WHERE c.conindid = i.indexrelid
						AND c.contype IN ('p', 'u')
				)
			ORDER BY idx_cls.relname
		`, string(tableName)).
		Scan(ctx, &rows)
	if err != nil {
		return nil, provider.sqlstore.WrapNotFoundErrf(err, errors.CodeNotFound, "no indices for table (%s) found", tableName)
	}

	indices := make([]sqlschema.Index, 0, len(rows))
	for _, row := range rows {
		partial := row.Predicate.Valid && strings.TrimSpace(row.Predicate.String) != ""
		if row.HasExpr && partial {
			// PartialUniqueIndex cannot represent expression keys.
			continue
		}

		cols := make([]sqlschema.ColumnName, 0, len(row.Columns))
		for _, col := range row.Columns {
			cols = append(cols, sqlschema.ColumnName(col))
		}

		var index sqlschema.Index
		if partial {
			index = &sqlschema.PartialUniqueIndex{
				TableName:   tableName,
				ColumnNames: cols,
				Where:       strings.TrimSpace(row.Predicate.String),
			}
		} else if row.HasExpr {
			index = &sqlschema.UniqueIndexWithExpressions{
				TableName:   tableName,
				Expressions: row.Expressions,
			}
		} else {
			index = &sqlschema.UniqueIndex{
				TableName:   tableName,
				ColumnNames: cols,
			}
		}

		if index.Name() != row.Name {
			index = index.Named(row.Name)
		}
		indices = append(indices, index)
	}

	return indices, nil
}

func (provider *provider) ToggleFKEnforcement(_ context.Context, _ bun.IDB, _ bool) error {
	// Managed PostgreSQL instances commonly disallow session_replication_role
	// changes for non-superuser roles; constraints stay enforced.
	return nil
}
