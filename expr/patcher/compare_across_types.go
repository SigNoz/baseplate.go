package patcher

import (
	"fmt"
	"strconv"

	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/vm/runtime"
)

const (
	compareFunc = "__compare"
	textFunc    = "__text"
)

// CompareAcrossTypes rewrites comparisons so that values of different types
// are compared instead of failing the run or never matching:
//
//   - A number and a string that holds a number compare as numbers.
//   - Any other number or bool equals a string that is its text.
//   - contains, startsWith, endsWith and matches read a number or a bool as
//     its text.
//   - A comparison that still can't be made, such as with a missing name, is
//     false.
//
// Two strings always compare as text. Comparisons it rewrites are no longer
// type-checked.
//
// The calls go to the functions [CompareAcrossTypes.Functions] returns, which
// [github.com/SigNoz/baseplate.go/expr] registers with the patch.
type CompareAcrossTypes struct{}

var _ ast.Visitor = CompareAcrossTypes{}

// Visit rewrites node when it is a comparison.
func (CompareAcrossTypes) Visit(node *ast.Node) {
	binary, ok := (*node).(*ast.BinaryNode)
	if !ok {
		return
	}

	switch binary.Operator {
	case "==", "!=", "<", "<=", ">", ">=", "in":
		operator := &ast.StringNode{Value: binary.Operator}
		operator.SetLocation(binary.Location())
		ast.Patch(node, call(compareFunc, operator, binary.Left, binary.Right))
	case "contains", "startsWith", "endsWith":
		binary.Left, binary.Right = call(textFunc, binary.Left), call(textFunc, binary.Right)
	case "matches":
		// The pattern stays as written, so that it is compiled once.
		binary.Left = call(textFunc, binary.Left)
	}
}

// Functions returns the bodies of the functions the rewritten calls go to, by
// name.
func (CompareAcrossTypes) Functions() map[string]func(params ...any) (any, error) {
	return map[string]func(params ...any) (any, error){
		compareFunc: compare,
		textFunc:    func(params ...any) (any, error) { return text(params[0]), nil },
	}
}

func compare(params ...any) (result any, err error) {
	// The runtime panics on values it can't compare.
	defer func() {
		if recover() != nil {
			result, err = false, nil
		}
	}()

	operator, left, right := params[0], params[1], params[2]

	if operator == "in" {
		list, ok := right.([]any)
		if !ok {
			return runtime.In(left, right), nil
		}

		for _, item := range list {
			if equal(left, item) {
				return true, nil
			}
		}

		return false, nil
	}

	left, right = sameType(left, right)

	switch operator {
	case "==":
		return equal(left, right), nil
	case "!=":
		return !equal(left, right), nil
	case "<":
		return runtime.Less(left, right), nil
	case "<=":
		return runtime.LessOrEqual(left, right), nil
	case ">":
		return runtime.More(left, right), nil
	}

	return runtime.MoreOrEqual(left, right), nil
}

func equal(left, right any) bool {
	left, right = sameType(left, right)
	if runtime.Equal(left, right) {
		return true
	}

	leftText, ok := text(left).(string)

	return ok && leftText == text(right)
}

// sameType returns both values as numbers when one is a number and the other
// a string that holds one, and as they are otherwise.
func sameType(left, right any) (any, any) {
	if word, ok := left.(string); ok && isNumber(right) {
		return number(word), right
	}

	if word, ok := right.(string); ok && isNumber(left) {
		return left, number(word)
	}

	return left, right
}

// number returns the number word holds, or else word.
func number(word string) any {
	if integer, err := strconv.Atoi(word); err == nil {
		return integer
	}

	if float, err := strconv.ParseFloat(word, 64); err == nil {
		return float
	}

	return word
}

// text returns a string as is, a number or a bool as its text, and nil for
// any other value.
func text(value any) any {
	switch v := value.(type) {
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	}

	if isNumber(value) {
		return fmt.Sprint(value)
	}

	return nil
}

func isNumber(value any) bool {
	switch value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return true
	}

	return false
}

// call returns a call of the function name with arguments, at the first
// one's location so that errors still point into the expression.
func call(name string, arguments ...ast.Node) ast.Node {
	node := &ast.CallNode{
		Callee:    &ast.IdentifierNode{Value: name},
		Arguments: arguments,
	}
	node.SetLocation(arguments[0].Location())

	return node
}
