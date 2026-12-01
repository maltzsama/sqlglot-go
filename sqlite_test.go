package sqlglot_test

import (
	"os/exec"
	"testing"

	sqlglot "github.com/maltzsama/sqlglot-go"
	sqlerrors "github.com/maltzsama/sqlglot-go/errors"
	"github.com/maltzsama/sqlglot-go/expressions"
	"github.com/maltzsama/sqlglot-go/generator"
)

// TestSQLiteCanonicalizations ports the function-form rewrites from
// tests/dialects/test_sqlite.py:107-222: the LIKE/GLOB function spellings become infix
// operators, MIN/MAX with several arguments are LEAST/GREATEST-style calls, JSON aggregates
// rename, and UNICODE stays put.
func TestSQLiteCanonicalizations(t *testing.T) {
	assertRoundTrip(t, "sqlite", "SELECT LIKE(y, x)", "SELECT x LIKE y")
	assertRoundTrip(t, "sqlite", "SELECT GLOB('*y*', 'xyz')", "SELECT 'xyz' GLOB '*y*'")
	assertRoundTrip(t, "sqlite", "SELECT LIKE('%y%', 'xyz', '')", "SELECT 'xyz' LIKE '%y%' ESCAPE ''")
	assertRoundTrip(t, "sqlite", "SELECT MIN(a, b) FROM t", "SELECT MIN(a, b) FROM t")
	assertRoundTrip(t, "sqlite", "SELECT MAX(a, b) FROM t", "SELECT MAX(a, b) FROM t")
	assertRoundTrip(t, "sqlite", "SELECT JSON_GROUP_ARRAY(name) FROM t", "SELECT JSON_GROUP_ARRAY(name) FROM t")
	assertRoundTrip(t, "sqlite", "SELECT JSON_GROUP_OBJECT(name, value) FROM t", "SELECT JSON_GROUP_OBJECT(name, value) FROM t")
	assertRoundTrip(t, "sqlite", "SELECT UNICODE(x)", "SELECT UNICODE(x)")
	assertRoundTrip(t, "sqlite", "SELECT JULIANDAY('now') - JULIANDAY('1776-07-04')", "SELECT JULIANDAY('now') - JULIANDAY('1776-07-04')")
	// DIVERGENCE (DEVIATIONS §1.28): SQLite reads 0x.. as an integer, not a BLOB.
	assertRoundTrip(t, "sqlite", "SELECT 0XCC", "SELECT 204")
	assertRoundTrip(t, "sqlite", "SELECT a FROM t1 WHERE a NOT NULL AND a NOT NULL ORDER BY a",
		"SELECT a FROM t1 WHERE NOT a IS NULL AND NOT a IS NULL ORDER BY a")
	assertRoundTrip(t, "sqlite", "SELECT * FROM t1, t2", "SELECT * FROM t1 CROSS JOIN t2")
	assertRoundTrip(t, "sqlite", "ALTER TABLE t RENAME a TO b", "ALTER TABLE t RENAME COLUMN a TO b")
}

