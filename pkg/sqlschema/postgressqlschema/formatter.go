package postgressqlschema

import (
	"strings"

	"github.com/SigNoz/signoz/pkg/sqlschema"
)

type Formatter struct {
	sqlschema.Formatter
}

func (formatter Formatter) SQLDataTypeOf(dataType sqlschema.DataType) string {
	switch dataType {
	case sqlschema.DataTypeBytea:
		return "BYTEA"
	case sqlschema.DataTypeNumeric:
		return "DOUBLE PRECISION"
	case sqlschema.DataTypeTimestamp:
		return "TIMESTAMPTZ"
	default:
		return strings.ToUpper(dataType.String())
	}
}

func (formatter Formatter) DataTypeOf(dataType string) sqlschema.DataType {
	switch strings.ToUpper(strings.TrimSpace(dataType)) {
	case "BYTEA":
		return sqlschema.DataTypeBytea
	case "CHARACTER VARYING", "VARCHAR", "TEXT":
		return sqlschema.DataTypeText
	case "DOUBLE PRECISION", "REAL", "NUMERIC":
		return sqlschema.DataTypeNumeric
	case "BIGINT", "INT8":
		return sqlschema.DataTypeBigInt
	case "INTEGER", "INT", "INT4", "SMALLINT", "INT2":
		return sqlschema.DataTypeInteger
	case "BOOLEAN", "BOOL":
		return sqlschema.DataTypeBoolean
	case "TIMESTAMP", "TIMESTAMPTZ", "TIMESTAMP WITH TIME ZONE", "TIMESTAMP WITHOUT TIME ZONE":
		return sqlschema.DataTypeTimestamp
	default:
		return formatter.Formatter.DataTypeOf(dataType)
	}
}
