package clickhouse

import (
	"maps"
	"math"
	"regexp/syntax"
	"slices"
	"unicode"

	"github.com/expr-lang/expr/ast"

	"github.com/SigNoz/baseplate.go/expr"
	"github.com/SigNoz/baseplate.go/expr/patcher"
	"github.com/SigNoz/baseplate.go/expr2sql"
)

// maxFloatInteger is where float64 stops holding every integer.
const maxFloatInteger = 1 << 53

// mirrored maps each comparison to the one that gives the same result with
// its sides swapped.
var mirrored = map[string]string{
	"==": "==",
	"!=": "!=",
	"<":  ">",
	"<=": ">=",
	">":  "<",
	">=": "<=",
}

// Compiler compiles programs to ClickHouse conditions. Create one with
// [New]. It is safe for concurrent use when its columns are.
type Compiler struct {
	columns expr2sql.Columns
}

var _ expr2sql.Compiler = (*Compiler)(nil)

// New returns a Compiler for programs whose fields are stored in columns.
func New(columns expr2sql.Columns) *Compiler {
	return &Compiler{columns: columns}
}

// Compile returns a condition that finds every row program matches. It
// returns the error of [expr.Program.Node] when program isn't compiled with
// [expr.TypedStatic].
func (c *Compiler) Compile(program *expr.Program) (expr2sql.Condition, error) {
	node, err := program.Node()
	if err != nil {
		return expr2sql.Condition{}, err
	}

	matches := c.outcome(node).yes

	return expr2sql.Condition{
		Fragment: matches.fragment,
		Exact:    matches.exact,
	}, nil
}

func (c *Compiler) outcome(node ast.Node) outcome {
	switch n := node.(type) {
	case *ast.BoolNode:
		if n.Value {
			return decided(always)
		}

		return decided(never)
	case *ast.UnaryNode:
		if n.Operator == "not" || n.Operator == "!" {
			return c.outcome(n.Node).not()
		}
	case *ast.BinaryNode:
		return c.binary(n)
	case *ast.IdentifierNode, *ast.MemberNode, *ast.CallNode, *ast.ChainNode:
		if f, ok := c.field(n); ok {
			return f.isTrue()
		}
	}

	return unknown
}

func (c *Compiler) binary(node *ast.BinaryNode) outcome {
	switch node.Operator {
	case "and", "&&":
		return c.outcome(node.Left).and(c.outcome(node.Right))
	case "or", "||":
		return c.outcome(node.Left).or(c.outcome(node.Right))
	case "in":
		return c.in(node)
	case "contains":
		return c.contains(node)
	case "matches":
		return c.matches(node)
	case "==", "!=", "<", "<=", ">", ">=":
		return c.compare(node)
	}

	return unknown
}

func (c *Compiler) compare(node *ast.BinaryNode) outcome {
	operator := node.Operator
	f, ok := c.field(node.Left)
	value, literal := literalOf(node.Right)

	if !ok {
		operator = mirrored[operator]
		f, ok = c.field(node.Right)
		value, literal = literalOf(node.Left)
	}

	if !ok || !literal {
		return unknown
	}

	switch operator {
	case "==":
		return f.equals(value)
	case "!=":
		return f.equals(value).not()
	}

	return f.compare(operator, value)
}

func (c *Compiler) in(node *ast.BinaryNode) outcome {
	f, ok := c.field(node.Left)
	if !ok {
		return unknown
	}

	if constant, ok := node.Right.(*ast.ConstantNode); ok {
		if set, ok := constant.Value.(map[string]struct{}); ok {
			return f.inSet(slices.Sorted(maps.Keys(set)))
		}
	}

	values, ok := listOf(node.Right)
	if !ok {
		return unknown
	}

	return f.in(values)
}

