package parser

import (
	"testing"

	"github.com/maltzsama/sqlglot-go/dialects"
)

// A parse error raised inside a WITH construct unwinds through Parse's recover
// (parser.go:401-413), so the stmtAfterCTE restore in parseStatementAfterCTE must be
// deferred: without it the flag would leak past the panic and mis-dispatch the TABLE value
// constructor in a later statement or a reused Parser.
func TestParseStatementAfterCTERestoresFlagOnParseError(t *testing.T) {
	for _, sql := range []string{
		"WITH t AS (SELECT * FROM)",          // error inside the CTE body
		"WITH t AS (SELECT 1) SELECT * FROM", // error inside the statement after the CTE list
	} {
		d := dialects.Trino()
		rawTokens, err := d.NewTokenizer().Tokenize(sql)
		if err != nil {
			t.Fatalf("Tokenize(%q): %v", sql, err)
		}
		p := New(d)
		if _, err := p.Parse(rawTokens, sql); err == nil {
			t.Fatalf("Parse(%q): want an error", sql)
		}
		if p.stmtAfterCTE {
			t.Fatalf("Parse(%q): stmtAfterCTE left set after the parse error", sql)
		}
	}
}
