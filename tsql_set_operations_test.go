package sqlglot_test

import (
	"testing"

	sqlglot "github.com/maltzsama/sqlglot-go"
	"github.com/maltzsama/sqlglot-go/dialects"
	"github.com/maltzsama/sqlglot-go/generator"
)

func TestTSQLSetOperationsModifiers(t *testing.T) {
	cases := []struct {
		name, read, sql, want string
	}{
		{"offset", "", "SELECT a FROM x UNION ALL SELECT a FROM y OFFSET 1", "SELECT * FROM (SELECT a FROM x UNION ALL SELECT a FROM y) AS _l_0 ORDER BY (SELECT NULL) OFFSET 1 ROWS"},
		{"ordered offset", "", "SELECT a FROM x UNION ALL SELECT a FROM y ORDER BY a LIMIT 2 OFFSET 1", "SELECT a FROM x UNION ALL SELECT a FROM y ORDER BY a OFFSET 1 ROWS FETCH FIRST 2 ROWS ONLY"},
		{"cte", "", "WITH t AS (SELECT 1 AS a) SELECT a FROM t UNION ALL SELECT a FROM t OFFSET 1", "WITH t AS (SELECT 1 AS a) SELECT * FROM (SELECT a FROM t UNION ALL SELECT a FROM t) AS _l_0 ORDER BY (SELECT NULL) OFFSET 1 ROWS"},
		{"fetch operand", "clickhouse", "SELECT 1 AS x ORDER BY x NULLS FIRST FETCH FIRST 1 ROWS ONLY UNION ALL SELECT 2 AS x", "SELECT * FROM (SELECT 1 AS x ORDER BY x OFFSET 0 ROWS FETCH FIRST 1 ROWS ONLY) AS _l_0 UNION ALL SELECT 2 AS x"},
		{"branch top", "snowflake", "SELECT TOP 1 1 AS x UNION ALL SELECT TOP 1 2 AS x", "SELECT TOP 1 1 AS x UNION ALL SELECT TOP 1 2 AS x"},
		{"option", "tsql", "SELECT 1 AS x UNION SELECT 2 AS x ORDER BY x OPTION(RECOMPILE)", "SELECT 1 AS x UNION SELECT 2 AS x ORDER BY x OPTION(RECOMPILE)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := sqlglot.Transpile(tc.sql, dialects.DialectType(tc.read), "tsql", generator.Options{})
			if err != nil || len(got) != 1 || got[0] != tc.want {
				t.Fatalf("got %v, error %v; want %s", got, err, tc.want)
			}
		})
	}
}

func TestClickHouseSetOperationOffset(t *testing.T) {
	sql := "SELECT * FROM a UNION SELECT * FROM b ORDER BY x LIMIT 1 OFFSET 1"
	want := "SELECT * FROM (SELECT * FROM a UNION DISTINCT SELECT * FROM b) AS _l_0 ORDER BY x NULLS FIRST LIMIT 1 OFFSET 1"
	got, err := sqlglot.Transpile(sql, "", "clickhouse", generator.Options{})
	if err != nil || len(got) != 1 || got[0] != want {
		t.Fatalf("got %v, error %v; want %s", got, err, want)
	}
}
