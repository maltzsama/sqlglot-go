package sqlglot_test

import "testing"

// Expected outputs are from sqlglot v30.35.0.
func TestTeradataFunctionTranspilation(t *testing.T) {
	cases := []struct{ read, write, sql, want string }{
		{"teradata", "oracle", "TRUNC(CAST('2024-05-15' AS DATE), 'DAY')", "TRUNC(CAST('2024-05-15' AS DATE), 'DAY')"},
		{"teradata", "oracle", "TRUNC(CAST('2024-05-15' AS DATE), 'Q')", "TRUNC(CAST('2024-05-15' AS DATE), 'Q')"},
		{"teradata", "tsql", "CAST(x AS BYTEINT)", "CAST(x AS SMALLINT)"},
		{"databricks", "teradata", "CAST(x AS TINYINT)", "CAST(x AS BYTEINT)"},
		{"teradata", "teradata", "CHARACTERS(x)", "LENGTH(x)"},
	}
	for _, tc := range cases {
		t.Run(tc.read+"/"+tc.write+"/"+tc.sql, func(t *testing.T) {
			transpileCase(t, tc.read, tc.write, tc.sql, tc.want)
		})
	}
}
