package patcher

import (
	"strings"

	"github.com/expr-lang/expr/ast"
)

const foldFunc = "__fold"

// FoldContains rewrites a contains b so that both sides are lower-cased when
// they are strings, which makes contains ignore case.
//
// The calls go to the function [FoldContains.Function] returns, which
// [github.com/SigNoz/baseplate.go/expr] registers with the patch.
type FoldContains struct{}

var _ ast.Visitor = FoldContains{}

// Visit rewrites node when it is a contains.
func (FoldContains) Visit(node *ast.Node) {
	binary, ok := (*node).(*ast.BinaryNode)
	if !ok || binary.Operator != "contains" {
		return
	}

	binary.Left = call(foldFunc, binary.Left)
	binary.Right = call(foldFunc, binary.Right)
}

// Function returns the name and the body of the function the rewritten
// calls go to. It returns a string in lower case, and any other value as is.
func (FoldContains) Function() (string, func(params ...any) (any, error)) {
	return foldFunc, fold
}

func fold(params ...any) (any, error) {
	if text, ok := params[0].(string); ok {
		return strings.ToLower(text), nil
	}

	return params[0], nil
}

// call returns a call of the function name with argument, at argument's
// location so that errors still point into the expression.
func call(name string, argument ast.Node) ast.Node {
	node := &ast.CallNode{Callee: &ast.IdentifierNode{Value: name}, Arguments: []ast.Node{argument}}
	node.SetLocation(argument.Location())

	return node
}
