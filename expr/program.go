package expr

import (
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	exprlang "github.com/expr-lang/expr"
	"github.com/expr-lang/expr/ast"
	"github.com/expr-lang/expr/checker"
	"github.com/expr-lang/expr/compiler"
	"github.com/expr-lang/expr/conf"
	"github.com/expr-lang/expr/file"
	"github.com/expr-lang/expr/optimizer"
	"github.com/expr-lang/expr/parser"
	"github.com/expr-lang/expr/vm"

	"github.com/SigNoz/baseplate.go/errors"
	"github.com/SigNoz/baseplate.go/expr/patcher"
)

// maxShapes caps the programs a [TypedDynamic] program keeps, one per set of
// top-level variable types. Past it, programs are compiled on every run.
const maxShapes = 64

// Program is a compiled expression. It is safe for concurrent use.
type Program struct {
	source  *source
	env     Env
	boolean bool

	program *vm.Program // Untyped and TypedStatic.

	references []string
	values     struct {
		once     sync.Once
		programs map[string]*Program
	}

	names    []string // TypedDynamic: the top-level names the expression references, sorted.
	allNames bool     // TypedDynamic: $env or a caller's patch may read any name, so every name counts.
	shapes   sync.Map
	count    atomic.Int64 // TypedDynamic: the slots taken in shapes, at most maxShapes.
}

// Compile compiles an expression whose result is a bool.
//
// It returns a [github.com/SigNoz/baseplate.go/errors.TypeInvalidInput]
// error with [CodeSyntaxInvalid] when src doesn't parse,
// [CodeNodesExceeded] when it has too many nodes, [CodeTypeInvalid] for
// a type error and [CodeResultNotBool] when its result is known not to be a
// bool. An error at a place in src wraps a [*PositionError].
func Compile(src string, env Env) (*Program, error) {
	return compile(src, env, true)
}

// CompileValue compiles an expression whose result can be any value. It
// returns the errors [Compile] does, except [CodeResultNotBool].
func CompileValue(src string, env Env) (*Program, error) {
	return compile(src, env, false)
}

// Source returns the expression as it was written.
func (p *Program) Source() string {
	return p.source.text
}

// References returns the variables the expression reads, sorted, as paths
// such as tls.version or headers["content-type"]. A key that is a plain
// name is written with a dot, so headers["server"] gives headers.server. A
// path stops where the expression stops naming members by string, so
// json.items[0].ok gives json.items. A read through $env gives the
// variable's path, so $env.status_code gives status_code.
func (p *Program) References() []string {
	return slices.Clone(p.references)
}

// ReferenceValues runs each of [Program.References] with vars and returns
// its value as text, at most 256 characters, to show what an expression
// saw. Strings are as they are, nil is "nil", lists, maps and structs are
// JSON, or their type when JSON can't encode them, as with a map that
// holds itself, and other values are formatted as Go formats them. A
// reference that fails to compile or run is left out.
func (p *Program) ReferenceValues(vars any) map[string]string {
	p.values.once.Do(func() {
		p.values.programs = map[string]*Program{}

		for _, reference := range p.references {
			if program, err := CompileValue(reference, p.env); err == nil {
				p.values.programs[reference] = program
			}
		}
	})

	values := map[string]string{}

	for reference, program := range p.values.programs {
		if value, err := program.Run(vars); err == nil {
			values[reference] = stringify(value)
		}
	}

	return values
}

// Node returns the syntax tree the program runs, to translate it to another
// language. It is typed and patched, by [Env.Patch], by
// [patcher.ContainsFold] with [Env.ContainsFold], and by
// [patcher.NilSafeTyped]. It is also optimized by expr-lang, which changes
// when a program fails: x or true is true even where x fails. Each call
// builds a new tree, so the caller may change it.
//
// It returns a [github.com/SigNoz/baseplate.go/errors.TypeUnsupported] error
// with [CodeEnvNotStatic] unless the Env is [TypedStatic], since only then
// is the tree the same for every run.
func (p *Program) Node() (ast.Node, error) {
	if !p.env.static {
		return nil, errors.New(errors.TypeUnsupported, CodeEnvNotStatic, "program has no fixed syntax tree, expected one compiled with TypedStatic")
	}

	tree, err := p.check(p.config(nil))
	if err != nil {
		return nil, err
	}

	return tree.Node, nil
}

