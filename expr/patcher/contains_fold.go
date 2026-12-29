package patcher

import (
	"reflect"
	"strings"

	"github.com/expr-lang/expr/ast"
)

const lowerFunc = "__lower"

// ContainsFold rewrites a contains b so that both sides are
// lower-cased, which makes contains ignore case. A contains with a side that
// is known not to be a string stays as written, so it is still a type error.
//
// Comparing in lower case is narrower than the folding of
// [strings.EqualFold]: a few letters with more than one lower-case form,
// such as the Greek sigma, don't match each other.
//
// The calls go to the function [ContainsFold.Function] returns,
// which [github.com/SigNoz/baseplate.go/expr] registers with the patch.
type ContainsFold struct{}

var _ ast.Visitor = ContainsFold{}

// Visit rewrites node when it is a contains.
func (ContainsFold) Visit(node *ast.Node) {
	binary, ok := (*node).(*ast.BinaryNode)
	if !ok || binary.Operator != "contains" {
		return
	}

	if !maybeString(binary.Left) || !maybeString(binary.Right) {
		return
	}

	binary.Left = lowered(binary.Left)
	binary.Right = lowered(binary.Right)
}

// Function returns the name and the body of the function the rewritten
// calls go to. It returns a string, or the string a pointer points to, in
// lower case, and any other value as is.
func (ContainsFold) Function() (string, func(params ...any) (any, error)) {
	return lowerFunc, lower
}

func lower(params ...any) (any, error) {
	switch text := params[0].(type) {
	case string:
		return strings.ToLower(text), nil
	case *string:
		if text != nil {
			return strings.ToLower(*text), nil
		}
	}

	return params[0], nil
}

// maybeString reports whether node is a string, a pointer to one or of
// unknown type.
func maybeString(node ast.Node) bool {
	t := node.Type()
	if t == nil {
		return true
	}

	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	return t.Kind() == reflect.String || t.Kind() == reflect.Interface
}

// lowered returns node in lower case: a literal as a literal, and anything
// else as a call at node's location, so errors still point into the
// expression.
func lowered(node ast.Node) ast.Node {
	var result ast.Node = &ast.CallNode{
		Callee:    &ast.IdentifierNode{Value: lowerFunc},
		Arguments: []ast.Node{node},
	}

	if literal, ok := node.(*ast.StringNode); ok {
		result = &ast.StringNode{Value: strings.ToLower(literal.Value)}
	}

	result.SetLocation(node.Location())

	return result
}
