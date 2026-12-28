package patcher

import (
	"fmt"
	"math"
	"strconv"

	"github.com/expr-lang/expr/ast"
)

const (
	scalarTextFunc = "__scalarText"
	numberLikeFunc = "__numberLike"
)

// CompareAsText rewrites a comparison with a string or bool literal so that
// a number or a bool on the other side is read as its text. In a list with a
// string or a bool in it, the literals are read as text too. The operators
// contains, startsWith, endsWith and matches always read a number or a bool
// as text.
//
// A number ordered against a string literal that holds a number, as in
// size > "9", is compared as a number instead, since as text "10" sorts
// before "9".
//
// The calls go to the functions [CompareAsText.Functions] returns, which
// [github.com/SigNoz/baseplate.go/expr] registers with the patch.
type CompareAsText struct{}

var _ ast.Visitor = CompareAsText{}

// Visit rewrites node when it is one of those comparisons.
func (CompareAsText) Visit(node *ast.Node) {
	binary, ok := (*node).(*ast.BinaryNode)
	if !ok {
		return
	}

	switch binary.Operator {
	case "==", "!=":
		switch {
		case isStringOrBool(binary.Right):
			binary.Left, binary.Right = call(scalarTextFunc, binary.Left), literalText(binary.Right)
		case isStringOrBool(binary.Left):
			binary.Left, binary.Right = literalText(binary.Left), call(scalarTextFunc, binary.Right)
		}
	case "<", "<=", ">", ">=":
		if literal, ok := binary.Right.(*ast.StringNode); ok {
			binary.Left, binary.Right = orderAsText(binary.Left, literal)
		} else if literal, ok := binary.Left.(*ast.StringNode); ok {
			binary.Right, binary.Left = orderAsText(binary.Right, literal)
		}
	case "in":
		if list, ok := binary.Right.(*ast.ArrayNode); ok {
			if texts := listTexts(list); texts != nil {
				binary.Left, binary.Right = call(scalarTextFunc, binary.Left), texts
			}
		}
	case "contains", "startsWith", "endsWith":
		binary.Left, binary.Right = call(scalarTextFunc, binary.Left), call(scalarTextFunc, binary.Right)
	case "matches":
		// The pattern stays as written, so that it is compiled once.
		binary.Left = call(scalarTextFunc, binary.Left)
	}
}

// Functions returns the bodies of the functions the rewritten calls go to, by
// name.
func (CompareAsText) Functions() map[string]func(params ...any) (any, error) {
	return map[string]func(params ...any) (any, error){
		scalarTextFunc: scalarText,
		numberLikeFunc: numberLike,
	}
}

// orderAsText returns the two sides of an ordering of value and literal.
func orderAsText(value ast.Node, literal *ast.StringNode) (ast.Node, ast.Node) {
	if _, ok := parseNumber(literal.Value); ok {
		return value, call(numberLikeFunc, literal, value)
	}

	return call(scalarTextFunc, value), literal
}

// listTexts returns list with its literals as strings, or nil when it holds
// something else or only numbers.
func listTexts(list *ast.ArrayNode) ast.Node {
	texts := make([]ast.Node, 0, len(list.Nodes))
	onlyNumbers := true

	for _, node := range list.Nodes {
		text := literalText(node)
		if text == nil {
			return nil
		}

		texts = append(texts, text)
		onlyNumbers = onlyNumbers && isNumber(node)
	}

	if onlyNumbers {
		return nil
	}

	node := &ast.ArrayNode{Nodes: texts}
	node.SetLocation(list.Location())

	return node
}

func isStringOrBool(node ast.Node) bool {
	switch node.(type) {
	case *ast.StringNode, *ast.BoolNode:
		return true
	}

	return false
}

// literalText returns a literal as a string literal, or nil when node isn't
// one.
func literalText(node ast.Node) ast.Node {
	var text string

	switch n := node.(type) {
	case *ast.StringNode:
		return n
	case *ast.BoolNode:
		text = strconv.FormatBool(n.Value)
	case *ast.IntegerNode:
		text = strconv.Itoa(n.Value)
	case *ast.FloatNode:
		text = formatFloat(n.Value, 64)
	case *ast.UnaryNode:
		number, ok := literalText(n.Node).(*ast.StringNode)
		if !ok || !isNumber(node) {
			return nil
		}

		text = number.Value
		if n.Operator == "-" {
			text = "-" + text
		}
	default:
		return nil
	}

	literal := &ast.StringNode{Value: text}
	literal.SetLocation(node.Location())

	return literal
}

func scalarText(params ...any) (any, error) {
	switch value := params[0].(type) {
	case float32:
		return formatFloat(float64(value), 32), nil
	case float64:
		return formatFloat(value, 64), nil
	case bool:
		return strconv.FormatBool(value), nil
	}

	if isNumberValue(params[0]) {
		return fmt.Sprint(params[0]), nil
	}

	return params[0], nil
}

// formatFloat writes value in plain digits, as in 1000000, and with an
// exponent only when it is below 1e-6 or from 1e21 up.
func formatFloat(value float64, bits int) string {
	if size := math.Abs(value); size == 0 || (size >= 1e-6 && size < 1e21) {
		return strconv.FormatFloat(value, 'f', -1, bits)
	}

	return strconv.FormatFloat(value, 'g', -1, bits)
}

// numberLike returns the string params[0] as a number when params[1] is a
// number, and as is otherwise.
func numberLike(params ...any) (any, error) {
	if !isNumberValue(params[1]) {
		return params[0], nil
	}

	return number(params[0])
}

func isNumberValue(value any) bool {
	switch value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return true
	}

	return false
}
