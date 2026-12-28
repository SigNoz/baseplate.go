package patcher

import (
	"strings"

	"github.com/expr-lang/expr/ast"
)

const lowerFunc = "__lower"

// CaseInsensitiveContains rewrites a contains b so that both sides are
// lower-cased when they are strings, which makes contains ignore case.
//
// The calls go to the function [CaseInsensitiveContains.Function] returns,
// which [github.com/SigNoz/baseplate.go/expr] registers with the patch.
type CaseInsensitiveContains struct{}

var _ ast.Visitor = CaseInsensitiveContains{}

// Visit rewrites node when it is a contains.
func (CaseInsensitiveContains) Visit(node *ast.Node) {
	binary, ok := (*node).(*ast.BinaryNode)
	if !ok || binary.Operator != "contains" {
		return
	}

	binary.Left = call(lowerFunc, binary.Left)
	binary.Right = call(lowerFunc, binary.Right)
}

// Function returns the name and the body of the function the rewritten
// calls go to. It returns a string in lower case, and any other value as is.
func (CaseInsensitiveContains) Function() (string, func(params ...any) (any, error)) {
	return lowerFunc, lower
}

func lower(params ...any) (any, error) {
	if text, ok := params[0].(string); ok {
		return strings.ToLower(text), nil
	}

	return params[0], nil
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
