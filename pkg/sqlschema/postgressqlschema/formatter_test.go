package postgressqlschema

import (
	"testing"

	"github.com/SigNoz/signoz/pkg/sqlschema"
	"github.com/stretchr/testify/assert"
	"github.com/uptrace/bun/dialect/pgdialect"
)

func TestFormatter(t *testing.T) {
	f := Formatter{sqlschema.NewFormatter(pgdialect.New())}

	assert.Equal(t, "BYTEA", f.SQLDataTypeOf(sqlschema.DataTypeBytea))
	assert.Equal(t, "DOUBLE PRECISION", f.SQLDataTypeOf(sqlschema.DataTypeNumeric))
	assert.Equal(t, "TIMESTAMPTZ", f.SQLDataTypeOf(sqlschema.DataTypeTimestamp))
	assert.Equal(t, "TEXT", f.SQLDataTypeOf(sqlschema.DataTypeText))
	assert.Equal(t, "BIGINT", f.SQLDataTypeOf(sqlschema.DataTypeBigInt))
	assert.Equal(t, "INTEGER", f.SQLDataTypeOf(sqlschema.DataTypeInteger))
	assert.Equal(t, "BOOLEAN", f.SQLDataTypeOf(sqlschema.DataTypeBoolean))

	cases := map[string]sqlschema.DataType{
		"bytea":                       sqlschema.DataTypeBytea,
		"character varying":           sqlschema.DataTypeText,
		"varchar":                     sqlschema.DataTypeText,
		"text":                        sqlschema.DataTypeText,
		"double precision":            sqlschema.DataTypeNumeric,
		"real":                        sqlschema.DataTypeNumeric,
		"numeric":                     sqlschema.DataTypeNumeric,
		"bigint":                      sqlschema.DataTypeBigInt,
		"integer":                     sqlschema.DataTypeInteger,
		"smallint":                    sqlschema.DataTypeInteger,
		"boolean":                     sqlschema.DataTypeBoolean,
		"bool":                        sqlschema.DataTypeBoolean,
		"timestamp":                   sqlschema.DataTypeTimestamp,
		"timestamptz":                 sqlschema.DataTypeTimestamp,
		"timestamp with time zone":    sqlschema.DataTypeTimestamp,
		"timestamp without time zone": sqlschema.DataTypeTimestamp,
	}

	for raw, want := range cases {
		assert.Equal(t, want, f.DataTypeOf(raw), "data type %q", raw)
	}
}
