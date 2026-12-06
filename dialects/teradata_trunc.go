package dialects

import (
	"strings"

	exp "github.com/maltzsama/sqlglot-go/expressions"
)

// Teradata TRUNC: build_formatted_trunc (dialects/dialect.py:2317-2329) over build_trunc with
// the DD default unit, plus the format tables it reads (dialects/dialect.py:2332-2390).

// truncFormatToUnit ports TRUNC_FORMAT_TO_UNIT (dialects/dialect.py).
var truncFormatToUnit = map[string]string{
	"CC": "CENTURY", "SCC": "CENTURY",
	"SYYYY": "YEAR", "SYYY": "YEAR", "YYYY": "YEAR", "YEAR": "YEAR", "SYEAR": "YEAR",
	"YYY": "YEAR", "YY": "YEAR", "Y": "YEAR",
	"IYYY": "ISOYEAR", "IYY": "ISOYEAR", "IY": "ISOYEAR", "I": "ISOYEAR",
	"Q":     "QUARTER",
	"MONTH": "MONTH", "MON": "MONTH", "MM": "MONTH", "RM": "MONTH",
	"DAY": "WEEK", "DY": "WEEK", "D": "WEEK",
	"IW":  "ISOWEEK",
	"W":   "WEEK_OF_MONTH",
	"WW":  "WEEK_OF_YEAR",
	"DDD": "DAY", "DD": "DAY", "J": "DAY",
	"HH": "HOUR", "HH12": "HOUR", "HH24": "HOUR",
	"MI": "MINUTE",
	"SS": "SECOND",
}

// weekStartDayToDow ports WEEK_START_DAY_TO_DOW (dialects/dialect.py:2559-2567).
var weekStartDayToDow = map[string]int{
	"MONDAY": 1, "TUESDAY": 2, "WEDNESDAY": 3, "THURSDAY": 4, "FRIDAY": 5, "SATURDAY": 6, "SUNDAY": 7,
}

// pyMod is Python's modulo, whose result takes the sign of the divisor.
func pyMod(a, b int) int {
	m := a % b
	if m != 0 && (m < 0) != (b < 0) {
		m += b
	}
	return m
}

// teradataWeekOffset is Teradata's WEEK_OFFSET (dialects/teradata.py:12-14).
const teradataWeekOffset = -1

// The type families build_trunc tests against are the expressions package's TemporalTypes,
// NumericTypes and TextTypes.
func truncIsType(e exp.Expression, families map[exp.DType]bool) bool {
	if e == nil {
		return false
	}
	// A quoted literal is a VARCHAR operand, so it is a text type (exp.Literal.is_type).
	if e.Kind() == exp.KindLiteral && e.IsString() {
		return families[exp.DTypeVarchar]
	}
	if e.Kind() == exp.KindLiteral {
		return families[exp.DTypeInt] || families[exp.DTypeDouble]
	}
	if e.Kind() == exp.KindCast {
		e = asExprOrNil(e.Arg("to"))
		if e == nil {
			return false
		}
	}
	for dtype := range families {
		if e.IsType(dtype) {
			return true
		}
	}
	return false
}

func asExprOrNil(v any) exp.Expression {
	e, _ := v.(exp.Expression)
	return e
}

// teradataBuildTrunc ports build_trunc (dialects/dialect.py:2215-2248) for the Teradata case:
// a date operand (or a text unit) becomes DateTrunc, a numeric operand becomes Trunc, and anything
// else stays a TRUNC call.
func teradataBuildTrunc(args []exp.Expression) exp.Expression {
	this := seqGetExpr(args, 0)
	second := seqGetExpr(args, 1)
	const defaultUnit = "DD"
	if (truncIsType(this, exp.TemporalTypes) && (second != nil || defaultUnit != "")) ||
		(second != nil && truncIsType(second, exp.TextTypes)) {
		unit := second
		if unit == nil {
			unit = exp.LiteralString(defaultUnit)
		}
		return exp.DateTrunc(exp.Args{"this": this, "unit": unit, "unabbreviate": false})
	}
	if truncIsType(this, exp.NumericTypes) || truncIsType(second, exp.NumericTypes) {
		return exp.New(exp.KindTrunc, exp.Args{"this": this, "decimals": second})
	}
	return exp.Anonymous(exp.Args{"this": "TRUNC", "expressions": args})
}

// teradataBuildFormattedTrunc ports build_formatted_trunc (dialects/dialect.py:2317-2329)
// for Teradata (WEEK_OFFSET = -1, dialects/teradata.py:12).
func teradataBuildFormattedTrunc(args []exp.Expression) exp.Expression {
	return applyTruncFormatMapping(teradataBuildTrunc(args), teradataWeekOffset)
}

// oracleBuildFormattedTrunc ports build_formatted_trunc for Oracle (parsers/oracle.py:76),
// whose WEEK_OFFSET is also -1 (dialects/oracle.py:18).
func oracleBuildFormattedTrunc(args []exp.Expression) exp.Expression {
	return applyTruncFormatMapping(oracleBuildTrunc(args), -1)
}

// applyTruncFormatMapping ports the post-step of build_formatted_trunc
// (dialects/dialect.py:2321-2328): a DateTrunc whose unit is a raw date-format token is
// mapped through TRUNC_FORMAT_TO_UNIT; ISOWEEK (or WEEK, when the dialect's week does not
// start on Monday) becomes a WeekStart anchored at the dialect's first day of week.
func applyTruncFormatMapping(trunc exp.Expression, weekOffset int) exp.Expression {
	if trunc.Kind() != exp.KindDateTrunc {
		return trunc
	}
	unit := asExprOrNil(trunc.Arg("unit"))
	if unit == nil || !unit.IsString() {
		return trunc
	}
	mapped := truncFormatToUnit[strings.ToUpper(unit.Name())]
	if mapped == "ISOWEEK" || (mapped == "WEEK" && weekOffset != 0) {
		start := 1
		if mapped != "ISOWEEK" {
			start = pyMod(weekOffset, 7) + 1
		}
		for day, dow := range weekStartDayToDow {
			if dow == start {
				trunc.Set("unit", exp.WeekStart(exp.Args{"this": exp.Var(exp.Args{"this": day})}))
				break
			}
		}
	} else if mapped != "" {
		trunc.Set("unit", exp.LiteralString(mapped))
	}
	return trunc
}

func seqGetExpr(args []exp.Expression, i int) exp.Expression {
	if i < len(args) {
		return args[i]
	}
	return nil
}
