package clickhouse

import (
	"reflect"
	"slices"
	"strings"

	"github.com/expr-lang/expr/ast"

	"github.com/SigNoz/baseplate.go/expr/patcher"
	"github.com/SigNoz/baseplate.go/expr2sql"
)

// field is a field of the program and where it is stored. Its methods are
// expr's operators, with what expr does when the field is nil or of a kind
// the operator doesn't take.
type field struct {
	columns []expr2sql.Column
}

// isTrue is the field as a condition of its own. It fails unless the field
// is a bool.
func (f field) isTrue() outcome {
	return f.each(expr2sql.KindBool, func(value expr2sql.Fragment) condition {
		return newCondition(value.SQL, value.Args...)
	})
}

// compare fails unless the field is of value's kind.
func (f field) compare(operator string, value any) outcome {
	kind := kindOf(value)
	if kind != expr2sql.KindString && kind != expr2sql.KindNumber {
		return unknown
	}

	return f.each(kind, func(column expr2sql.Fragment) condition {
		return newCondition(column.SQL+" "+operator+" ?", append(slices.Clone(column.Args), value)...)
	})
}

// equals never fails: values of different kinds aren't equal.
func (f field) equals(value any) outcome {
	return decided(f.isAny([]any{value}))
}

// in is true when the field equals one of values, and never fails.
func (f field) in(values []any) outcome {
	return decided(f.isAny(values))
}

// inSet is in for a list of only strings. Expr looks the field up in a map,
// which fails on a value of another kind and takes nil for an empty string.
func (f field) inSet(texts []string) outcome {
	values := make([]any, 0, len(texts))
	for _, text := range texts {
		values = append(values, text)
	}

	found := f.isAny(values)
	if slices.Contains(texts, "") {
		found = or(found, not(f.present()))
	}

	return f.onStrings(found)
}

// test is a function of the field and argument, called as before, the
// field, then after. It is false for nil and fails on a value that isn't a
// string.
func (f field) test(before string, after string, argument any) outcome {
	return f.onStrings(f.any(expr2sql.KindString, func(value expr2sql.Fragment) condition {
		return newCondition(before+value.SQL+after, append(slices.Clone(value.Args), argument)...)
	}))
}

// onStrings is yes, for an operator that is false when yes isn't, but fails
// on a value that isn't a string.
func (f field) onStrings(yes condition) outcome {
	var others []condition

	for _, column := range f.columns {
		if column.Kind != expr2sql.KindString {
			others = append(others, present(column))
		}
	}

	other := or(others...)

	return outcome{
		yes:   yes,
		no:    and(not(other), not(yes)),
		total: other.is(never),
	}
}

// each tests the value when it is of the given kind, and fails when it is of
// another kind or nil.
func (f field) each(kind expr2sql.Kind, test func(value expr2sql.Fragment) condition) outcome {
	matching := field{}

	for _, column := range f.columns {
		if column.Kind == kind {
			matching.columns = append(matching.columns, column)
		}
	}

	return outcome{
		yes: matching.any(kind, test),
		no: matching.any(kind, func(value expr2sql.Fragment) condition {
			return not(test(value))
		}),
		total: matching.present().is(always),
	}
}

// any is whether the field has a value of the given kind that passes test.
func (f field) any(kind expr2sql.Kind, test func(value expr2sql.Fragment) condition) condition {
	var found []condition

	for _, column := range f.columns {
		if column.Kind == kind {
			found = append(found, and(present(column), test(column.Value)))
		}
	}

	return or(found...)
}

// isAny is whether the field equals one of values.
func (f field) isAny(values []any) condition {
	var found []condition

	if slices.Contains(values, nil) {
		found = append(found, not(f.present()))
	}

	for _, kind := range []expr2sql.Kind{expr2sql.KindString, expr2sql.KindNumber, expr2sql.KindBool} {
		var args []any

		for _, value := range values {
			if kindOf(value) == kind {
				args = append(args, value)
			}
		}

		if len(args) == 0 {
			continue
		}

		operator := " = ?"
		if len(args) > 1 {
			operator = " IN (?" + strings.Repeat(", ?", len(args)-1) + ")"
		}

		found = append(found, f.any(kind, func(value expr2sql.Fragment) condition {
			return newCondition(value.SQL+operator, append(slices.Clone(value.Args), args...)...)
		}))
	}

	return or(found...)
}

// present is whether the field isn't nil.
func (f field) present() condition {
	found := make([]condition, 0, len(f.columns))
	for _, column := range f.columns {
		found = append(found, present(column))
	}

	return or(found...)
}

func present(column expr2sql.Column) condition {
	if column.Present.SQL == "" {
		return always
	}

	return newCondition(column.Present.SQL, column.Present.Args...)
}

// kindOf returns the kind of a literal, or the zero Kind for nil.
func kindOf(value any) expr2sql.Kind {
	switch value.(type) {
	case string:
		return expr2sql.KindString
	case int64, float64:
		return expr2sql.KindNumber
	case bool:
		return expr2sql.KindBool
	}

	return expr2sql.Kind{}
}

// fieldPath returns the names that lead to the field node reads, and the
// field's type. It leaves out a field of a struct behind a pointer, as
// reading that fails when the pointer is nil, and one read through $env.
func fieldPath(node ast.Node) ([]string, reflect.Type, bool) {
	switch n := node.(type) {
	case *ast.ChainNode:
		return fieldPath(n.Node)
	case *ast.IdentifierNode:
		return []string{n.Value}, n.Type(), n.Value != "$env"
	case *ast.MemberNode:
		if n.Method || n.Node.Type().Kind() != reflect.Struct {
			return nil, nil, false
		}

		return memberPath(n.Node, n.Property, n.Type())
	case *ast.CallNode:
		name, _ := patcher.NilSafeTyped{}.Function()

		arguments, ok := callOf(n, name)
		if !ok || len(arguments) != 2 {
			return nil, nil, false
		}

		t := arguments[0].Type()
		if t.Kind() == reflect.Map {
			t = t.Elem()
		}

		return memberPath(arguments[0], arguments[1], t)
	}

	return nil, nil, false
}

func memberPath(node ast.Node, property ast.Node, t reflect.Type) ([]string, reflect.Type, bool) {
	key, ok := property.(*ast.StringNode)
	if !ok {
		return nil, nil, false
	}

	path, _, ok := fieldPath(node)

	return append(path, key.Value), t, ok
}

// isPlain reports whether a value of type t can be a string, a number or a
// bool that expr's operators take. A type declared on one of those, such as
// a duration, isn't: some operators fail on it.
func isPlain(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Interface:
		return true
	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return t.PkgPath() == ""
	default:
		return false
	}
}
