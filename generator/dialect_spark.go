package generator

import (
	"strings"

	"github.com/maltzsama/sqlglot-go/expressions"
)

// Spark registers SparkGenerator's TYPE_MAPPING additions (generators/spark.py:76-83), its
// TRANSFORMS (generators/spark.py:91-147) and its method overrides
// (generators/spark.py:149-207). Databricks inherits this table through dialectParents.
func init() {
	registerDialectTypeMapping("spark", map[expressions.DType]string{
		expressions.DTypeMoney:        "DECIMAL(15, 4)",
		expressions.DTypeSmallMoney:   "DECIMAL(6, 4)",
		expressions.DTypeUUID:         "STRING",
		expressions.DTypeTimestampLtz: "TIMESTAMP_LTZ",
		expressions.DTypeTimestampNtz: "TIMESTAMP_NTZ",
	})

	registerDialectDispatch("spark", map[expressions.Kind]func(*Generator, expressions.Expression) string{
		expressions.KindArrayInsert: sparkArrayInsertSQL,
		// The BIT_* aggregates and BIT_COUNT are plain renames.
		expressions.KindBitwiseAndAgg: clickhouseRename("BIT_AND"),
		expressions.KindBitwiseOrAgg:  clickhouseRename("BIT_OR"),
		expressions.KindBitwiseXorAgg: clickhouseRename("BIT_XOR"),
		expressions.KindBitwiseCount:  clickhouseRename("BIT_COUNT"),
		// generators/spark.py:107-115: the Spark 3 CREATE preprocess chain replaces the
		// Spark 2 PARTITIONED BY schema fold with move_partitioned_by_to_schema_columns.
		expressions.KindCreate:                sparkCreate,
		expressions.KindCurrentVersion:        clickhouseRename("VERSION"),
		expressions.KindDateFromUnixDate:      clickhouseRename("DATE_FROM_UNIX_DATE"),
		expressions.KindGroupConcat:           sparkGroupConcat,
		expressions.KindEndsWith:              clickhouseRename("ENDSWITH"),
		expressions.KindStartsWith:            clickhouseRename("STARTSWITH"),
		expressions.KindJSONKeys:              clickhouseRename("JSON_OBJECT_KEYS"),
		expressions.KindPartitionedByProperty: sparkPartitionedByProperty,
		expressions.KindSafeAdd:               clickhouseRename("TRY_ADD"),
		expressions.KindSafeDivide:            clickhouseRename("TRY_DIVIDE"),
		expressions.KindSafeMultiply:          clickhouseRename("TRY_MULTIPLY"),
		expressions.KindSafeSubtract:          clickhouseRename("TRY_SUBTRACT"),
		expressions.KindTimestampFromParts:    clickhouseRename("MAKE_TIMESTAMP"),
		expressions.KindDateAdd:               sparkDateArithmeticSQL,
		expressions.KindDateSub:               sparkDateArithmeticSQL,
		expressions.KindTsOrDsAdd:             sparkDateAddSQL,
		expressions.KindTimestampAdd:          sparkDateAddSQL,
		expressions.KindDatetimeDiff:          sparkTimestampDiffSQL,
		expressions.KindTimestampDiff:         sparkTimestampDiffSQL,
		// generators/spark.py:139-141: a safe TryCast renders TRY_CAST, otherwise the Spark 2
		// cast_sql override applies unchanged.
		expressions.KindTryCast: sparkTryCastSQL,
		expressions.KindIfBlock: sparkIfBlockSQL,
		// generators/spark.py:142-144 removes the inherited mappings so the base behavior
		// applies: AnyValue keeps its own name, DateDiff uses datediff_sql, With the base
		// with_sql.
		expressions.KindAnyValue: func(g *Generator, e expressions.Expression) string {
			return g.functionFallbackSQL(e)
		},
		expressions.KindDateDiff: sparkDateDiffSQL,
		// generators/spark.py:149-157 restores the base IGNORE NULLS rendering and renders a
		// safe bracket back as TRY_ELEMENT_AT.
		expressions.KindIgnoreNulls: (*Generator).ignoreNullsSQL,
		expressions.KindBracket:     sparkBracketSQL,
		// generators/spark.py:159-186.
		expressions.KindComputedColumnConstraint:  sparkComputedColumnConstraintSQL,
		expressions.KindPlaceholder:               sparkPlaceholderSQL,
		expressions.KindReadParquet:               sparkReadParquetSQL,
		expressions.KindIsNan:                     clickhouseRename("ISNAN"),
		expressions.KindFromISO8601Date:           sparkISO8601Cast("DATE"),
		expressions.KindFromISO8601Timestamp:      sparkISO8601Cast("TIMESTAMP"),
		expressions.KindFromISO8601TimestampNanos: sparkISO8601Cast("TIMESTAMP"),
		expressions.KindArgMin:                    sparkMinBySQL,
		expressions.KindAnonymous: func(g *Generator, e expressions.Expression) string {
			switch strings.ToUpper(e.Text("this")) {
			case "MAP":
				if args := e.Expressions(); len(args) == 2 {
					return g.funcCall("MAP_FROM_ARRAYS", listToAny(args), "(", ")", true)
				}
			case "TO_HEX":
				if args := e.Expressions(); len(args) == 1 {
					return g.funcCall("HEX", []any{args[0]}, "(", ")", true)
				}
			case "DATEFROMPARTS":
				return g.funcCall("MAKE_DATE", listToAny(e.Expressions()), "(", ")", true)
			case "TRY":
				// generators/hive.py:224 TRY_SUPPORTED = False: TRY(...) collapses to its input.
				if args := e.Expressions(); len(args) == 1 {
					return g.gen(args[0])
				}
			case "TO_NUMBER":
				if args := e.Expressions(); len(args) == 1 {
					return g.gen(expressions.Cast(expressions.Args{
						"this": args[0],
						"to":   expressions.DataType(expressions.Args{"this": expressions.DTypeDouble}),
					}))
				}
			}
			return g.anonymousSQL(e)
		},
		expressions.KindMD5Digest: func(g *Generator, e expressions.Expression) string {
			return "UNHEX(MD5(" + g.sqlKey(e, "this") + "))"
		},
		expressions.KindUuid: func(g *Generator, e expressions.Expression) string {
			if truthy(e.Arg("is_string")) || e.Arg("name") != nil {
				return "CAST(UUID() AS STRING)"
			}
			return "UUID()"
		},
		expressions.KindLastDay: func(g *Generator, e expressions.Expression) string {
			return g.funcCall("LAST_DAY", []any{e.This()}, "(", ")", true)
		},
		expressions.KindTrunc: func(g *Generator, e expressions.Expression) string {
			return "CAST(" + g.sqlKey(e, "this") + " AS BIGINT)"
		},
		expressions.KindArrayConstructCompact: func(g *Generator, e expressions.Expression) string {
			return "ARRAY_COMPACT(ARRAY(" + g.expressions(exprsOptions{expression: e, flat: true}) + "))"
		},
		expressions.KindExtract: func(g *Generator, e expressions.Expression) string {
			unit := ""
			if u := asExpression(e.Arg("this")); u != nil {
				unit = u.Name()
			}
			return "EXTRACT(" + unit + " FROM " + g.sqlKey(e, "expression") + ")"
		},
		expressions.KindToArray:      sparkToArraySQL,
		expressions.KindDatetimeAdd:  sparkIntervalOpSQL("+"),
		expressions.KindDatetimeSub:  sparkIntervalOpSQL("-"),
		expressions.KindTimestampSub: sparkIntervalOpSQL("-"),
		expressions.KindJoin: func(g *Generator, e expressions.Expression) string {
			if e.Arg("hint") != nil {
				e = e.Copy()
				e.Set("hint", nil)
			}
			return g.joinSQL(e)
		},
		expressions.KindTable: func(g *Generator, e expressions.Expression) string {
			if e.Arg("hints") != nil {
				e = e.Copy()
				e.Set("hints", nil)
			}
			if this := asExpression(e.This()); this != nil && this.Kind() == expressions.KindGenerateSeries {
				return hiveTableSQL(g, e)
			}
			return g.tableSQL(e)
		},
		expressions.KindNational: func(g *Generator, e expressions.Expression) string {
			return g.gen(expressions.LiteralString(e.Name()))
		},
	})
}

