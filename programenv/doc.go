// Package programenv declares what an expr program that runs on a SigNoz
// span or log record reads: [Span] for a span and [Log] for a log record.
//
// Compile a program against one with
// [github.com/SigNoz/baseplate.go/expr.TypedStatic], then run it on a value
// of the same type:
//
//	program, err := expr.Compile(`kind_string == 'Server'`, expr.TypedStatic(programenv.Span{}))
//	if err != nil {
//		return err
//	}
//
//	matched, err := program.Bool(span)
//
// # Fields
//
// A field holds what SigNoz's traces or logs table stores in the column of
// the same name, so a program compares kind_string with 'Server', not with
// SPAN_KIND_SERVER. Attributes and Resource hold the attributes of the span
// or log record and of its resource, and a key they lack reads as nil. The
// SigNoz collector fills them for every span and log record it receives.
//
// # Compatibility
//
// Programs are stored and compiled again later, so renaming a field or
// changing its type breaks them. Add fields instead.
package programenv