// TestSQLitePragmaQuotedNames ports the quoted PRAGMA tests from test_sqlite.py.
func TestSQLitePragmaQuotedNames(t *testing.T) {
	for _, tc := range []struct {
		source string
		want   string
	}{
		{`PRAGMA "a b"`, `PRAGMA "a b"`},
		{`PRAGMA "a.b"`, `PRAGMA "a.b"`},
		{`PRAGMA "select"`, `PRAGMA "select"`},
		{`PRAGMA "a""b"`, `PRAGMA "a""b"`},
		{`PRAGMA [a b]`, `PRAGMA "a b"`},
		{"PRAGMA `a b`", `PRAGMA "a b"`},
		{`PRAGMA 'a b'`, `PRAGMA "a b"`},
		{`PRAGMA "x; SELECT 123"`, `PRAGMA "x; SELECT 123"`},
		{`PRAGMA "x--comment"`, `PRAGMA "x--comment"`},
		{`PRAGMA main."table_info"(items)`, `PRAGMA main."table_info" = items`},
		{`PRAGMA "aux db".table_info(items)`, `PRAGMA "aux db".table_info = items`},
		{`PRAGMA "aux.db".table_info(items)`, `PRAGMA "aux.db".table_info = items`},
		{`PRAGMA "aux""db".table_info(items)`, `PRAGMA "aux""db".table_info = items`},
		{`PRAGMA [aux db].table_info(items)`, `PRAGMA "aux db".table_info = items`},
		{"PRAGMA `aux db`.table_info(items)", `PRAGMA "aux db".table_info = items`},
		{`PRAGMA 'aux db'.table_info(items)`, `PRAGMA "aux db".table_info = items`},
		{`PRAGMA "aux db".table_info = 'items'`, `PRAGMA "aux db".table_info = 'items'`},
	} {
		t.Run(tc.source, func(t *testing.T) {
			assertRoundTrip(t, "sqlite", tc.source, tc.want)
		})
	}
}

// TestSQLiteUpdateOr ports test_update_or from tests/dialects/test_sqlite.py.
func TestSQLiteUpdateOr(t *testing.T) {
	for _, action := range []string{"ABORT", "FAIL", "IGNORE", "REPLACE", "ROLLBACK"} {
		t.Run(action, func(t *testing.T) {
			sql := "UPDATE OR " + action + " t SET b = 'x' WHERE id = 1"
			assertRoundTrip(t, "sqlite", sql, sql)
			update, err := sqlglot.ParseOne(sql, "sqlite")
			if err != nil {
				t.Fatal(err)
			}
			if update.Kind() != expressions.KindUpdate || update.Arg("alternative") != action {
				t.Fatalf("unexpected update AST: %s", update.ToS())
			}
		})
	}
	assertRoundTrip(t, "sqlite", "update or ignore t set b = 'x'", "UPDATE OR IGNORE t SET b = 'x'")
	assertRoundTrip(t, "", "UPDATE OR IGNORE t SET b = 'x'", "UPDATE OR IGNORE t SET b = 'x'")
	if _, err := sqlglot.ParseOne("UPDATE OR t SET b = 'x'", "sqlite"); err == nil {
		t.Fatal("expected an error for a missing conflict algorithm")
	}
	update, err := sqlglot.ParseOne("UPDATE OR IGNORE t SET b = 'x'", "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	for _, dialect := range []string{"postgres", "teradata"} {
		t.Run(dialect, func(t *testing.T) {
			level := sqlerrors.RAISE
			if _, err := sqlglot.Generate(update, dialect, generator.Options{UnsupportedLevel: &level}); err == nil {
				t.Fatal("expected unsupported UPDATE OR error")
			}
		})
	}
}

// TestSQLiteUnaryPlus ports test_unary_plus from tests/dialects/test_sqlite.py.
func TestSQLiteUnaryPlus(t *testing.T) {
	for _, sql := range []string{
		"SELECT +x FROM t",
		"SELECT +t.x FROM t",
		"SELECT +(x + 1) FROM t",
		"SELECT ++x, +-x, -+x FROM t",
		"SELECT +x COLLATE NOCASE FROM t",
		"SELECT 5 IS +TRUE, 5 IS NOT +TRUE, 0 IS +FALSE",
	} {
		t.Run(sql, func(t *testing.T) { assertRoundTrip(t, "sqlite", sql, sql) })
	}
}

