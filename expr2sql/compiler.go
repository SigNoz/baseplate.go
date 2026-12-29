package expr2sql

import (
	"github.com/SigNoz/baseplate.go/expr"
)

// Compiler compiles programs to conditions on stored rows. It is safe for
// concurrent use.
type Compiler interface {
	// Compile returns a condition that finds every row program matches. It
	// returns the error of [expr.Program.Node] when program isn't compiled
	// with [expr.TypedStatic].
	Compile(program *expr.Program) (Condition, error)
}

// Condition is what goes in a WHERE clause to find the rows a program
// matches.
type Condition struct {
	Fragment

	Exact bool // Whether it finds only rows the program matches.
}

// Fragment is a piece of SQL with its arguments.
type Fragment struct {
	SQL  string // Question marks stand for the arguments.
	Args []any
}
