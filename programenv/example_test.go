package programenv_test

import (
	"fmt"

	"github.com/SigNoz/baseplate.go/expr"
	"github.com/SigNoz/baseplate.go/programenv"
)

func ExampleSpan() {
	program, err := expr.Compile(`kind_string == 'Server' and attributes['http.route'] == '/pay'`, expr.TypedStatic(programenv.Span{}))
	if err != nil {
		_, _ = fmt.Println(err)

		return
	}

	matched, err := program.Bool(programenv.Span{
		KindString: "Server",
		Attributes: map[string]any{"http.route": "/pay"},
	})
	_, _ = fmt.Println(matched, err)
	// Output:
	// true <nil>
}

// A key that Attributes lacks reads as nil, so == nil tests whether the log
// record has the attribute.
func ExampleLog() {
	program, err := expr.Compile(`severity_text == 'ERROR' and attributes['reason'] == nil`, expr.TypedStatic(programenv.Log{}))
	if err != nil {
		_, _ = fmt.Println(err)

		return
	}

	matched, err := program.Bool(programenv.Log{SeverityText: "ERROR"})
	_, _ = fmt.Println(matched, err)
	// Output:
	// true <nil>
}