func (c *Compiler) contains(node *ast.BinaryNode) outcome {
	left, folded := unfold(node.Left)
	f, ok := c.field(left)
	text, literal := node.Right.(*ast.StringNode)

	if !ok || !literal {
		return unknown
	}

	if !folded {
		return f.test("position(", ", ?) > 0", text.Value)
	}

	if !isASCII(text.Value) {
		return unknown
	}

	// The dotted capital I and the Kelvin sign are the letters outside ASCII
	// that Go lower-cases to an ASCII one. ClickHouse's lower leaves them and
	// its lowerUTF8 gives the first a second character.
	return f.test("position(lower(replaceAll(replaceAll(", ", '\u0130', 'i'), '\u212a', 'k')), ?) > 0", text.Value)
}

func (c *Compiler) matches(node *ast.BinaryNode) outcome {
	f, ok := c.field(node.Left)
	pattern, literal := node.Right.(*ast.StringNode)

	if !ok || !literal {
		return unknown
	}

	// Printing the parsed pattern spells out what ClickHouse reads another
	// way, such as whether a dot matches a newline, or can't read, such as
	// the newer names of character classes.
	parsed, err := syntax.Parse(pattern.Value, syntax.Perl)
	if err != nil {
		return unknown
	}

	return f.test("match(", ", ?)", parsed.String()).orInvalidUTF8(f)
}

// field returns the field node names, when the columns know it.
func (c *Compiler) field(node ast.Node) (field, bool) {
	path, t, ok := fieldPath(node)
	if !ok || !isPlain(t) {
		return field{}, false
	}

	columns := c.columns(path)
	if len(columns) == 0 {
		return field{}, false
	}

	for _, column := range columns {
		if column.Kind == (expr2sql.Kind{}) {
			return field{}, false
		}
	}

	return field{columns: columns}, true
}

// unfold returns the operand that [patcher.ContainsFold] lower-cased, or
// node itself when it didn't.
func unfold(node ast.Node) (ast.Node, bool) {
	name, _ := patcher.ContainsFold{}.Function()

	arguments, ok := callOf(node, name)
	if !ok || len(arguments) != 1 {
		return node, false
	}

	return arguments[0], true
}

// callOf returns the arguments node calls the function name with, when it
// does.
func callOf(node ast.Node, name string) ([]ast.Node, bool) {
	call, ok := node.(*ast.CallNode)
	if !ok {
		return nil, false
	}

	callee, ok := call.Callee.(*ast.IdentifierNode)
	if !ok || callee.Value != name {
		return nil, false
	}

	return call.Arguments, true
}

// listOf returns the values of a list of literals, which expr's optimizer
// makes a constant of unless the list is empty or has a nil. It makes a set
// of integers when the field is an int.
func listOf(node ast.Node) ([]any, bool) {
	var elements []any

	switch n := node.(type) {
	case *ast.ArrayNode:
		for _, element := range n.Nodes {
			value, ok := literalOf(element)
			if !ok {
				return nil, false
			}

			elements = append(elements, value)
		}

		return elements, true
	case *ast.ConstantNode:
		switch list := n.Value.(type) {
		case []any:
			elements = list
		case map[int]struct{}:
			for _, element := range slices.Sorted(maps.Keys(list)) {
				elements = append(elements, element)
			}
		default:
			return nil, false
		}
	default:
		return nil, false
	}

	values := make([]any, 0, len(elements))

	for _, element := range elements {
		value, ok := literal(element)
		if !ok {
			return nil, false
		}

		values = append(values, value)
	}

	return values, true
}

func literalOf(node ast.Node) (any, bool) {
	switch n := node.(type) {
	case *ast.NilNode:
		return nil, true
	case *ast.BoolNode:
		return n.Value, true
	case *ast.StringNode:
		return n.Value, true
	case *ast.IntegerNode:
		return literal(n.Value)
	case *ast.FloatNode:
		return literal(n.Value)
	}

	return nil, false
}

// literal returns value as an argument, unless it is a number that a
// Float64 column can't tell from the next one.
func literal(value any) (any, bool) {
	switch number := value.(type) {
	case int:
		return int64(number), number > -maxFloatInteger && number < maxFloatInteger
	case float64:
		return number, math.Abs(number) < maxFloatInteger
	}

	return value, true
}

func isASCII(text string) bool {
	return !slices.ContainsFunc([]byte(text), func(b byte) bool {
		return b > unicode.MaxASCII
	})
}
