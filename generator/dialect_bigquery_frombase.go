package generator

import (
	"github.com/maltzsama/sqlglot-go/expressions"
)

// bigQueryFromBaseSQL ports frombase_sql (generators/bigquery.py:815-828). Hex is the only base
// BigQuery can cast from, and the sign goes before the 0x prefix, so FROM_BASE(x, 16) becomes
// CAST(REGEXP_REPLACE(x, '^([+-]?)', '\10x') AS INT64). Any other base keeps the function fallback.
func bigQueryFromBaseSQL(g *Generator, e expressions.Expression) string {
	base := asExpression(e.Arg("expression"))
	if base == nil || base.Name() != "16" {
		g.unsupported("FROM_BASE is only supported for base 16")
		return g.functionFallbackSQL(e)
	}
	prefixed := expressions.Anonymous(expressions.Args{
		"this": "REGEXP_REPLACE",
		"expressions": []expressions.Expression{
			e.This(),
			expressions.LiteralString("^([+-]?)"),
			expressions.LiteralString("\\10x"),
		},
	})
	return g.gen(expressions.Cast(expressions.Args{
		"this": prefixed,
		"to":   expressions.DTypeBigInt.IntoExpr(nil),
	}))
}

func init() {
	registerDialectDispatch("bigquery", map[expressions.Kind]func(*Generator, expressions.Expression) string{
		expressions.KindFromBase: bigQueryFromBaseSQL,
	})
}