// sparkCreate ports the expressions.Create preprocess chain (generators/spark.py:107-115).
func sparkCreate(g *Generator, e expressions.Expression) string {
	return g.createSQL(movePartitionedByToSchemaColumns(
		ctasWithTmpTablesToCreateTmpView(removeUniqueConstraints(e), true)))
}

// sparkArrayInsertSQL ports the ArrayInsert lambda (generators/spark.py:98-100).
func sparkArrayInsertSQL(g *Generator, e expressions.Expression) string {
	return g.funcCall("ARRAY_INSERT", []any{e.This(), e.Arg("position"), e.Arg("expression")}, "(", ")", true)
}

// sparkGroupConcat ports groupconcat_sql (dialects/dialect.py:2539-2583) for Spark 3+, whose
// default dialect version is >= 4: LISTAGG(this, separator), with a trailing ORDER pushed into
// a WITHIN GROUP clause.
func sparkGroupConcat(g *Generator, e expressions.Expression) string {
	this := asExpression(e.Arg("this"))
	separator := g.sqlKey(e, "separator")
	if separator == "" {
		separator = "','"
	}

	var limit expressions.Expression
	if this != nil && this.Kind() == expressions.KindLimit && this.This() != nil {
		limit = this
		this = this.This().Pop()
	}

	var order expressions.Expression
	if this != nil {
		order = this.Find(expressions.KindOrder)
	}
	if order != nil && order.This() != nil {
		this = order.This().Pop()
	}

	args := []string{g.gen(this), separator}
	listagg := "LISTAGG(" + strings.Join(args, ", ")
	if limit != nil {
		listagg += g.gen(limit)
	}
	listagg += ")"
	if order != nil {
		return g.withinGroupSQL(expressions.WithinGroup(expressions.Args{
			"this": listagg, "expression": order,
		}))
	}
	return listagg
}