// TestSQLiteIsPredicate ports the null-safe comparison and precedence tests.
func TestSQLiteIsPredicate(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want string
	}{
		{"SELECT 2 IS ((FALSE))", "SELECT 2 IS FALSE"},
		{"SELECT 2 IS NOT ((NULL))", "SELECT NOT 2 IS NULL"},
		{"SELECT NULL IS NULL < FALSE", "SELECT NULL IS (NULL < FALSE)"},
		{"SELECT FALSE IS DISTINCT FROM NULL = NULL", "SELECT (FALSE IS NOT NULL) = NULL"},
		{"SELECT FALSE IS DISTINCT FROM TRUE IS DISTINCT FROM FALSE", "SELECT (FALSE IS NOT TRUE) IS NOT FALSE"},
		{"SELECT a IS b, a IS NOT b FROM t", "SELECT a IS b, a IS NOT b FROM t"},
	} {
		t.Run(tc.sql, func(t *testing.T) { assertRoundTrip(t, "sqlite", tc.sql, tc.want) })
	}
	expr, err := sqlglot.ParseOne("SELECT a IS b, a IS NOT b FROM t", "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	if expr.Expressions()[0].Kind() != expressions.KindNullSafeEQ || expr.Expressions()[1].Kind() != expressions.KindNullSafeNEQ {
		t.Fatalf("expected null-safe comparison nodes: %s", expr.ToS())
	}
	for _, dialect := range []string{"postgres", "duckdb"} {
		t.Run(dialect, func(t *testing.T) {
			got, err := sqlglot.Generate(expr, dialect, generator.Options{})
			if err != nil {
				t.Fatal(err)
			}
			want := "SELECT a IS NOT DISTINCT FROM b, a IS DISTINCT FROM b FROM t"
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestSQLiteReviewRegressions(t *testing.T) {
	for _, tc := range []struct {
		name, sql, read, write, want string
	}{
		{"positive boolean", "SELECT +TRUE", "sqlite", "postgres", "SELECT TRUE"},
		{"null safe before in", "SELECT a IS b IN (FALSE) FROM t", "sqlite", "postgres", "SELECT (a IS NOT DISTINCT FROM b) IN (FALSE) FROM t"},
		{"regexp nested right", "SELECT 1 = REGEXP_LIKE(a, b)", "", "sqlite", "SELECT 1 = (a REGEXP b)"},
		{"regexp top level", "SELECT REGEXP_LIKE(a, b)", "", "sqlite", "SELECT a REGEXP b"},
		{"dynamic date", "SELECT DATE_SUB(d, n, DAY)", "", "sqlite", "SELECT DATE(d, (-n) || ' DAY')"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, err := sqlglot.ParseOne(tc.sql, tc.read)
			if err != nil {
				t.Fatal(err)
			}
			got, err := sqlglot.Generate(e, tc.write, generator.Options{})
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
	e, err := sqlglot.ParseOne("SELECT +1", "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	value := e.Expressions()[0]
	if !value.IsNumber() {
		t.Fatal("positive literal is not numeric")
	}
	if got := value.ToPy(); got != int64(1) {
		t.Errorf("ToPy() = %v, want 1", got)
	}
	flagged, err := sqlglot.ParseOne("SELECT REGEXP_LIKE(a, b, 'i')", "")
	if err != nil {
		t.Fatal(err)
	}
	level := sqlerrors.RAISE
	if _, err := sqlglot.Generate(flagged, "sqlite", generator.Options{UnsupportedLevel: &level}); err == nil {
		t.Fatal("expected unsupported error for REGEXP flag")
	}
}

func TestSQLiteReviewGeneratedSQLExecutes(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 with sqlite3 is required")
	}
	for _, tc := range []struct {
		name, sql string
	}{
		{"regexp precedence", "SELECT 1 = REGEXP_LIKE('a', 'a')"},
		{"dynamic date modifier", "SELECT DATE_SUB(d, n, DAY) FROM t"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, err := sqlglot.ParseOne(tc.sql, "")
			if err != nil {
				t.Fatal(err)
			}
			sql, err := sqlglot.Generate(e, "sqlite", generator.Options{})
			if err != nil {
				t.Fatal(err)
			}
			script := `import sqlite3, sys
c = sqlite3.connect(":memory:")
c.create_function("regexp", 2, lambda pattern, value: int(pattern == value))
c.execute("CREATE TABLE t(d TEXT, n INTEGER)")
c.execute("INSERT INTO t VALUES ('2024-01-10', 2)")
got = c.execute(sys.argv[1]).fetchone()[0]
expected = 1 if sys.argv[2] == "regexp precedence" else "2024-01-08"
assert got == expected, (got, expected, sys.argv[1])
`
			if output, err := exec.Command(python, "-c", script, sql, tc.name).CombinedOutput(); err != nil {
				t.Fatalf("SQLite execution failed: %v\n%s", err, output)
			}
		})
	}
}

func TestSQLiteRemainingIdentity(t *testing.T) {
	for _, tc := range []struct{ sql, want string }{
		{"SELECT 1_000, .5_5", "SELECT 1000, 0.55"},
		{"REINDEX schma.idx", "REINDEX schma.idx"},
		{"END TRANSACTION", "COMMIT"},
		{"BEGIN; END", "BEGIN TRANSACTION; COMMIT"},
		{"INSERT INTO foo AS f (x, y) VALUES (1, 2)", "INSERT INTO foo AS f (x, y) VALUES (1, 2)"},
		{"SELECT IF(a, b, c, d, e)", "SELECT CASE WHEN a THEN b WHEN c THEN d ELSE e END"},
		{`SELECT "IIF"(0, 1, 1, 2)`, "SELECT CASE WHEN 0 THEN 1 WHEN 1 THEN 2 END"},
		{"SELECT GROUP_CONCAT(DISTINCT x ORDER BY y DESC)", "SELECT GROUP_CONCAT(DISTINCT x ORDER BY y DESC)"},
		{"SELECT NULL IS NOT NULL IN (0, 1)", "SELECT (NOT NULL IS NULL) IN (0, 1)"},
		{"SELECT NULL IS NULL BETWEEN 0 AND 0", "SELECT (NULL IS NULL) BETWEEN 0 AND 0"},
		{"SELECT x FROM t LIMIT -1", "SELECT x FROM t"},
		{"SELECT x FROM t LIMIT 5, -2", "SELECT x FROM t LIMIT -1 OFFSET 5"},
		{"SELECT x FROM t LIMIT 0", "SELECT x FROM t LIMIT 0"},
		{"SELECT x FROM t LIMIT -0", "SELECT x FROM t LIMIT -0"},
		{"SELECT x FROM t LIMIT -1.5", "SELECT x FROM t LIMIT -1.5"},
		{"SELECT STRFTIME('%f')", "SELECT STRFTIME('%f', 'now')"},
		{"SELECT DATE('nOw')", "SELECT DATE('now')"},
		{"SELECT DATE_SUB(d, '1'') ; SELECT 1; --')", "SELECT DATE(d, '-1'') ; SELECT 1; --')"},
		{"CREATE TABLE t (a INTEGER PRIMARY KEY, b TEXT) STRICT", "CREATE TABLE t (a INTEGER PRIMARY KEY, b TEXT) STRICT"},
		{"BEGIN; CREATE TEMP TRIGGER tr AFTER INSERT ON t BEGIN SELECT CASE WHEN NEW.x THEN 1 END; SELECT 2; END; END", "BEGIN TRANSACTION; CREATE TEMP TRIGGER tr AFTER INSERT ON t BEGIN SELECT CASE WHEN NEW.x THEN 1 END; SELECT 2; END; COMMIT"},
		{"BEGIN; EXPLAIN QUERY PLAN CREATE TEMP TRIGGER tr AFTER INSERT ON t BEGIN SELECT CASE WHEN NEW.x THEN 1 END; SELECT 2; END; END", "BEGIN TRANSACTION; EXPLAIN QUERY PLAN CREATE TEMP TRIGGER tr AFTER INSERT ON t BEGIN SELECT CASE WHEN NEW.x THEN 1 END; SELECT 2; END; COMMIT"},
	} {
		t.Run(tc.sql, func(t *testing.T) { assertRoundTrip(t, "sqlite", tc.sql, tc.want) })
	}
}

// TestSQLiteJSONArrowPrecedence ports test_json_arrow_precedence
// (tests/dialects/test_sqlite.py:255-290): ||, -> and ->> form a single left-associative
// tier that binds tighter than multiplication and looser than COLLATE.
func TestSQLiteJSONArrowPrecedence(t *testing.T) {
	assertRoundTrip(t, "sqlite", "SELECT a.data ->> b.key ->> a.final_key FROM t",
		"SELECT a.data ->> b.key ->> a.final_key FROM t")
	assertRoundTrip(t, "sqlite", "SELECT a -> b ->> c -> d FROM t", "SELECT a -> b ->> c -> d FROM t")
	assertRoundTrip(t, "sqlite", "SELECT a || b ->> c", "SELECT (a || b) ->> c")
	assertRoundTrip(t, "sqlite", "SELECT 2 * 3 || 4", "SELECT 2 * (3 || 4)")
	assertRoundTrip(t, "sqlite", "SELECT a || b * c FROM t", "SELECT (a || b) * c FROM t")
	assertRoundTrip(t, "sqlite", "SELECT a - b ->> c FROM t", "SELECT a - (b ->> c) FROM t")
	assertRoundTrip(t, "sqlite", "SELECT a || b COLLATE NOCASE FROM t ORDER BY 1",
		"SELECT a || b COLLATE NOCASE FROM t ORDER BY 1")
	assertRoundTrip(t, "sqlite", "SELECT a COLLATE NOCASE || b -> c FROM t",
		"SELECT (a COLLATE NOCASE || b) -> c FROM t")

	// The chained arrows build nested JSONExtractScalar nodes.
	expr, err := sqlglot.ParseOne("SELECT a.data ->> b.key ->> a.final_key FROM t", "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	outer := expr.Expressions()[0]
	if outer.Kind() != expressions.KindJSONExtractScalar {
		t.Fatalf("expected JSONExtractScalar, got %s", outer.ToS())
	}
	if inner := outer.This(); inner == nil || inner.Kind() != expressions.KindJSONExtractScalar {
		t.Fatalf("expected nested JSONExtractScalar, got %s", outer.ToS())
	}
}

// TestSQLiteJSONExtractSubtype ports the json_subtype assertions
// (tests/dialects/test_sqlite.py:63-70): the single-path JSON_EXTRACT function keeps the
// JSON subtype while the ->> operator strips it.
func TestSQLiteJSONExtractSubtype(t *testing.T) {
	fn, err := sqlglot.ParseOne("SELECT JSON_EXTRACT(a, '$.k') FROM t", "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	extract := fn.Expressions()[0]
	if extract.Kind() != expressions.KindJSONExtractScalar {
		t.Fatalf("expected JSONExtractScalar, got %s", extract.ToS())
	}
	if subtype, _ := extract.Arg("json_subtype").(bool); !subtype {
		t.Fatalf("expected json_subtype on the function form, got %s", extract.ToS())
	}

	op, err := sqlglot.ParseOne("SELECT a ->> '$.k' FROM t", "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	scalar := op.Expressions()[0]
	if subtype, _ := scalar.Arg("json_subtype").(bool); subtype {
		t.Fatalf("expected no json_subtype on the ->> form, got %s", scalar.ToS())
	}
}

// TestSQLiteGeneratedColumns ports test_generated_columns
// (tests/dialects/test_sqlite.py:370-398): GENERATED ALWAYS AS (expr) becomes a computed
// column with STORED/VIRTUAL storage, and a true identity column becomes AUTOINCREMENT.
func TestSQLiteGeneratedColumns(t *testing.T) {
	assertRoundTrip(t, "sqlite", "CREATE TABLE t (a INTEGER, b INTEGER AS (a * 2) STORED)",
		"CREATE TABLE t (a INTEGER, b INTEGER AS (a * 2) STORED)")
	assertRoundTrip(t, "sqlite", "CREATE TABLE t (a INTEGER, b AS (a * 2))",
		"CREATE TABLE t (a INTEGER, b AS (a * 2))")
	assertRoundTrip(t, "sqlite", "CREATE TABLE t (a INTEGER, b INTEGER GENERATED ALWAYS AS (a * 2) STORED)",
		"CREATE TABLE t (a INTEGER, b INTEGER AS (a * 2) STORED)")
	assertRoundTrip(t, "sqlite", "CREATE TABLE t (a INTEGER, b INTEGER GENERATED ALWAYS AS (a * 2) VIRTUAL)",
		"CREATE TABLE t (a INTEGER, b INTEGER AS (a * 2))")
	assertRoundTrip(t, "sqlite", "CREATE TABLE t (a INTEGER PRIMARY KEY GENERATED ALWAYS AS IDENTITY)",
		"CREATE TABLE t (a INTEGER PRIMARY KEY AUTOINCREMENT)")
}

// TestSQLiteDDL ports the PRAGMA / ATTACH / DETACH / INSERT conflict grammar from
// tests/dialects/test_sqlite.py:400-503.
func TestSQLiteDDL(t *testing.T) {
	assertRoundTrip(t, "sqlite", "PRAGMA table_info", "PRAGMA table_info")
	assertRoundTrip(t, "sqlite", "PRAGMA main.cache_size = 2000", "PRAGMA main.cache_size = 2000")
	assertRoundTrip(t, "sqlite", "PRAGMA foo(-2000)", "PRAGMA foo = -2000")
	assertRoundTrip(t, "sqlite", "PRAGMA encoding = 'UTF-16'", "PRAGMA encoding = 'UTF-16'")
	assertRoundTrip(t, "sqlite", "ATTACH DATABASE 'foo' AS schema_name", "ATTACH 'foo' AS schema_name")
	assertRoundTrip(t, "sqlite", "DETACH DATABASE schema_name", "DETACH schema_name")
	assertRoundTrip(t, "sqlite", "CREATE VIRTUAL TABLE docs USING fts5(title, content)",
		"CREATE VIRTUAL TABLE docs USING fts5(title, content)")
	assertRoundTrip(t, "sqlite", "CREATE VIRTUAL TABLE t USING module_name",
		"CREATE VIRTUAL TABLE t USING module_name")
	assertRoundTrip(t, "sqlite", "INSERT OR IGNORE INTO foo (x, y) VALUES (1, 2)",
		"INSERT OR IGNORE INTO foo (x, y) VALUES (1, 2)")
	assertRoundTrip(t, "sqlite",
		"INSERT INTO tbl (x, y) VALUES (1, 'a') ON CONFLICT(x, LOWER(y) COLLATE NOCASE ASC, y DESC) DO NOTHING",
		"INSERT INTO tbl (x, y) VALUES (1, 'a') ON CONFLICT(x, LOWER(y) COLLATE NOCASE ASC, y DESC) DO NOTHING")
	assertRoundTrip(t, "sqlite", "ANALYZE schma.tbl", "ANALYZE schma.tbl")
	// Table and column aliases: INDEXED BY round-trips, named alias columns are dropped.
	assertRoundTrip(t, "sqlite", "SELECT * FROM t AS t INDEXED BY s.i", "SELECT * FROM t AS t INDEXED BY s.i")
	assertRoundTrip(t, "sqlite", "SELECT * FROM t NOT INDEXED", "SELECT * FROM t NOT INDEXED")
	assertRoundTrip(t, "sqlite", "SELECT * FROM t AS t(c1, c2)", "SELECT * FROM t AS t")
	// A CTE keeps its named columns even though table aliases don't.
	assertRoundTrip(t, "sqlite", "WITH xyz(x) AS (SELECT 1) SELECT x FROM xyz", "WITH xyz(x) AS (SELECT 1) SELECT x FROM xyz")
}

// TestSQLiteTrunc ports test_trunc (tests/dialects/test_sqlite.py:361-368): SQLite TRUNC
// takes one argument, so a decimals argument is dropped.
func TestSQLiteTrunc(t *testing.T) {
	assertRoundTrip(t, "sqlite", "TRUNC(3.14)", "TRUNC(3.14)")
	assertRoundTrip(t, "sqlite", "TRUNC(3.14, 2)", "TRUNC(3.14)")
}

// TestSQLiteModernStatements ports the statement forms from
// tests/dialects/test_sqlite.py:24-45 and the trigger Command fallback at 509-524.
func TestSQLiteModernStatements(t *testing.T) {
	assertRoundTrip(t, "sqlite", "SELECT DATE()", "SELECT DATE()")
	assertRoundTrip(t, "sqlite", "SELECT DATE('now', 'start of month', '+1 month', '-1 day')",
		"SELECT DATE('now', 'start of month', '+1 month', '-1 day')")
	assertRoundTrip(t, "sqlite", "SELECT DATETIME(1092941466, 'unixepoch')", "SELECT DATETIME(1092941466, 'unixepoch')")
	assertRoundTrip(t, "sqlite", "SELECT UNIXEPOCH()", "SELECT UNIXEPOCH()")
	assertRoundTrip(t, "sqlite", "SELECT * FROM GENERATE_SERIES(1, 5)", "SELECT * FROM GENERATE_SERIES(1, 5)")
	assertRoundTrip(t, "sqlite", "SELECT INSTR(haystack, needle)", "SELECT INSTR(haystack, needle)")
	assertRoundTrip(t, "sqlite", "SELECT SQLITE_VERSION()", "SELECT SQLITE_VERSION()")
	assertRoundTrip(t, "sqlite", "SELECT RANK() OVER (RANGE CURRENT ROW) FROM tbl",
		"SELECT RANK() OVER (RANGE CURRENT ROW) FROM tbl")
	assertRoundTrip(t, "sqlite", "SELECT STRFTIME('%s')", "SELECT STRFTIME('%s', 'now')")
	// CREATE TRIGGER bodies are not parsed structurally; they stay verbatim Commands.
	trigger := "CREATE TRIGGER log_insert AFTER INSERT ON users BEGIN INSERT INTO audit_log (user_id, action, created_at) VALUES (NEW.id, 'INSERT', datetime('now')) END"
	assertRoundTrip(t, "sqlite", trigger, trigger)
}

// TestSQLiteDateDiff pins the JULIANDAY conversion from test_datediff
// (tests/dialects/test_sqlite.py:315-327).
func TestSQLiteDateDiff(t *testing.T) {
	cases := map[string]string{
		"DATEDIFF(a, b, 'day')":  "CAST((JULIANDAY(a) - JULIANDAY(b)) AS INTEGER)",
		"DATEDIFF(a, b, 'hour')": "CAST((JULIANDAY(a) - JULIANDAY(b)) * 24.0 AS INTEGER)",
		"DATEDIFF(a, b, 'year')": "CAST((JULIANDAY(a) - JULIANDAY(b)) / 365.0 AS INTEGER)",
	}
	for sql, want := range cases {
		expr, err := sqlglot.ParseOne(sql, "sqlite")
		if err != nil {
			t.Fatalf("parse %q: %v", sql, err)
		}
		got, err := sqlglot.Generate(expr, "sqlite", generator.Options{})
		if err != nil {
			t.Fatalf("generate %q: %v", sql, err)
		}
		if got != want {
			t.Fatalf("datediff mismatch\n  sql:  %s\n  got:  %s\n  want: %s", sql, got, want)
		}
	}
}

// TestSQLiteHexIntegerLiteral pins DEVIATIONS §1.28: `0x..` is a hexadecimal integer in
// SQLite (0xCC == 204), while `x'CC'`/`X'CC'` are BLOB literals. Upstream tokenizes both as
// hex strings and emits x'CC'; this port keeps the integer value.
func TestSQLiteHexIntegerLiteral(t *testing.T) {
	assertRoundTrip(t, "sqlite", "SELECT 0xCC", "SELECT 204")
	assertRoundTrip(t, "sqlite", "SELECT 0XCC", "SELECT 204")
	assertRoundTrip(t, "sqlite", "SELECT x'CC'", "SELECT x'CC'")
	assertRoundTrip(t, "sqlite", "SELECT X'CC'", "SELECT x'CC'")

	expr, err := sqlglot.ParseOne("SELECT 0xCC", "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	got, err := sqlglot.Generate(expr, "mysql", generator.Options{})
	if err != nil {
		t.Fatal(err)
	}
	// MySQL's 0x form is a binary literal, so the integer value is preserved as a number.
	if got != "SELECT 204" {
		t.Fatalf("expected the integer value to survive to mysql, got %q", got)
	}
}

// TestSQLiteLikeGlobParentheses pins DEVIATIONS §1.29: the LIKE/GLOB function forms apply to
// the whole argument, so a binary operand keeps its grouping in the infix rewrite.
func TestSQLiteLikeGlobParentheses(t *testing.T) {
	assertRoundTrip(t, "sqlite", "SELECT LIKE(a OR b, 'x')", "SELECT 'x' LIKE (a OR b)")
	assertRoundTrip(t, "sqlite", "SELECT GLOB(a OR b, 'x')", "SELECT 'x' GLOB (a OR b)")
	assertRoundTrip(t, "sqlite", "SELECT LIKE(a, b LIKE c)", "SELECT (b LIKE c) LIKE a")
}

// TestSQLiteWindowFrames pins DEVIATIONS §1.30 and SUPPORTS_WINDOW_EXCLUDE
// (generators/sqlite.py:116): an explicit frame end is never dropped, and EXCLUDE is rendered.
func TestSQLiteWindowFrames(t *testing.T) {
	assertRoundTrip(t, "sqlite", "SELECT RANK() OVER (RANGE CURRENT ROW) FROM tbl",
		"SELECT RANK() OVER (RANGE CURRENT ROW) FROM tbl")
	assertRoundTrip(t, "sqlite",
		"SELECT SUM(x) OVER (ORDER BY a RANGE BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING) FROM t",
		"SELECT SUM(x) OVER (ORDER BY a RANGE BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING) FROM t")
	assertRoundTrip(t, "sqlite",
		"SELECT SUM(x) OVER (ORDER BY a ROWS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW) FROM t",
		"SELECT SUM(x) OVER (ORDER BY a ROWS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW) FROM t")
}

// TestSQLiteDateDiffNanosecond pins the §2 divergence: one day is 86,400,000,000,000 ns.
func TestSQLiteDateDiffNanosecond(t *testing.T) {
	expr, err := sqlglot.ParseOne("DATEDIFF(a, b, 'nanosecond')", "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	got, err := sqlglot.Generate(expr, "sqlite", generator.Options{})
	if err != nil {
		t.Fatal(err)
	}
	want := "CAST((JULIANDAY(a) - JULIANDAY(b)) * 86400000000000.0 AS INTEGER)"
	if got != want {
		t.Fatalf("datediff nanosecond mismatch\n  got:  %s\n  want: %s", got, want)
	}
}

// TestSQLiteAutoIncrementOrdering pins the table-level primary-key rewrite: a leading
// AUTO_INCREMENT moves after the key, since SQLite only accepts `PRIMARY KEY AUTOINCREMENT`.
func TestSQLiteAutoIncrementOrdering(t *testing.T) {
	for _, sql := range []string{
		"CREATE TABLE z (a INT PRIMARY KEY AUTO_INCREMENT)",
		"CREATE TABLE z (a INT AUTO_INCREMENT PRIMARY KEY)",
	} {
		got, err := sqlglot.Transpile(sql, "mysql", "sqlite", generator.Options{})
		if err != nil {
			t.Fatalf("transpile %q: %v", sql, err)
		}
		if got[0] != "CREATE TABLE z (a INTEGER PRIMARY KEY AUTOINCREMENT)" {
			t.Fatalf("transpile %q = %q, want PRIMARY KEY AUTOINCREMENT", sql, got[0])
		}
	}
}