// Bool runs the program with vars and returns its bool result. A [TypedDynamic]
// program takes a map[string]any, such as one from [Nest].
//
// It returns a [github.com/SigNoz/baseplate.go/errors.TypeInvalidInput]
// error with [CodeRunFailed] when the run fails and [CodeResultNotBool]
// when the result isn't a bool. A [TypedDynamic] program can also return the
// errors of [Compile], since it is typed against vars.
func (p *Program) Bool(vars any) (bool, error) {
	out, err := p.Run(vars)
	if err != nil {
		return false, err
	}

	result, ok := out.(bool)
	if !ok {
		return false, errors.Newf(errors.TypeInvalidInput, CodeResultNotBool, "result is %T (%v), expected bool", out, out)
	}

	return result, nil
}

// Run runs the program with vars and returns its result. It returns the
// errors [Program.Bool] does, except [CodeResultNotBool].
func (p *Program) Run(vars any) (any, error) {
	program := p.program

	if p.env.static && reflect.TypeOf(vars) != reflect.TypeOf(p.env.vars) {
		return nil, errors.Newf(errors.TypeInvalidInput, CodeRunFailed, "vars are %T, expected %T", vars, p.env.vars)
	}

	if p.env.dynamic {
		byName, ok := vars.(map[string]any)
		if !ok {
			return nil, errors.Newf(errors.TypeInvalidInput, CodeRunFailed, "vars are %T, expected map[string]any", vars)
		}

		var err error

		program, err = p.programFor(byName)
		if err != nil {
			return nil, err
		}
	}

	machine := vm.VM{MemoryBudget: p.env.memory}

	out, err := machine.Run(program, vars)
	if err != nil {
		code := CodeRunFailed
		if strings.Contains(err.Error(), "memory budget exceeded") {
			code = CodeMemoryExceeded
		}

		return nil, p.source.positionError(err, code)
	}

	return out, nil
}

// programFor returns the program typed against the top-level types of
// vars, compiling it on first use.
func (p *Program) programFor(vars map[string]any) (*vm.Program, error) {
	key := p.shape(vars)
	if cached, ok := p.shapes.Load(key); ok {
		program, _ := cached.(*vm.Program)

		return program, nil
	}

	program, err := p.build(vars)
	if err != nil {
		return nil, err
	}

	// A slot is taken before the program is stored and given back when the
	// cache is full or another run stored the shape first, so concurrent
	// runs never cache more than maxShapes programs.
	if p.count.Add(1) > maxShapes {
		p.count.Add(-1)

		return program, nil
	}

	if _, loaded := p.shapes.LoadOrStore(key, program); loaded {
		p.count.Add(-1)
	}

	return program, nil
}

// shape is the top-level types, in vars, of the names the expression
// references: absent, nil or the value's type.
func (p *Program) shape(vars map[string]any) string {
	names := p.names
	if p.allNames {
		names = slices.Sorted(func(yield func(string) bool) {
			for name := range vars {
				if !yield(name) {
					return
				}
			}
		})
	}

	var key []byte
	for _, name := range names {
		key = append(key, name...)

		value, ok := vars[name]

		switch {
		case !ok:
			key = append(key, "\x00-"...)
		case value == nil:
			key = append(key, "\x00nil"...)
		default:
			t := reflect.TypeOf(value)
			key = append(key, "\x00"+t.PkgPath()+"\x00"+t.String()...)
		}

		key = append(key, '\x01')
	}

	return string(key)
}

// build compiles the expr-lang text as expr-lang's Compile does. Only
// a [TypedDynamic] program passes vars.
func (p *Program) build(vars map[string]any) (*vm.Program, error) {
	config := p.config(vars)

	tree, err := p.check(config)
	if err != nil {
		return nil, err
	}

	// A typed program is checked for a bool result but not cast to one, so a
	// nil result stays an error.
	if p.env.dynamic || p.env.static {
		config.Expect = reflect.Invalid
	}

	program, err := compiler.Compile(tree, config)
	if err != nil {
		return nil, p.source.positionError(err, CodeTypeInvalid)
	}

	return program, nil
}

