package patcher

import (
	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/vm/runtime"
)

const (
	compareFunc = "__compare"
	inFunc      = "__in"
	textFunc    = "__text"
)

// UncomparableAsFalse rewrites <, <=, > and >= to be false, instead of failing
// the run, when the two values can't be ordered, such as a missing name or a
// word and a number. It does the same for in when the value can't be looked
// up in the right side, such as a number in a list of strings. It also makes
// contains, startsWith, endsWith and matches false on a value that isn't a
// string. Comparisons it rewrites are no longer type-checked.
//
// The calls go to the functions [UncomparableAsFalse.Functions] returns, which
// [github.com/SigNoz/baseplate.go/expr] registers with the patch.
type UncomparableAsFalse struct{}

var _ ast.Visitor = UncomparableAsFalse{}

// Visit rewrites node when it is one of those comparisons.
func (UncomparableAsFalse) Visit(node *ast.Node) {
	binary, ok := (*node).(*ast.BinaryNode)
	if !ok {
		return
	}

	switch binary.Operator {
	case "<", "<=", ">", ">=":
		operator := &ast.StringNode{Value: binary.Operator}
		operator.SetLocation(binary.Location())
		ast.Patch(node, &ast.CallNode{
			Callee:    &ast.IdentifierNode{Value: compareFunc},
			Arguments: []ast.Node{operator, binary.Left, binary.Right},
		})
	case "in":
		ast.Patch(node, call(inFunc, binary.Left, binary.Right))
	case "contains", "startsWith", "endsWith":
		binary.Left = text(binary.Left)
		binary.Right = text(binary.Right)
	case "matches":
		// The pattern stays as written, so that it is compiled once.
		binary.Left = text(binary.Left)
	}
}

// Functions returns the bodies of the functions the rewritten calls go to, by
// name.
func (UncomparableAsFalse) Functions() map[string]func(params ...any) (any, error) {
	return map[string]func(params ...any) (any, error){
		compareFunc: compare,
		inFunc:      in,
		textFunc:    textOrNil,
	}
}

// text wraps node in a call that yields nil unless node is a string. Wrapping
// twice would change nothing, so a wrapped node is returned as is.
func text(node ast.Node) ast.Node {
	if wrapped, ok := node.(*ast.CallNode); ok {
		if callee, ok := wrapped.Callee.(*ast.IdentifierNode); ok && callee.Value == textFunc {
			return node
		}
	}

	return call(textFunc, node)
}

func textOrNil(params ...any) (any, error) {
	if value, ok := params[0].(string); ok {
		return value, nil
	}

	return nil, nil
}

func compare(params ...any) (result any, err error) {
	// The runtime panics on values it can't order.
	defer func() {
		if recover() != nil {
			result, err = false, nil
		}
	}()

	operator, _ := params[0].(string)
	switch operator {
	case "<":
		return runtime.Less(params[1], params[2]), nil
	case "<=":
		return runtime.LessOrEqual(params[1], params[2]), nil
	case ">":
		return runtime.More(params[1], params[2]), nil
	}

	return runtime.MoreOrEqual(params[1], params[2]), nil
}

func in(params ...any) (result any, err error) {
	// The runtime panics on a value it can't look up.
	defer func() {
		if recover() != nil {
			result, err = false, nil
		}
	}()

	return runtime.In(params[0], params[1]), nil
}
