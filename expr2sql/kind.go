package expr2sql

import (
	"github.com/SigNoz/baseplate.go/errors"
)

// The kinds of value a [Column] can hold.
var (
	KindString = Kind{"string"}
	// KindNumber is an integer or a float. An integer is in the range of an
	// int64.
	KindNumber = Kind{"number"}
	KindBool   = Kind{"bool"}
)

// Kind is the kind of value a [Column] holds.
type Kind struct{ s string }

// NewKind returns the kind named s. It returns a
// [github.com/SigNoz/baseplate.go/errors.TypeInvalidInput] error with
// [CodeKindInvalid] when there is none.
func NewKind(s string) (Kind, error) {
	switch s {
	case KindString.s, KindNumber.s, KindBool.s:
		return Kind{s}, nil
	}

	return Kind{}, errors.Newf(errors.TypeInvalidInput, CodeKindInvalid, "kind %q is invalid, expected one of %s, %s, %s", s, KindString, KindNumber, KindBool)
}

// String returns the name of the kind.
func (kind Kind) String() string {
	return kind.s
}

// MarshalText returns the name of the kind.
func (kind Kind) MarshalText() ([]byte, error) {
	return []byte(kind.s), nil
}

// UnmarshalText sets the kind to the one named text. It returns the errors
// [NewKind] does.
func (kind *Kind) UnmarshalText(text []byte) error {
	parsed, err := NewKind(string(text))
	if err != nil {
		return err
	}

	*kind = parsed

	return nil
}
