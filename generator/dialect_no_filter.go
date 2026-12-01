package generator

import (
	"github.com/maltzsama/sqlglot-go/expressions"
)

// noFilterSQL ports no_filter_sql (dialects/dialect.py:1575-1639), BigQuery's Filter transform:
// AGG(x) FILTER (WHERE cond) is rewritten as an aggregate over IF(cond, x, NULL), which works
// because aggregates skip NULLs. COUNT and COUNT_IF fold the condition in directly, and the
// ordered-set aggregates wrap their ORDER BY key instead of the argument.
func noFilterSQL(g *Generator, e expressions.Expression) string {
	agg := asExpression(e.This())
	if agg != nil && agg.Kind() == expressions.KindIgnoreNulls {
		agg = asExpression(agg.This())
	}

	var aggArg expressions.Expression
	if agg != nil && agg.Kind() == expressions.KindAnonymous {
		if args := agg.Expressions(); len(args) > 0 {
			aggArg = args[0]
		}
	} else if agg != nil {
		aggArg = asExpression(agg.This())
	}
	cond := asExpression(asExpression(e.Arg("expression")).Arg("this"))

	if agg != nil && agg.Kind() == expressions.KindWithinGroup {
		// Ordered-set aggregates take their input from the ORDER BY key, so the condition wraps
		// that key (dialect.py:1594-1600). Mode has no node in this port.
		if aggArg != nil && (aggArg.Kind() == expressions.KindPercentileCont || aggArg.Kind() == expressions.KindPercentileDisc) {
			for _, ordered := range asExpression(agg.Arg("expression")).Expressions() {
				key := asExpression(ordered.This())
				key.Replace(expressions.If(expressions.Args{
					"this": cond.Copy(), "true": key.Copy(), "false": expressions.Null(),
				}))
			}
			return g.gen(e.This())
		}
		// Besides the ordered-set aggregates, only these take WITHIN GROUP and the input values as
		// arguments (dialect.py:1602-1607).
		if aggArg != nil && (aggArg.Kind() == expressions.KindArrayAgg || aggArg.Kind() == expressions.KindGroupConcat) {
			aggArg = asExpression(aggArg.This())
		} else {
			g.unsupported("Unable to rewrite FILTER into the aggregate's arguments")
			return g.gen(e.This())
		}
	}

	// COUNT_IF's predicate takes the condition directly (dialect.py:1611-1613).
	if agg != nil && agg.Kind() == expressions.KindCountIf && (aggArg == nil || aggArg.Kind() != expressions.KindDistinct) {
		return g.gen(expressions.CountIf(expressions.Args{
			"this": expressions.And(expressions.Args{"this": cond, "expression": aggArg}),
		}))
	}

	// COUNT(*) FILTER (WHERE cond) counts qualifying rows (dialect.py:1617-1619).
	if agg != nil && agg.Kind() == expressions.KindCount && (aggArg == nil || aggArg.Kind() == expressions.KindStar) {
		return g.gen(expressions.CountIf(expressions.Args{"this": cond}))
	}

	// DISTINCT and ORDER BY belong to the argument list, so the condition wraps the values under
	// them (dialect.py:1623-1627).
	if aggArg != nil && aggArg.Kind() == expressions.KindOrder {
		aggArg = asExpression(aggArg.This())
	}
	var targets []expressions.Expression
	if aggArg != nil && aggArg.Kind() == expressions.KindDistinct {
		targets = aggArg.Expressions()
	} else if aggArg != nil {
		targets = []expressions.Expression{aggArg}
	}
	for _, target := range targets {
		target.Replace(expressions.If(expressions.Args{
			"this": cond.Copy(), "true": target.Copy(), "false": expressions.Null(),
		}))
	}

	// Where ARRAY_AGG keeps NULLs, IGNORE NULLS drops the rows the condition rejected
	// (dialect.py:1629-1636).
	if agg != nil && agg.Kind() == expressions.KindArrayAgg && g.dialect.ArrayAggIncludesNulls != nil && *g.dialect.ArrayAggIncludesNulls {
		agg.Set("nulls_excluded", nil)
		if agg == asExpression(e.This()) {
			return g.gen(expressions.IgnoreNulls(expressions.Args{"this": agg}))
		}
	}
	return g.gen(e.This())
}

func init() {
	registerDialectDispatch("bigquery", map[expressions.Kind]func(*Generator, expressions.Expression) string{
		expressions.KindFilter: noFilterSQL,
	})
}
