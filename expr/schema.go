package expr

import (
	"github.com/expr-lang/expr/docgen"
)

// Schema is what an Env's programs can read, for a client such as an
// editor or a docs page: the declared vars of a [TypedStatic] Env, as expr's
// docgen describes them, the limits programs compile with and the changes to
// what operators do.
type Schema struct {
	Vars      *docgen.Context `json:"vars,omitempty"` // Nil unless the Env is TypedStatic; the others allow any name.
	Limits    Limits          `json:"limits"`
	Operators Operators       `json:"operators"`
}

// Limits are the limits a program is compiled with. Zero is unset. The
// memory limit is left out, as it only applies when a program runs.
type Limits struct {
	Nesting uint `json:"nesting,omitempty"`
	Pattern uint `json:"pattern,omitempty"`
	Nodes   uint `json:"nodes,omitempty"`
}

// Operators are the changes to what expr's operators do. False is expr's own
// behavior.
type Operators struct {
	ContainsFold bool `json:"containsFold"` // Whether CONTAINS ignores case.
}