// config is the expr-lang configuration the program is checked with.
func (p *Program) config(vars map[string]any) *conf.Config {
	var options []exprlang.Option

	switch {
	case p.env.static:
		options = append(options, exprlang.Env(p.env.vars))
	case p.env.dynamic:
		options = append(options, exprlang.Env(vars), exprlang.AllowUndefinedVariables())
	default:
		options = append(options, exprlang.AllowUndefinedVariables())
	}

	for _, patch := range p.env.patches {
		options = append(options, exprlang.Patch(patch))
	}

	if p.env.containsFold {
		contains := patcher.ContainsFold{}
		name, function := contains.Function()
		options = append(options, exprlang.Function(name, function), exprlang.Patch(contains))
	}

	switch {
	case p.env.static:
		nilSafe := patcher.NilSafeTyped{}
		name, function := nilSafe.Function()
		options = append(options, exprlang.Function(name, function), exprlang.Patch(nilSafe))
	case p.env.dynamic:
		nilSafe := patcher.NilSafe{}
		name, function := nilSafe.Function()
		options = append(options, exprlang.Function(name, function), exprlang.Patch(nilSafe))
	}

	if p.boolean {
		options = append(options, exprlang.AsBool())
	}

	if p.env.nodes > 0 {
		options = append(options, exprlang.MaxNodes(p.env.nodes))
	}

	config := conf.CreateNew()
	for _, option := range options {
		option(config)
	}

	for name := range config.Disabled {
		delete(config.Builtins, name)
	}

	config.Check()

	return config
}

// check parses the expr-lang text, then patches, types and optimizes its
// tree.
func (p *Program) check(config *conf.Config) (*parser.Tree, error) {
	tree, err := parser.ParseWithConfig(p.source.exprlang, config)
	if err != nil {
		return nil, p.parseError(err)
	}

	if _, err := new(checker.Checker).PatchAndCheck(tree, config); err != nil {
		if _, ok := errors.AsType[*file.Error](err); !ok {
			// The checker reports a result of the wrong kind without a position.
			return nil, errors.New(errors.TypeInvalidInput, CodeResultNotBool, err.Error())
		}

		if p.env.static {
			if named := nameError(tree, err, p.source); named != nil {
				return nil, named
			}
		}

		return nil, p.source.positionError(err, CodeTypeInvalid)
	}

	if config.Optimize {
		if err := optimizer.Optimize(&tree.Node, config); err != nil {
			if fileError, ok := errors.AsType[*file.Error](err); ok {
				err = fileError.Bind(tree.Source)
			}

			return nil, p.source.positionError(err, CodeTypeInvalid)
		}
	}

	return tree, nil
}

// parseError gives an error from the parser its code.
func (p *Program) parseError(err error) error {
	if strings.Contains(err.Error(), "exceeds maximum allowed nodes") {
		return p.source.positionError(err, CodeNodesExceeded)
	}

	return p.source.positionError(err, CodeSyntaxInvalid)
}

func compile(text string, env Env, boolean bool) (*Program, error) {
	if env.varsErr != nil {
		return nil, env.varsErr
	}

	s, err := newSource(text)
	if err != nil {
		return nil, err
	}

	p := &Program{
		source:  s,
		env:     env,
		boolean: boolean,
	}

	config := conf.CreateNew()
	if env.nodes > 0 {
		exprlang.MaxNodes(env.nodes)(config)
	}

	tree, err := parser.ParseWithConfig(s.exprlang, config)
	if err != nil {
		return nil, p.parseError(err)
	}

	if err := lint(tree, env, s); err != nil {
		return nil, err
	}

	p.references = references(tree)

	if !env.dynamic {
		p.program, err = p.build(nil)
		if err != nil {
			return nil, err
		}

		return p, nil
	}

	p.allNames = len(env.patches) > 0

	visit(&tree.Node, func(node *ast.Node) {
		switch n := (*node).(type) {
		case *ast.IdentifierNode:
			p.allNames = p.allNames || n.Value == "$env"
			p.names = append(p.names, n.Value)
		case *ast.BuiltinNode:
			p.names = append(p.names, n.Name)
		}
	})

	slices.Sort(p.names)
	p.names = slices.Compact(p.names)

	if _, err := p.programFor(map[string]any{}); err != nil {
		return nil, err
	}

	return p, nil
}
