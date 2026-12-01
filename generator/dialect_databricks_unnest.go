package generator

import (
	"fmt"

	"github.com/maltzsama/sqlglot-go/expressions"
)

// databricksUnnestSQL ports DatabricksGenerator.unnest_sql (generators/databricks.py:99-143).
// Databricks renders UNNEST through the EXPLODE / POSEXPLODE / INLINE table functions instead of
// the Hive LATERAL VIEW rewrite: an ordinal becomes a POSEXPLODE subquery that drops `pos`, and
// a relation inside a JOIN is wrapped in LATERAL.
func databricksUnnestSQL(g *Generator, e expressions.Expression) string {
	alias := asExpression(e.Arg("alias"))
	offset := e.Arg("offset")
	exprs := e.Expressions()
	multiple := len(exprs) > 1

	var this expressions.Expression
	if multiple {
		this = expressions.New(expressions.KindArraysZip, expressions.Args{"expressions": exprs})
	} else {
		this = exprs[0]
	}
	// generators/databricks.py:104-105 turns an ExplodingGenerateSeries into a plain GenerateSeries.
	// Here that is the exploding flag on GenerateSeries, cleared so sequence_sql does not wrap it again.
	if this.Kind() == expressions.KindGenerateSeries && truthy(this.Arg("exploding")) {
		this = this.Copy()
		this.Set("exploding", nil)
	}

	var table expressions.Expression
	if truthy(offset) {
		offsetID, ok := offset.(expressions.Expression)
		if !ok || offsetID == nil || offsetID.Kind() != expressions.KindIdentifier {
			offsetID = expressions.ToIdentifier("ordinality")
		}
		position := expressions.Column(expressions.Args{"this": expressions.ToIdentifier("pos")})
		if ob := e.Arg("offset_base"); ob == nil || fmt.Sprint(ob) != "0" {
			position = expressions.Add(expressions.Args{
				"this":       expressions.Cast(expressions.Args{"this": position, "to": expressions.DTypeBigInt.IntoExpr(nil)}),
				"expression": expressions.LiteralNumber(1),
			})
		}

		var first expressions.Expression
		if multiple {
			first = expressions.Column(expressions.Args{"this": expressions.Star(nil), "table": expressions.ToIdentifier("col")})
		} else {
			first = expressions.Star(expressions.Args{"except_": []expressions.Expression{expressions.Column(expressions.Args{"this": expressions.ToIdentifier("pos")})}})
		}
		sel := expressions.Select(expressions.Args{
			"expressions": []expressions.Expression{first, expressions.AliasNode(expressions.Args{"this": position, "alias": offsetID})},
			"from_": expressions.From(expressions.Args{"this": expressions.Table(expressions.Args{
				"this": expressions.New(expressions.KindPosexplode, expressions.Args{"this": this}),
			})}),
		})
		table = sel.(*expressions.Node).Subquery("", false)

		if alias != nil && len(listFromValue(alias.Arg("columns"))) > 0 {
			cols := listFromValue(alias.Arg("columns"))
			alias.Set("columns", append(cols, offsetID))
		}
	} else {
		var udtf expressions.Expression
		if multiple {
			udtf = expressions.Anonymous(expressions.Args{"this": "INLINE", "expressions": []expressions.Expression{this}})
		} else {
			udtf = expressions.Explode(expressions.Args{"this": this})
		}
		table = expressions.Table(expressions.Args{"this": udtf})
	}

	if alias != nil {
		if len(listFromValue(alias.Arg("columns"))) > 0 && alias.Arg("this") == nil {
			alias.Set("this", expressions.ToIdentifier(g.nextNameSQL()))
		}
		table.Set("alias", alias)
	}

	if parent := e.Parent(); parent != nil && parent.Kind() == expressions.KindJoin {
		table = expressions.Lateral(expressions.Args{"this": table})
	}
	return g.gen(table)
}

// databricksLateralSQL ports DatabricksGenerator.lateral_sql (generators/databricks.py:145-149):
// the Lateral's alias moves onto an UNNEST it wraps before the base rendering.
func databricksLateralSQL(g *Generator, e expressions.Expression) string {
	if this := asExpression(e.This()); this != nil && this.Kind() == expressions.KindUnnest {
		this.Set("alias", e.Arg("alias"))
		e.Set("alias", nil)
	}
	return g.lateralSQL(e)
}
