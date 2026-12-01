package generator

import (
	"github.com/maltzsama/sqlglot-go/expressions"
)

// bigQueryExtractPart ports _extract_part (generators/bigquery.py:239-240): the date part is
// rendered as EXTRACT(<part> FROM <this>).
func bigQueryExtractPart(part string) func(*Generator, expressions.Expression) string {
	return func(g *Generator, e expressions.Expression) string {
		return g.gen(expressions.Extract(expressions.Args{
			"this":       expressions.Var(expressions.Args{"this": part}),
			"expression": e.This(),
		}))
	}
}

// bigQueryDayOfWeekIsoSQL ports _day_of_week_iso_sql (generators/bigquery.py:243-246):
// DAYOFWEEK is Sunday=1..Saturday=7, ISO is Monday=1..Sunday=7, so the template is
// (MOD(EXTRACT(DAYOFWEEK FROM x) + 5, 7) + 1).
func bigQueryDayOfWeekIsoSQL(g *Generator, e expressions.Expression) string {
	extract := expressions.Extract(expressions.Args{
		"this":       expressions.Var(expressions.Args{"this": "DAYOFWEEK"}),
		"expression": e.This(),
	})
	mod := expressions.Mod(expressions.Args{
		"this":       expressions.Add(expressions.Args{"this": extract, "expression": expressions.LiteralNumber(5)}),
		"expression": expressions.LiteralNumber(7),
	})
	inner := expressions.Add(expressions.Args{"this": mod, "expression": expressions.LiteralNumber(1)})
	return g.gen(expressions.Paren(expressions.Args{"this": inner}))
}

// Registered as a separate init so the EXTRACT-based date parts stay next to their port.
func init() {
	registerDialectDispatch("bigquery", map[expressions.Kind]func(*Generator, expressions.Expression) string{
		// generators/bigquery.py:519-625: the date-part functions render as EXTRACT.
		expressions.KindDay:          bigQueryExtractPart("DAY"),
		expressions.KindDayOfMonth:   bigQueryExtractPart("DAY"),
		expressions.KindDayOfWeek:    bigQueryExtractPart("DAYOFWEEK"),
		expressions.KindDayOfWeekIso: bigQueryDayOfWeekIsoSQL,
		expressions.KindDayOfYear:    bigQueryExtractPart("DAYOFYEAR"),
		expressions.KindHour:         bigQueryExtractPart("HOUR"),
		expressions.KindMonth:        bigQueryExtractPart("MONTH"),
		expressions.KindQuarter:      bigQueryExtractPart("QUARTER"),
		expressions.KindWeekOfYear:   bigQueryExtractPart("ISOWEEK"),
		expressions.KindYear:         bigQueryExtractPart("YEAR"),
	})
}
