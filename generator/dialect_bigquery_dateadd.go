package generator

import (
	"strings"

	"github.com/maltzsama/sqlglot-go/expressions"
)

// bigQueryFirstArgTyped ports FIRST_ARG_TYPED (generators/bigquery.py:49-57): the expressions whose
// type follows their first argument, so the walk in dateadd_sql looks through them.
func bigQueryFirstArgTyped(e expressions.Expression) bool {
	switch e.Kind() {
	case expressions.KindParen, expressions.KindDateAdd, expressions.KindDateSub,
		expressions.KindTimestampTrunc, expressions.KindTimestampAdd, expressions.KindTimestampSub:
		return true
	}
	return false
}

// bigQueryTimestampTyped ports TIMESTAMP_TYPED (generators/bigquery.py:59): AT TIME ZONE plus the
// TIMESTAMP_EXPRESSIONS of typing/__init__.py:51-58.
func bigQueryTimestampTyped(e expressions.Expression) bool {
	switch e.Kind() {
	case expressions.KindAtTimeZone, expressions.KindCurrentTimestamp, expressions.KindStrToTime,
		expressions.KindTimeStrToTime, expressions.KindTimestampAdd, expressions.KindTimestampSub,
		expressions.KindUnixToTime:
		return true
	}
	return false
}

// bigQueryDateAddSQL ports dateadd_sql / datesub_sql (generators/bigquery.py:857-881). A
// WEEK/MONTH/QUARTER/YEAR shift over a TIMESTAMP-valued operand (or a zoned TIME_STR_TO_TIME, or a
// CAST to TIMESTAMP WITH TIME ZONE) is computed on the UTC DATETIME and wrapped in TIMESTAMP, since
// TIMESTAMP arithmetic only takes units up to DAY. Anything else is DATE_ADD / DATE_SUB over an
// INTERVAL.
func bigQueryDateAddSQL(kind string) func(*Generator, expressions.Expression) string {
	fallback := bigQueryDateAddIntervalSQL("DATE", kind)
	return func(g *Generator, e expressions.Expression) string {
		// expression.text("unit") is the upper-case unit name in upstream; the Go trino builder keeps
		// the literal as written, so compare on the normalized name.
		unit := strings.ToUpper(unitToVarValue(asExpression(e.Arg("unit"))).Name())
		if unit == "WEEK" || unit == "MONTH" || unit == "QUARTER" || unit == "YEAR" {
			node := asExpression(e.This())
			for node != nil && bigQueryFirstArgTyped(node) {
				node = asExpression(node.This())
			}
			if node != nil && bigQueryShiftsAsTimestamp(node) {
				shiftKind := expressions.KindDatetimeAdd
				if kind == "SUB" {
					shiftKind = expressions.KindDatetimeSub
				}
				shifted := expressions.New(shiftKind, expressions.Args{
					"this":       expressions.TsOrDsToDatetime(expressions.Args{"this": e.This()}),
					"expression": e.Arg("expression"),
					"unit":       e.Arg("unit"),
				})
				return g.funcCall("TIMESTAMP", []any{shifted}, "(", ")", true)
			}
		}
		return fallback(g, e)
	}
}

// bigQueryShiftsAsTimestamp reports whether the shifted operand is TIMESTAMP-typed: a zoned
// TIME_STR_TO_TIME, a TIMESTAMP-typed expression, or a CAST to TIMESTAMP WITH TIME ZONE
// (generators/bigquery.py:866-873).
func bigQueryShiftsAsTimestamp(node expressions.Expression) bool {
	if node.Kind() == expressions.KindTimeStrToTime {
		return truthy(node.Arg("zone"))
	}
	if bigQueryTimestampTyped(node) {
		return true
	}
	if node.IsType(expressions.DTypeTimestampTz) {
		return true
	}
	if node.Kind() == expressions.KindCast {
		return expressions.DataTypeIsType(asExpression(node.Arg("to")), false, expressions.DTypeTimestampTz)
	}
	return false
}

func init() {
	registerDialectDispatch("bigquery", map[expressions.Kind]func(*Generator, expressions.Expression) string{
		expressions.KindDateAdd: bigQueryDateAddSQL("ADD"),
		expressions.KindDateSub: bigQueryDateAddSQL("SUB"),
	})
}
