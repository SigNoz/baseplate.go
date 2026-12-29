package clickhouse

import (
	"strings"

	"github.com/SigNoz/baseplate.go/expr2sql"
)

const (
	maxLength = 128 << 10 // Half of ClickHouse's default max_query_size.
	maxDepth  = 100       // A tenth of its default max_parser_depth.
)

var (
	always = condition{
		fragment: expr2sql.Fragment{SQL: "true"},
		exact:    true,
	}
	never = condition{
		fragment: expr2sql.Fragment{SQL: "false"},
		exact:    true,
	}
	// It isn't known where maybe should hold, so it holds for every row.
	maybe = condition{
		fragment: expr2sql.Fragment{SQL: "true"},
	}
)

// condition is SQL that holds for at least the rows it should, and for only
// those when exact.
type condition struct {
	fragment expr2sql.Fragment
	exact    bool
	operator string // The AND or OR that joins its parts.
	depth    int    // The parentheses nested in it.
}

func newCondition(sql string, args ...any) condition {
	return condition{
		fragment: expr2sql.Fragment{
			SQL:  sql,
			Args: args,
		},
		exact: true,
	}
}

// is reports whether c is always, never or maybe.
func (c condition) is(constant condition) bool {
	return c.fragment.SQL == constant.fragment.SQL && c.exact == constant.exact
}

// and holds where all of conditions do.
func and(conditions ...condition) condition {
	exact := true
	parts := make([]condition, 0, len(conditions))

	for _, c := range conditions {
		if c.is(never) {
			return never
		}

		exact = exact && c.exact

		if !c.is(always) && !c.is(maybe) {
			parts = append(parts, c)
		}
	}

	if len(parts) == 0 && !exact {
		return maybe
	}

	return join(parts, "AND", always, exact)
}

// or holds where any of conditions does.
func or(conditions ...condition) condition {
	exact := true
	unsure := false
	parts := make([]condition, 0, len(conditions))

	for _, c := range conditions {
		if c.is(always) {
			return always
		}

		exact = exact && c.exact
		unsure = unsure || c.is(maybe)

		if !c.is(never) {
			parts = append(parts, c)
		}
	}

	if unsure {
		return maybe
	}

	return join(parts, "OR", never, exact)
}

// not holds where c doesn't. The rows an inexact c wrongly holds for would
// be missing from its opposite, so that is maybe.
func not(c condition) condition {
	switch {
	case !c.exact:
		return maybe
	case c.is(always):
		return never
	case c.is(never):
		return always
	}

	negated := newCondition("NOT ("+c.fragment.SQL+")", c.fragment.Args...)
	negated.depth = c.depth + 1

	return negated.limited()
}

// join joins parts with operator, or returns empty when there are none.
func join(parts []condition, operator string, empty condition, exact bool) condition {
	if len(parts) == 0 {
		return empty
	}

	if len(parts) == 1 {
		parts[0].exact = exact

		return parts[0]
	}

	joined := condition{
		exact:    exact,
		operator: operator,
	}
	texts := make([]string, 0, len(parts))

	for _, part := range parts {
		text := part.fragment.SQL
		depth := part.depth

		if part.operator != "" && part.operator != operator {
			text = "(" + text + ")"
			depth++
		}

		texts = append(texts, text)
		joined.fragment.Args = append(joined.fragment.Args, part.fragment.Args...)
		joined.depth = max(joined.depth, depth)
	}

	joined.fragment.SQL = strings.Join(texts, " "+operator+" ")

	return joined.limited()
}

// limited is c, or maybe when c is too long or too deep for ClickHouse.
func (c condition) limited() condition {
	if len(c.fragment.SQL) > maxLength || c.depth > maxDepth {
		return maybe
	}

	return c
}
