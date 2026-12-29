package expr2sql

// Columns returns every column that can hold the field at path, one for each
// kind of value it can have. The path of attributes["http.route"] is
// attributes and http.route. It returns nil for a field it doesn't know, or
// one that can hold a value no column has.
//
// At most one of the columns is present in a row, and none when the program
// reads the field as nil.
type Columns func(path []string) []Column

// Column is where a field is stored when its value is of one kind. Neither
// of its fragments can be NULL, and each can stand as an operand, so one
// with an operator such as OR is in parentheses.
type Column struct {
	Kind    Kind
	Value   Fragment
	Present Fragment // Whether the row has the value. Empty means always.
}
