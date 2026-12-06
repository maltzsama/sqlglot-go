package generator

import (
	"strings"

	"github.com/maltzsama/sqlglot-go/expressions"
)

// dispatch is declared with an empty-map var initializer (rather than left nil and only
// ever assigned inside init()) so it's guaranteed to be a valid, non-nil map as soon as
// package-level var initialization completes and BEFORE any init() func runs (Go var
// initializers always precede init() funcs, regardless of file). That lets each statement-
// family part register its own entries from its own func init() via plain key assignment,
// safely, regardless of init() run order across files (plan's "seam" for parallel,
// disjoint-file family parts). Embedding the entries directly in this initializer instead
// (a map literal with (*Generator).negSQL etc. as values) is not viable: those methods
// transitively call sqlKey -> gen, which reads dispatch, and Go's package dependency
// analysis flags that as an initialization cycle - so the entries are populated by
// assignment in init() instead.
var dispatch = map[expressions.Kind]func(*Generator, expressions.Expression) string{}

func init() {
	dispatch[expressions.KindExpression] = (*Generator).expressionSQL
	dispatch[expressions.KindColumn] = (*Generator).columnSQL
	dispatch[expressions.KindLiteral] = (*Generator).literalSQL
	dispatch[expressions.KindIdentifier] = (*Generator).identifierSQL
	dispatch[expressions.KindStar] = (*Generator).starSQL
	dispatch[expressions.KindAlias] = (*Generator).aliasSQL
	dispatch[expressions.KindAliases] = (*Generator).aliasesSQL
	dispatch[expressions.KindDot] = (*Generator).dotSQL
	dispatch[expressions.KindNull] = (*Generator).nullSQL
	dispatch[expressions.KindBoolean] = (*Generator).booleanSQL
	dispatch[expressions.KindVar] = (*Generator).varSQL
	dispatch[expressions.KindParen] = (*Generator).parenSQL
	dispatch[expressions.KindNeg] = (*Generator).negSQL
	dispatch[expressions.KindPos] = (*Generator).posSQL
	dispatch[expressions.KindNot] = (*Generator).notSQL
	dispatch[expressions.KindAdd] = (*Generator).addSQL
	dispatch[expressions.KindSub] = (*Generator).subSQL
	dispatch[expressions.KindMul] = (*Generator).mulSQL
	dispatch[expressions.KindDiv] = (*Generator).divSQL
	dispatch[expressions.KindMod] = (*Generator).modSQL
	dispatch[expressions.KindEQ] = (*Generator).eqSQL
	dispatch[expressions.KindNEQ] = (*Generator).neqSQL
	dispatch[expressions.KindNullSafeEQ] = (*Generator).nullSafeEQSQL
	dispatch[expressions.KindSafeDivide] = (*Generator).safeDivideSQL
	dispatch[expressions.KindDecodeCase] = (*Generator).decodeCaseSQL
	dispatch[expressions.KindVarMap] = (*Generator).varMapSQL
	dispatch[expressions.KindGT] = (*Generator).gtSQL
	dispatch[expressions.KindGTE] = (*Generator).gteSQL
	dispatch[expressions.KindLT] = (*Generator).ltSQL
	dispatch[expressions.KindLTE] = (*Generator).lteSQL
	dispatch[expressions.KindAnd] = (*Generator).andSQL
	dispatch[expressions.KindOr] = (*Generator).orSQL
	dispatch[expressions.KindBitwiseAnd] = (*Generator).bitwiseAndSQL
	dispatch[expressions.KindBitwiseOr] = (*Generator).bitwiseOrSQL
	dispatch[expressions.KindBitwiseXor] = (*Generator).bitwiseXorSQL
	dispatch[expressions.KindDPipe] = (*Generator).dpipeSQL
	dispatch[expressions.KindBetween] = (*Generator).betweenSQL
	dispatch[expressions.KindIs] = (*Generator).isSQL
	dispatch[expressions.KindLike] = (*Generator).likeSQL
	dispatch[expressions.KindILike] = (*Generator).ilikeSQL
	dispatch[expressions.KindNextValueFor] = (*Generator).nextValueForSQL
	dispatch[expressions.KindConvertTimezone] = (*Generator).convertTimezoneSQL
	dispatch[expressions.KindFromTimeZone] = (*Generator).fromTimeZoneSQL
	dispatch[expressions.KindConvert] = (*Generator).convertSQL
	dispatch[expressions.KindToNumber] = (*Generator).toNumberSQL
	dispatch[expressions.KindSpace] = (*Generator).spaceSQL
	dispatch[expressions.KindAnyValue] = (*Generator).anyValueSQL
	dispatch[expressions.KindJSONStripNulls] = func(g *Generator, e expressions.Expression) string {
		return g.funcCall("JSON_STRIP_NULLS", g.fallbackArgs(e), "(", ")", true)
	}
	dispatch[expressions.KindStarMap] = (*Generator).starMapSQL
	dispatch[expressions.KindTimestampTrunc] = func(g *Generator, e expressions.Expression) string {
		unit := asExpression(e.Arg("unit"))
		if unit != nil && (unit.Kind() == expressions.KindLiteral || unit.Kind() == expressions.KindVar || unit.Kind() == expressions.KindColumn) {
			unit = expressions.Var(expressions.Args{"this": strings.ToUpper(unit.Name())})
		}
		return g.funcCall("TIMESTAMP_TRUNC", []any{e.This(), unit, e.Arg("zone")}, "(", ")", true)
	}
	dispatch[expressions.KindFromISO8601Date] = fromISO8601Cast(expressions.DTypeDate)
	dispatch[expressions.KindFromISO8601Timestamp] = fromISO8601Cast(expressions.DTypeTimestampTz)
	dispatch[expressions.KindFromISO8601TimestampNanos] = fromISO8601Cast(expressions.DTypeTimestampTz)
	dispatch[expressions.KindForClause] = (*Generator).forClauseSQL
	dispatch[expressions.KindUnixSeconds] = (*Generator).unixSecondsSQL
	dispatch[expressions.KindTsOrDsToTimestamp] = (*Generator).tsOrDsToTimestampSQL
	dispatch[expressions.KindQueryOption] = (*Generator).queryOptionSQL
	dispatch[expressions.KindNvl2] = (*Generator).nvl2SQL
	dispatch[expressions.KindQueryBand] = (*Generator).queryBandSQL
	dispatch[expressions.KindTranslateCharacters] = (*Generator).translateCharactersSQL
	dispatch[expressions.KindFormatPhrase] = (*Generator).formatPhraseSQL
	dispatch[expressions.KindToChar] = (*Generator).toCharSQL
	dispatch[expressions.KindPrevValueFor] = (*Generator).prevValueForSQL
	dispatch[expressions.KindSimilarTo] = (*Generator).similarToSQL
	dispatch[expressions.KindEscape] = (*Generator).escapeSQL
	dispatch[expressions.KindIn] = (*Generator).inSQL
	dispatch[expressions.KindSelect] = (*Generator).selectSQL
	dispatch[expressions.KindFrom] = (*Generator).fromSQL
	dispatch[expressions.KindJoin] = (*Generator).joinSQL
	dispatch[expressions.KindTable] = (*Generator).tableSQL
	dispatch[expressions.KindTableColumn] = (*Generator).tableColumnSQL
	dispatch[expressions.KindTableAlias] = (*Generator).tableAliasSQL
	dispatch[expressions.KindWhere] = (*Generator).whereSQL
	dispatch[expressions.KindGroup] = (*Generator).groupSQL
	dispatch[expressions.KindOrder] = (*Generator).orderSQL
	dispatch[expressions.KindLimit] = (*Generator).limitSQL
	dispatch[expressions.KindOffset] = (*Generator).offsetSQL
	dispatch[expressions.KindHint] = (*Generator).hintSQL
	dispatch[expressions.KindJoinHint] = (*Generator).joinHintSQL
	dispatch[expressions.KindQueryTransform] = (*Generator).queryTransformSQL
	dispatch[expressions.KindStream] = func(g *Generator, e expressions.Expression) string {
		return "STREAM " + g.sqlKey(e, "this")
	}
	dispatch[expressions.KindEnviromentProperty] = (*Generator).enviromentPropertySQL
	dispatch[expressions.KindString] = (*Generator).stringSQL
	dispatch[expressions.KindBlock] = (*Generator).blockSQL
	dispatch[expressions.KindWhileBlock] = (*Generator).whileBlockSQL
	dispatch[expressions.KindEndStatement] = (*Generator).endStatementSQL
	dispatch[expressions.KindHeredoc] = (*Generator).heredocSQL
	dispatch[expressions.KindSemicolon] = (*Generator).semicolonSQL
	dispatch[expressions.KindPlaceholder] = (*Generator).placeholderSQL
	dispatch[expressions.KindTuple] = (*Generator).tupleSQL
	dispatch[expressions.KindWith] = (*Generator).withSQL
	dispatch[expressions.KindCTE] = (*Generator).cteSQL
	dispatch[expressions.KindRecursiveWithSearch] = (*Generator).recursiveWithSearchSQL
	dispatch[expressions.KindUnion] = (*Generator).setOperationsSQL
	dispatch[expressions.KindExcept] = (*Generator).setOperationsSQL
	dispatch[expressions.KindIntersect] = (*Generator).setOperationsSQL
	dispatch[expressions.KindSubquery] = (*Generator).subquerySQL
	dispatch[expressions.KindHaving] = (*Generator).havingSQL
	dispatch[expressions.KindQualify] = (*Generator).qualifySQL
	dispatch[expressions.KindConnect] = (*Generator).connectSQL
	dispatch[expressions.KindPrior] = (*Generator).priorSQL
	dispatch[expressions.KindCube] = (*Generator).cubeSQL
	dispatch[expressions.KindRollup] = (*Generator).rollupSQL
	dispatch[expressions.KindGroupingSets] = (*Generator).groupingSetsSQL
	dispatch[expressions.KindOrdered] = (*Generator).orderedSQL
	dispatch[expressions.KindDistinct] = (*Generator).distinctSQL
	dispatch[expressions.KindWindow] = (*Generator).windowSQL
	dispatch[expressions.KindWindowSpec] = (*Generator).windowSpecSQL
	dispatch[expressions.KindFilter] = (*Generator).filterSQL
	dispatch[expressions.KindLimitOptions] = (*Generator).limitOptionsSQL
	dispatch[expressions.KindFetch] = (*Generator).fetchSQL
	dispatch[expressions.KindCase] = (*Generator).caseSQL
	dispatch[expressions.KindIf] = (*Generator).ifSQL
	dispatch[expressions.KindExists] = (*Generator).existsSQL
	dispatch[expressions.KindAny] = (*Generator).anySQL
	dispatch[expressions.KindAll] = (*Generator).allSQL
	dispatch[expressions.KindNullSafeNEQ] = (*Generator).nullSafeNEQSQL
	dispatch[expressions.KindAnonymous] = (*Generator).anonymousSQL
	dispatch[expressions.KindLog] = (*Generator).logSQL
	dispatch[expressions.KindDateFromUnixDate] = (*Generator).dateFromUnixDateSQL
	dispatch[expressions.KindInsert] = (*Generator).insertSQL
	dispatch[expressions.KindUpdate] = (*Generator).updateSQL
	dispatch[expressions.KindDelete] = (*Generator).deleteSQL
	dispatch[expressions.KindMerge] = (*Generator).mergeSQL
	dispatch[expressions.KindWhen] = (*Generator).whenSQL
	dispatch[expressions.KindWhens] = (*Generator).whensSQL
	dispatch[expressions.KindOnConflict] = (*Generator).onConflictSQL
	dispatch[expressions.KindReturning] = (*Generator).returningSQL
	dispatch[expressions.KindCreate] = (*Generator).createSQL
	dispatch[expressions.KindSchema] = (*Generator).schemaSQL
	dispatch[expressions.KindCommand] = (*Generator).commandSQL
	dispatch[expressions.KindPivot] = (*Generator).pivotSQL
	dispatch[expressions.KindLateral] = (*Generator).lateralSQL
	dispatch[expressions.KindValues] = (*Generator).valuesSQL
	dispatch[expressions.KindColumnDef] = (*Generator).columnDefSQL
	dispatch[expressions.KindJSONArrayAgg] = (*Generator).jsonArrayAggSQL
	dispatch[expressions.KindOpenJSON] = (*Generator).openJSONSQL
	dispatch[expressions.KindOpenJSONColumnDef] = (*Generator).openJSONColumnDefSQL
	dispatch[expressions.KindPeriodForSystemTimeConstraint] = (*Generator).periodForSystemTimeConstraintSQL
	dispatch[expressions.KindWithSystemVersioningProperty] = (*Generator).withSystemVersioningPropertySQL
	dispatch[expressions.KindDataDeletionProperty] = (*Generator).dataDeletionPropertySQL
	dispatch[expressions.KindSequenceProperties] = (*Generator).sequencePropertiesSQL
	dispatch[expressions.KindDataType] = (*Generator).dataTypeSQL
	dispatch[expressions.KindDataTypeParam] = (*Generator).dataTypeParamSQL
	dispatch[expressions.KindCast] = (*Generator).castSQL
	// generator.py:4144-4145 strtotime_sql: the base form passes only this and format.
	dispatch[expressions.KindStrToTime] = func(g *Generator, e expressions.Expression) string {
		return g.funcCall("STR_TO_TIME", []any{e.This(), e.Arg("format")}, "(", ")", true)
	}
	dispatch[expressions.KindConcatWs] = (*Generator).concatWsSQL
	dispatch[expressions.KindTryCast] = (*Generator).tryCastSQL
	dispatch[expressions.KindExtract] = (*Generator).extractSQL
	dispatch[expressions.KindTrim] = (*Generator).trimSQL
	dispatch[expressions.KindIntDiv] = (*Generator).intDivSQL
	dispatch[expressions.KindPad] = (*Generator).padSQL
	dispatch[expressions.KindCeil] = (*Generator).ceilFloorSQL
	dispatch[expressions.KindFloor] = (*Generator).ceilFloorSQL
	dispatch[expressions.KindUnnest] = (*Generator).unnestSQL
	dispatch[expressions.KindBracket] = (*Generator).bracketSQL
	dispatch[expressions.KindLock] = (*Generator).lockSQL
	dispatch[expressions.KindPreWhere] = (*Generator).preWhereSQL
	dispatch[expressions.KindCluster] = (*Generator).clusterSQL
	dispatch[expressions.KindDistribute] = (*Generator).distributeSQL
	dispatch[expressions.KindSort] = (*Generator).sortSQL
	dispatch[expressions.KindWithinGroup] = (*Generator).withinGroupSQL
	dispatch[expressions.KindIgnoreNulls] = (*Generator).ignoreNullsSQL
	// alterdiststyle_sql / altersortkey_sql (generator.py:4296-4307).
	dispatch[expressions.KindAlterDistStyle] = func(g *Generator, e expressions.Expression) string {
		this := g.sqlKey(e, "this")
		if t := asExpression(e.Arg("this")); t == nil || t.Kind() != expressions.KindVar {
			this = "KEY DISTKEY " + this
		}
		return "ALTER DISTSTYLE " + this
	}
	dispatch[expressions.KindAlterSortKey] = func(g *Generator, e expressions.Expression) string {
		compound := ""
		if truthy(e.Arg("compound")) {
			compound = " COMPOUND"
		}
		this := g.sqlKey(e, "this")
		if this == "" {
			if exprs := g.expressions(exprsOptions{expression: e, flat: true}); exprs != "" {
				this = "(" + exprs + ")"
			}
		}
		return "ALTER" + compound + " SORTKEY " + this
	}
	// atindex_sql (generator.py:4046-4049).
	dispatch[expressions.KindAtIndex] = func(g *Generator, e expressions.Expression) string {
		return g.sqlKey(e, "this") + " AT " + g.sqlKey(e, "expression")
	}
	dispatch[expressions.KindRespectNulls] = (*Generator).respectNullsSQL
	dispatch[expressions.KindPivotAny] = func(g *Generator, e expressions.Expression) string {
		return "ANY" + g.sqlKey(e, "this")
	}
	dispatch[expressions.KindPivotAlias] = (*Generator).pivotAliasSQL
	dispatch[expressions.KindInterval] = (*Generator).intervalSQL
	dispatch[expressions.KindIntervalSpan] = func(g *Generator, e expressions.Expression) string {
		return g.sqlKey(e, "this") + " TO " + g.sqlKey(e, "expression")
	}
	dispatch[expressions.KindJSONCast] = (*Generator).jsonCastSQL
	dispatch[expressions.KindJSONTable] = (*Generator).jsonTableSQL
	dispatch[expressions.KindJSONColumnDef] = (*Generator).jsonColumnDefSQL
	dispatch[expressions.KindJSONSchema] = (*Generator).jsonSchemaSQL
	dispatch[expressions.KindFormatJson] = (*Generator).formatJSONSQL
	dispatch[expressions.KindArrayAgg] = (*Generator).arrayAggSQL
	dispatch[expressions.KindArraySize] = (*Generator).arraySizeSQL
	dispatch[expressions.KindArrayAny] = (*Generator).arrayAnySQL
	dispatch[expressions.KindInitcap] = (*Generator).initcapSQL
	dispatch[expressions.KindHex] = (*Generator).hexSQL
	dispatch[expressions.KindLowerHex] = (*Generator).lowerHexSQL
	dispatch[expressions.KindDateAdd] = (*Generator).dateAddSQL
	dispatch[expressions.KindTimeSlice] = (*Generator).timesliceSQL
	dispatch[expressions.KindRand] = (*Generator).randSQL
	dispatch[expressions.KindPartition] = (*Generator).partitionSQL
	dispatch[expressions.KindPragma] = (*Generator).pragmaSQL
	dispatch[expressions.KindParameter] = (*Generator).parameterSQL
	dispatch[expressions.KindRawString] = (*Generator).rawStringSQL
	dispatch[expressions.KindFileFormatProperty] = (*Generator).fileFormatPropertySQL
	// generator.py:271 exp.ToMap -> `MAP {this}`.
	dispatch[expressions.KindToMap] = func(g *Generator, e expressions.Expression) string {
		return "MAP " + g.sqlKey(e, "this")
	}
	// generator.py:4821 kwarg_sql: the `k => v` named argument (base LAMBDAS FARROW entry).
	dispatch[expressions.KindKwarg] = func(g *Generator, e expressions.Expression) string {
		return g.binary(e, "=>")
	}
	// generator.py:5937-5957 encodeproperty_sql / includeproperty_sql (RisingWave options).
	dispatch[expressions.KindEncodeProperty] = (*Generator).encodePropertySQL
	dispatch[expressions.KindIncludeProperty] = (*Generator).includePropertySQL
	dispatch[expressions.KindAtTimeZone] = (*Generator).atTimeZoneSQL
	dispatch[expressions.KindPseudoType] = (*Generator).pseudoTypeSQL
	dispatch[expressions.KindObjectIdentifier] = (*Generator).objectIdentifierSQL
}
