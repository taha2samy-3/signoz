package postgressqlstore

import (
	"strings"

	"github.com/SigNoz/signoz/pkg/sqlstore"
	"github.com/uptrace/bun/schema"
)

type formatter struct {
	bunf schema.Formatter
}

func newFormatter(dialect schema.Dialect) sqlstore.SQLFormatter {
	return &formatter{bunf: schema.NewFormatter(dialect)}
}

// parseJSONPath splits a JSONPath expression like "$.spec.display.name" or
// `$.labels."my.key"` into unescaped object keys.
func parseJSONPath(path string) []string {
	p := strings.TrimSpace(path)
	if p == "" || p == "$" {
		return nil
	}

	p = strings.TrimPrefix(p, "$")
	p = strings.TrimPrefix(p, ".")
	if p == "" {
		return nil
	}

	var (
		segments []string
		buf      strings.Builder
		quote    byte
	)

	flush := func() {
		if buf.Len() > 0 {
			segments = append(segments, buf.String())
			buf.Reset()
		}
	}

	for i := 0; i < len(p); i++ {
		ch := p[i]
		if quote != 0 {
			if ch == '\\' && i+1 < len(p) {
				i++
				buf.WriteByte(p[i])
				continue
			}
			if ch == quote {
				quote = 0
				segments = append(segments, buf.String())
				buf.Reset()
				continue
			}
			buf.WriteByte(ch)
			continue
		}

		switch ch {
		case '"', '\'':
			quote = ch
		case '.':
			flush()
		default:
			buf.WriteByte(ch)
		}
	}
	flush()

	return segments
}

func (f *formatter) appendJSONExpr(sql []byte, column string, segments []string, asText bool) []byte {
	sql = f.bunf.AppendIdent(sql, column)
	sql = append(sql, "::jsonb"...)
	if len(segments) == 0 {
		if asText {
			sql = append(sql, "#>>'{}'"...)
		}
		return sql
	}

	for i, seg := range segments {
		if asText && i == len(segments)-1 {
			sql = append(sql, "->>"...)
		} else {
			sql = append(sql, "->"...)
		}
		sql = schema.Append(f.bunf, sql, seg)
	}
	return sql
}

func (f *formatter) JSONExtractString(column, path string) []byte {
	return f.appendJSONExpr(nil, column, parseJSONPath(path), true)
}

func (f *formatter) JSONExtractMapValue(column, mapField, key string) []byte {
	return f.appendJSONExpr(nil, column, []string{mapField, key}, true)
}

func (f *formatter) JSONType(column, path string) []byte {
	var sql []byte
	sql = append(sql, "jsonb_typeof("...)
	sql = f.appendJSONExpr(sql, column, parseJSONPath(path), false)
	sql = append(sql, ')')
	return sql
}

func (f *formatter) JSONIsArray(column, path string) []byte {
	var sql []byte
	sql = append(sql, f.JSONType(column, path)...)
	sql = append(sql, " = "...)
	sql = schema.Append(f.bunf, sql, "array")
	return sql
}

func (f *formatter) appendGuardedJSON(sql []byte, column, path, expectedType, fallback string) []byte {
	expr := f.appendJSONExpr(nil, column, parseJSONPath(path), false)
	sql = append(sql, "CASE WHEN jsonb_typeof("...)
	sql = append(sql, expr...)
	sql = append(sql, ") = '"...)
	sql = append(sql, expectedType...)
	sql = append(sql, "' THEN "...)
	sql = append(sql, expr...)
	sql = append(sql, " ELSE '"...)
	sql = append(sql, fallback...)
	sql = append(sql, "'::jsonb END"...)
	return sql
}

func (f *formatter) JSONArrayElements(column, path, alias string) ([]byte, []byte) {
	var sql []byte
	sql = append(sql, "jsonb_array_elements("...)
	sql = f.appendGuardedJSON(sql, column, path, "array", "[]")
	sql = append(sql, ") AS "...)
	sql = f.bunf.AppendIdent(sql, alias)
	sql = append(sql, "(value)"...)

	return sql, append([]byte(alias), ".value"...)
}

func (f *formatter) JSONArrayOfStrings(column, path, alias string) ([]byte, []byte) {
	var sql []byte
	sql = append(sql, "jsonb_array_elements_text("...)
	sql = f.appendGuardedJSON(sql, column, path, "array", "[]")
	sql = append(sql, ") AS "...)
	sql = f.bunf.AppendIdent(sql, alias)
	sql = append(sql, "(value)"...)

	return sql, append([]byte(alias), ".value"...)
}

func (f *formatter) JSONKeys(column, path, alias string) ([]byte, []byte) {
	var sql []byte
	sql = append(sql, "jsonb_object_keys("...)
	sql = f.appendGuardedJSON(sql, column, path, "object", "{}")
	sql = append(sql, ") AS "...)
	sql = f.bunf.AppendIdent(sql, alias)
	sql = append(sql, "(key)"...)

	return sql, append([]byte(alias), ".key"...)
}

func (f *formatter) JSONArrayAgg(expression string) []byte {
	var sql []byte
	sql = append(sql, "jsonb_agg("...)
	sql = append(sql, expression...)
	sql = append(sql, ')')
	return sql
}

func (f *formatter) JSONArrayLiteral(values ...string) []byte {
	var sql []byte
	sql = append(sql, "jsonb_build_array("...)
	for idx, value := range values {
		if idx > 0 {
			sql = append(sql, ", "...)
		}
		sql = schema.Append(f.bunf, sql, value)
	}
	sql = append(sql, ')')
	return sql
}

func (f *formatter) TextToJsonColumn(column string) []byte {
	var sql []byte
	sql = f.bunf.AppendIdent(sql, column)
	sql = append(sql, "::jsonb"...)
	return sql
}

func (f *formatter) LowerExpression(expression string) []byte {
	var sql []byte
	sql = append(sql, "lower("...)
	sql = append(sql, expression...)
	sql = append(sql, ')')
	return sql
}

func (f *formatter) EscapeLikePattern(value string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
}