// sparkPartitionedByProperty ports the PartitionedByProperty lambda (generators/spark.py:
// 123-125), including _normalize_partition (generators/spark.py:23-29).
func sparkPartitionedByProperty(g *Generator, e expressions.Expression) string {
	var parts []any
	if this := asExpression(e.Arg("this")); this != nil {
		for _, item := range this.Expressions() {
			if item.Kind() == expressions.KindLiteral {
				parts = append(parts, g.gen(expressions.ToIdentifier(item.Name())))
				continue
			}
			parts = append(parts, g.gen(item))
		}
	}
	return "PARTITIONED BY " + g.wrap(g.expressions(exprsOptions{sqls: parts, skipFirst: true}))
}

// sparkDateAddSQL ports _dateadd_sql (generators/spark.py:32-53).
func sparkDateAddSQL(g *Generator, e expressions.Expression) string {
	unit := asExpression(e.Arg("unit"))
	if unit == nil || (e.Kind() == expressions.KindTsOrDsAdd && strings.ToUpper(e.Text("unit")) == "DAY") {
		return g.funcCall("DATE_ADD", []any{e.This(), e.Arg("expression")}, "(", ")", true)
	}
	dateAdd := g.funcCall("DATE_ADD", []any{unitToVarValue(unit), e.Arg("expression"), e.This()}, "(", ")", true)
	if e.Kind() != expressions.KindTsOrDsAdd {
		return dateAdd
	}
	// TsOrDsAdd.return_type (expressions/temporal.py:147-155) defaults to DATE.
	returnType := asExpression(e.Arg("return_type"))
	if returnType == nil {
		returnType = expressions.DTypeDate.IntoExpr(nil)
	}
	if !returnType.IsType(expressions.DTypeTimestamp, expressions.DTypeDatetime) {
		return "CAST(" + dateAdd + " AS " + g.gen(returnType) + ")"
	}
	return dateAdd
}

// sparkDateArithmeticSQL ports Spark's DateAdd/DateSub timestamp-unit override.
func sparkDateArithmeticSQL(g *Generator, e expressions.Expression) string {
	unit := strings.ToUpper(e.Text("unit"))
	switch unit {
	case "HOUR", "MINUTE", "SECOND", "MILLISECOND", "MICROSECOND":
		amount := asExpression(e.Arg("expression"))
		if e.Kind() == expressions.KindDateSub {
			// generators/spark.py:151 __neg__ wraps a Binary copy in Paren so a compound
			// amount negates as a whole: TIMESTAMPADD(HOUR, -(n + 1), ts).
			amount = expressions.Neg(expressions.Args{"this": wrapBinaryExpr(amount)})
		}
		return g.funcCall("TIMESTAMPADD", []any{
			unitToVarValue(asExpression(e.Arg("unit"))), amount, e.Arg("this"),
		}, "(", ")", true)
	default:
		return g.hiveAddDateSQL(e)
	}
}

// sparkDateDiffSQL ports datediff_sql (generators/spark.py:165-172).
func sparkDateDiffSQL(g *Generator, e expressions.Expression) string {
	end := g.sqlKey(e, "this")
	start := g.sqlKey(e, "expression")
	if unit := asExpression(e.Arg("unit")); unit != nil {
		return g.funcCall("DATEDIFF", []any{expressions.Var(expressions.Args{"this": strings.ToUpper(unit.Name())}), start, end}, "(", ")", true)
	}
	return g.funcCall("DATEDIFF", []any{end, start}, "(", ")", true)
}

// sparkTimestampDiffSQL ports timestampdiff_sql (dialects/dialect.py:2519-2520):
// TIMESTAMPDIFF(unit, expression, this).
func sparkTimestampDiffSQL(g *Generator, e expressions.Expression) string {
	return g.funcCall("TIMESTAMPDIFF", []any{
		asExpression(e.Arg("unit")), e.Arg("expression"), e.This(),
	}, "(", ")", true)
}

// sparkTryCastSQL ports the TryCast lambda (generators/spark.py:139-141): a safe cast renders
// TRY_CAST through the Spark 2 cast_sql override, which in turn hands the prefix to the base.
func sparkTryCastSQL(g *Generator, e expressions.Expression) string {
	if truthy(e.Arg("safe")) {
		return spark2CastSQLWithPrefix(g, e, "TRY_")
	}
	return spark2CastSQL(g, e)
}

