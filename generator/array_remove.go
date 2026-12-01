package generator

import (
	"github.com/maltzsama/sqlglot-go/expressions"
)

// removeFromArrayUsingFilter ports remove_from_array_using_filter (dialects/dialect.py:2331-2375).
// ARRAY_REMOVE(a, x) becomes ARRAY_FILTER(a, _u -> keep(_u, x)). keep defaults to the NULL-safe
// inequality `_u IS DISTINCT FROM x`. When the source propagates NULL removal values
// (null_propagation), a NULL target must return NULL instead of the filtered array: literal and
// numeric targets skip the guard, a non-literal target is guarded with `CASE WHEN x IS NULL THEN
// NULL ELSE ... END` when supportsNullableArrays is true, and otherwise the guard is dropped with
// an unsupported-feature warning.
func removeFromArrayUsingFilter(
	g *Generator,
	e expressions.Expression,
	keep func(lambdaID expressions.Expression, removal expressions.Expression) expressions.Expression,
	supportsNullableArrays bool,
) string {
	removal := asExpression(e.Arg("expression"))
	lambdaName := duckDBCollisionFreeName("_u", removal)
	lambdaID := expressions.ToIdentifier(lambdaName)
	if removal != nil && (removal.Is(expressions.TraitPredicate) || removal.Is(expressions.TraitConnector) || removal.Kind() == expressions.KindNot) {
		removal = expressions.Paren(expressions.Args{"this": removal})
	}
	var cond expressions.Expression
	if keep != nil {
		cond = keep(lambdaID, removal)
	} else {
		cond = expressions.NullSafeNEQ(expressions.Args{"this": lambdaID, "expression": removal})
	}
	filter := expressions.ArrayFilter(expressions.Args{
		"this":       e.This(),
		"expression": expressions.Lambda(expressions.Args{"this": cond, "expressions": []expressions.Expression{lambdaID}}),
	})
	// The filter is rendered only on the path that returns it, so a NULL-guarded call renders its
	// subtree once (rendering it eagerly here doubled the work at each nested ARRAY_REMOVE).
	filterSQL := func() string { return g.gen(filter) }
	if !truthy(e.Arg("null_propagation")) {
		return filterSQL()
	}
	operand := duckDBUnnestOperand(removal)
	if operand != nil {
		switch operand.Kind() {
		case expressions.KindLiteral, expressions.KindBoolean, expressions.KindArray:
			return filterSQL()
		}
		for operand != nil && operand.Kind() == expressions.KindNeg {
			operand = duckDBUnnestOperand(asExpression(operand.This()))
		}
		if operand != nil && operand.IsNumber() {
			return filterSQL()
		}
	}
	if supportsNullableArrays {
		return g.gen(expressions.If(expressions.Args{
			"this":  expressions.Is(expressions.Args{"this": removal, "expression": expressions.Null()}),
			"true":  expressions.Null(),
			"false": filter,
		}))
	}
	g.unsupported("ClickHouse cannot return a NULL array when the ARRAY_REMOVE target is NULL")
	return filterSQL()
}
