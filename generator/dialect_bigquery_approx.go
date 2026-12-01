package generator

import (
	"math/big"
	"strconv"

	"github.com/maltzsama/sqlglot-go/expressions"
)

// bigQueryApproxQuantileSQL ports BigQuery's approxquantile_sql (generators/bigquery.py:830-855).
// The k/n quantile is rendered as APPROX_QUANTILES(x, n)[k] (0.5 -> APPROX_QUANTILES(x, 2)[1]).
// A window-function argument, a non-literal quantile or a weight is unsupported and keeps the
// function fallback.
func bigQueryApproxQuantileSQL(g *Generator, e expressions.Expression) string {
	// Walk up to the aggregate, window or select that owns the call (bigquery.py:832-834).
	node := e
	for node.Parent() != nil && !bigQueryApproxOwner(node.Parent()) {
		node = node.Parent()
	}
	if parent := node.Parent(); parent != nil && parent.Kind() == expressions.KindWindow &&
		asExpression(parent.Arg("this")) == node {
		g.unsupported("APPROX_QUANTILES does not support window functions")
		return g.functionFallbackSQL(e)
	}

	// Python compares Decimal(quantile.to_py()): the literal goes through a float, so only a value
	// that is exact in binary with at most 5 decimal places qualifies (bigquery.py:843-853).
	quantile := asExpression(e.Arg("quantile"))
	weight := asExpression(e.Arg("weight"))
	var value *big.Rat
	// Only a bare numeric literal qualifies: `-0.5` is a Neg node, which upstream's is_number rejects.
	if quantile != nil && quantile.Kind() == expressions.KindLiteral && quantile.IsNumber() {
		if f, err := strconv.ParseFloat(quantile.Text("this"), 64); err == nil {
			value = new(big.Rat).SetFloat64(f)
		}
	}
	ok := value != nil && value.Sign() >= 0 && value.Cmp(big.NewRat(1, 1)) <= 0
	if ok {
		scaled := new(big.Rat).Mul(value, big.NewRat(100000, 1))
		ok = scaled.IsInt()
	}
	if weight != nil {
		w, err := strconv.ParseFloat(weight.Text("this"), 64)
		ok = ok && weight.Kind() == expressions.KindLiteral && weight.IsNumber() && err == nil && w == 1
	}
	if !ok {
		g.unsupported("APPROX_QUANTILE needs a literal quantile and no weight")
		return g.functionFallbackSQL(e)
	}

	quantiles := expressions.Anonymous(expressions.Args{
		"this":        "APPROX_QUANTILES",
		"expressions": []expressions.Expression{e.This(), expressions.LiteralNumber(value.Denom().String())},
	})
	bracket := expressions.New(expressions.KindBracket, expressions.Args{
		"this":        quantiles,
		"expressions": []expressions.Expression{expressions.LiteralNumber(value.Num().String())},
	})
	return g.gen(bracket)
}

// bigQueryApproxOwner reports the nodes that end the upward walk: Window, AggFunc or Select.
func bigQueryApproxOwner(n expressions.Expression) bool {
	return n.Kind() == expressions.KindWindow || n.Kind() == expressions.KindSelect || n.Is(expressions.TraitAggFunc)
}

func init() {
	registerDialectDispatch("bigquery", map[expressions.Kind]func(*Generator, expressions.Expression) string{
		expressions.KindApproxQuantile: bigQueryApproxQuantileSQL,
	})
}