// sparkBracketSQL ports bracket_sql (generators/spark.py:152-157): a safe bracket renders back
// as TRY_ELEMENT_AT, everything else defers to the Spark 2 override.
func sparkBracketSQL(g *Generator, e expressions.Expression) string {
	if truthy(e.Arg("safe")) {
		var key any
		if index := g.bracketOffsetExpression(e, 1); index != nil {
			key = index
		}
		return g.funcCall("TRY_ELEMENT_AT", []any{e.This(), key}, "(", ")", true)
	}
	return spark2BracketSQL(g, e)
}

// sparkComputedColumnConstraintSQL ports computedcolumnconstraint_sql
// (generators/spark.py:159-160).
func sparkComputedColumnConstraintSQL(g *Generator, e expressions.Expression) string {
	return "GENERATED ALWAYS AS (" + g.sqlKey(e, "this") + ")"
}

// sparkPlaceholderSQL ports placeholder_sql (generators/spark.py:174-178): a widget parameter
// keeps its curly braces.
func sparkPlaceholderSQL(g *Generator, e expressions.Expression) string {
	if !truthy(e.Arg("widget")) {
		return g.placeholderSQL(e)
	}
	return "{" + e.Name() + "}"
}

// sparkReadParquetSQL ports readparquet_sql (generators/spark.py:180-186).
func sparkReadParquetSQL(g *Generator, e expressions.Expression) string {
	if len(e.Expressions()) != 1 {
		g.unsupported("READ_PARQUET with multiple arguments is not supported")
		return ""
	}
	return "parquet.`" + e.Expressions()[0].Name() + "`"
}

func sparkISO8601Cast(name string) func(*Generator, expressions.Expression) string {
	return func(g *Generator, e expressions.Expression) string {
		return "CAST(" + g.sqlKey(e, "this") + " AS " + name + ")"
	}
}

// sparkMinBySQL drops MIN_BY's optional count argument, which Spark does not accept.
func sparkMinBySQL(g *Generator, e expressions.Expression) string {
	return g.funcCall("MIN_BY", []any{e.This(), e.Arg("expression")}, "(", ")", true)
}

func sparkToArraySQL(g *Generator, e expressions.Expression) string {
	if this := asExpression(e.This()); this != nil && this.Kind() == expressions.KindArray {
		return g.gen(this)
	}
	value := g.sqlKey(e, "this")
	return "IF(" + value + " IS NULL, NULL, ARRAY(" + value + "))"
}

func sparkIntervalOpSQL(op string) func(*Generator, expressions.Expression) string {
	return func(g *Generator, e expressions.Expression) string {
		count := asExpression(e.Arg("expression"))
		unit := asExpression(e.Arg("unit"))
		unitName := "DAY"
		if unit != nil {
			unitName = strings.ToUpper(unit.Name())
		}
		value := ""
		if count != nil {
			if count.IsString() {
				value = count.Name()
			} else {
				value = g.gen(count)
			}
		}
		return g.sqlKey(e, "this") + " " + op + " INTERVAL '" + value + "' " + unitName
	}
}

// sparkIfBlockSQL ports ifblock_sql (generators/spark.py:189-207): the temp-table guard
// IF OBJECT_ID(...) IS NOT NULL BEGIN DROP TABLE ... END becomes DROP TABLE IF EXISTS.
func sparkIfBlockSQL(g *Generator, e expressions.Expression) string {
	condition := asExpression(e.Arg("this"))
	trueBlock := asExpression(e.Arg("true"))

	var conditionExpr expressions.Expression
	if condition != nil && condition.Kind() == expressions.KindNot {
		if inner := asExpression(condition.This()); inner != nil && inner.Kind() == expressions.KindIs {
			if asExpression(inner.Arg("expression")) != nil && asExpression(inner.Arg("expression")).Kind() == expressions.KindNull {
				conditionExpr = asExpression(inner.This())
			}
		}
	}

	if conditionExpr != nil && conditionExpr.Kind() == expressions.KindAnonymous && strings.EqualFold(conditionExpr.Text("this"), "OBJECT_ID") {
		var objectType expressions.Expression
		if args := conditionExpr.Expressions(); len(args) > 1 {
			objectType = args[1]
		}
		if objectType == nil || strings.EqualFold(objectType.Name(), "U") {
			if trueBlock != nil && trueBlock.Kind() == expressions.KindBlock {
				if block := trueBlock.Expressions(); len(block) > 0 && block[0].Kind() == expressions.KindDrop {
					drop := block[0]
					drop.Set("exists", true)
					return g.gen(drop)
				}
			}
		}
	}
	return g.ifBlockSQL(e)
}
