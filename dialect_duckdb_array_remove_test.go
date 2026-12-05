package sqlglot_test

import "testing"

// TestDuckDBArrayRemove ports remove_from_array_using_filter (dialects/dialect.py:2319):
// ARRAY_REMOVE(a, x) becomes LIST_FILTER(a, _u -> _u <> x). The base ARRAY_REMOVE function
// name also maps to the ArrayRemove node now.
func TestDuckDBArrayRemove(t *testing.T) {
	// DEVIATIONS §1.32: keep NULL array elements, matching Snowflake.
	transpileCase(t, "", "duckdb",
		"ARRAY_REMOVE(the_array, target)",
		"LIST_FILTER(the_array, LAMBDA _u : _u IS DISTINCT FROM target)")
}

func TestDuckDBArrayAll(t *testing.T) {
	transpileCase(t, "", "duckdb",
		"ARRAY_ALL([1, 2], x -> x > 0)",
		"LIST_REDUCE(LIST_TRANSFORM([1, 2], LAMBDA x : x > 0), LAMBDA _a, _b : _a AND _b, TRUE)")
}
