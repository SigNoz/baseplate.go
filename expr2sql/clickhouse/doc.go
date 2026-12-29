// Package clickhouse compiles expr programs to ClickHouse conditions, as
// [github.com/SigNoz/baseplate.go/expr2sql] describes.
//
//	compiler := clickhouse.New(columns)
//
//	condition, err := compiler.Compile(program)
//	if err != nil {
//		return err
//	}
//
//	rows, err := conn.Query(ctx, "SELECT * FROM events WHERE "+condition.SQL, condition.Args...)
//
// # What is translated
//
// The operators ==, !=, <, <=, >, >=, in, contains and matches are
// translated between a field and a literal, and so are nil checks, a field
// that is itself a bool, and, or and not. Anything else counts as matching:
// other operators and functions, a comparison of two fields, and an integer
// or float literal of 2^53 or more, which a Float64 column rounds. So does
// contains with text outside ASCII when
// [github.com/SigNoz/baseplate.go/expr.Env.ContainsFold] is set.
//
// A condition that would be too long or too deep for ClickHouse is
// shortened, which makes it find more rows.
//
// # Exact conditions
//
// Exact assumes that stored strings are valid UTF-8. A row where they
// aren't is always found by matches.
package clickhouse
