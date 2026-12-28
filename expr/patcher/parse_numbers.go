package patcher

import (
	"slices"
	"strconv"

	"github.com/expr-lang/expr/ast"
)

const numberFunc = "__number"

// ParseNumbers rewrites a comparison with a number literal, or in with a
// list of them, so that a string holding a number on the other side is read
// as that number.
//
// The calls go to the function [ParseNumbers.Function] returns, which
// [github.com/SigNoz/baseplate.go/expr] registers with the patch.
type ParseNumbers struct{}

var _ ast.Visitor = ParseNumbers{}

// Visit rewrites node when it is a comparison with a number literal.
func (ParseNumbers) Visit(node *ast.Node) {
	binary, ok := (*node).(*ast.BinaryNode)
	if !ok {
		return
	}

	switch binary.Operator {
	case "==", "!=", "<", "<=", ">", ">=":
		switch {
		case isNumber(binary.Right):
			binary.Left = call(numberFunc, binary.Left)
		case isNumber(binary.Left):
			binary.Right = call(numberFunc, binary.Right)
		}
	case "in":
		list, ok := binary.Right.(*ast.ArrayNode)
		if ok && len(list.Nodes) > 0 && !slices.ContainsFunc(list.Nodes, func(n ast.Node) bool { return !isNumber(n) }) {
			binary.Left = call(numberFunc, binary.Left)
		}
	}
}

// Function returns the name and the body of the function the rewritten
// calls go to. It returns the number a string holds, and any other value as
// is.
func (ParseNumbers) Function() (string, func(params ...any) (any, error)) {
	return numberFunc, number
}

func isNumber(node ast.Node) bool {
	switch n := node.(type) {
	case *ast.IntegerNode, *ast.FloatNode:
		return true
	case *ast.UnaryNode:
		return (n.Operator == "-" || n.Operator == "+") && isNumber(n.Node)
	}

	return false
}

func number(params ...any) (any, error) {
	if text, ok := params[0].(string); ok {
		if parsed, ok := parseNumber(text); ok {
			return parsed, nil
		}
	}

	return params[0], nil
}

// parseNumber returns the int or else the float64 that text holds.
func parseNumber(text string) (any, bool) {
	if integer, err := strconv.Atoi(text); err == nil {
		return integer, true
	}

	if float, err := strconv.ParseFloat(text, 64); err == nil {
		return float, true
	}

	return nil, false
}
