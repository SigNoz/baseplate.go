package clickhouse

import (
	"github.com/SigNoz/baseplate.go/expr2sql"
)

// maxGuarded is the longest left side that an and or an or repeats to tell
// where it is false from where it failed. Repeating longer ones can double
// the SQL at every level.
const maxGuarded = 8 << 10

// unknown is a part of the program that isn't translated.
var unknown = outcome{
	yes: maybe,
	no:  maybe,
}

// outcome is what a part of the program can give on a row: true where yes
// holds and false where no holds. Where neither holds it fails, and the
// whole program with it, unless an and or an or skips it.
type outcome struct {
	yes   condition
	no    condition
	total bool // It never fails.
}

// decided is an outcome that never fails.
func decided(yes condition) outcome {
	return outcome{
		yes:   yes,
		no:    not(yes),
		total: true,
	}
}

func (o outcome) not() outcome {
	return outcome{
		yes:   o.no,
		no:    o.yes,
		total: o.total,
	}
}

// and runs right only where o is true.
func (o outcome) and(right outcome) outcome {
	return outcome{
		yes:   and(o.yes, right.yes),
		no:    or(o.no, o.after(o.yes, right.no)),
		total: o.total && right.total,
	}
}

// or runs right only where o is false.
func (o outcome) or(right outcome) outcome {
	return outcome{
		yes:   or(o.yes, o.after(o.no, right.yes)),
		no:    and(o.no, right.no),
		total: o.total && right.total,
	}
}

// after is right where guard, one of o's sides, holds. It leaves the guard
// out when o never fails, as the other side covers the rows it excludes, and
// when o is too long, which finds more rows.
func (o outcome) after(guard condition, right condition) condition {
	if o.total {
		return right
	}

	if len(o.yes.fragment.SQL)+len(o.no.fragment.SQL) > maxGuarded {
		return and(maybe, right)
	}

	return and(guard, right)
}

// orInvalidUTF8 also gives both results where f isn't valid UTF-8, which Go
// and ClickHouse match differently. It doesn't make them inexact.
func (o outcome) orInvalidUTF8(f field) outcome {
	invalid := f.any(expr2sql.KindString, func(value expr2sql.Fragment) condition {
		return newCondition("NOT isValidUTF8("+value.SQL+")", value.Args...)
	})

	return outcome{
		yes:   or(o.yes, invalid),
		no:    or(o.no, invalid),
		total: o.total,
	}
}
