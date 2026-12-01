package generator

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/maltzsama/sqlglot-go/expressions"
)

// bigQueryEscapeSQL ports BigQuery's escape_sql (generators/bigquery.py:956-985). BigQuery's LIKE
// has no ESCAPE clause and always escapes with a backslash, so a single-character ESCAPE over a
// literal pattern is rewritten into backslash escapes. UPPER/LOWER around the pattern cannot
// change a caseless escape character, so those patterns are rewritten as well. Any other shape
// keeps the generic ESCAPE rendering.
func bigQueryEscapeSQL(g *Generator, e expressions.Expression) string {
	like := asExpression(e.This()).Copy()
	charExpr := asExpression(e.Arg("expression"))
	char := ""
	if charExpr != nil {
		char = charExpr.Name()
	}
	pattern := asExpression(like.Arg("expression"))
	if pattern != nil && (pattern.Kind() == expressions.KindUpper || pattern.Kind() == expressions.KindLower) &&
		strings.ToUpper(char) == strings.ToLower(char) {
		pattern = asExpression(pattern.This())
	}
	escaped := regexp.QuoteMeta(char)
	shapeRE := regexp.MustCompile("^(?:[^" + escaped + "]|" + escaped + "[%_" + escaped + "])*$")
	if like.Kind() != expressions.KindLike || charExpr == nil || !charExpr.IsString() ||
		utf8.RuneCountInString(char) != 1 || pattern == nil || !pattern.IsString() ||
		!shapeRE.MatchString(pattern.Name()) {
		return g.escapeSQL(e)
	}

	// Escaped %, _ and backslash, and unescaped backslash, get a backslash (bigquery.py:974-980).
	escapeRE := regexp.MustCompile(escaped + "[%_" + escaped + "]|\\\\")
	rewritten := escapeRE.ReplaceAllStringFunc(pattern.Name(), func(match string) string {
		last, _ := utf8.DecodeLastRuneInString(match)
		if strings.ContainsRune("%_\\", last) {
			return "\\" + string(last)
		}
		return string(last)
	})
	pattern.Set("this", rewritten)
	return g.gen(like)
}

func init() {
	registerDialectDispatch("bigquery", map[expressions.Kind]func(*Generator, expressions.Expression) string{
		expressions.KindEscape: bigQueryEscapeSQL,
	})
}
