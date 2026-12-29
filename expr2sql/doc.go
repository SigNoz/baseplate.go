// Package expr2sql describes how an expr program is compiled to a SQL
// condition that finds the stored rows the program matches. A subpackage
// per database, such as
// [github.com/SigNoz/baseplate.go/expr2sql/clickhouse], has a [Compiler].
//
// # Fields
//
// The caller says where a program's fields are stored, with [Columns]:
//
//	func columns(path []string) []expr2sql.Column {
//		if len(path) != 2 || path[0] != "attributes" {
//			return nil
//		}
//
//		return []expr2sql.Column{
//			{
//				Kind:    expr2sql.KindNumber,
//				Value:   expr2sql.Fragment{SQL: "numbers[?]", Args: []any{path[1]}},
//				Present: expr2sql.Fragment{SQL: "mapContains(numbers, ?)", Args: []any{path[1]}},
//			},
//		}
//	}
//
// # Conditions
//
// A [Condition] never leaves out a row the program matches. What a compiler
// can't translate, such as a function or an unknown field, counts as
// matching, so the condition can also find other rows. To get exactly the
// program's rows, run the program on the rows found, or check that Exact is
// true.
//
// A program that fails on a row, such as size > 5 on a row without a size,
// doesn't match it, and neither does the condition.
//
// These rules hold for the program run on a row as it is stored. When
// storing a value changes its type, such as a number kept as text, the
// program can give another result on the original.
package expr2sql
