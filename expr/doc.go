// Package expr compiles and runs [github.com/expr-lang/expr] expressions,
// with SQL-style aliases for its operators.
//
// # Language
//
// The language is expr's, with these aliases added:
//
//	env = "prod" AND region IN ["eu", "us"]
//	NOT (service.name CONTAINS "test") OR host REGEXP "^web-"
//
// AND, OR, NOT, IN and CONTAINS are expr's and, or, not, in and contains,
// REGEXP and regexp are matches, and = is ==. After a name, EXISTS or exists
// is != nil and NOT EXISTS is == nil. Every expr operator and builtin works
// too. The aliases are all upper case or all lower case, so "And" is an
// error, and NOT binds tighter than =, so NOT (a = b) and NOT (a EXISTS)
// need their parentheses. Text in quotes and member names, as in
// attributes.regexp, are never respelled, and neither is the = of let x = 1.
//
// [Env.CaseInsensitiveContains] makes CONTAINS ignore case.
//
// [Env.ParseNumbers] lets a number literal match a string holding that
// number.
//
// [Env.CompareAsText] lets a string literal match a number or a bool.
//
// [Env.UncomparableAsFalse] makes a comparison on a missing name, or on
// values that can't be compared, false instead of failing the run.
//
// [Env.FlatKeys] names maps whose keys hold dots, such as OpenTelemetry
// attributes, so that resource.service.name reads the key "service.name".
//
// # Untyped, TypedDynamic and TypedStatic
//
// An [Env] says when names get their types. [Untyped] never types them.
// [TypedDynamic] types them when the program runs, from the variables it
// runs with. [TypedStatic] types them when the program compiles, from
// variables declared as a struct. When the types fit, as in value = "92",
// all three give the same result. They differ in which names exist, when a
// type error shows and how a missing value reads. With the variables
// {"value": "92"}, declared for TypedStatic as
// struct{ Value string `expr:"value"` }:
//
//	expression           Untyped                  TypedDynamic                TypedStatic
//	value > 80           run error: string > int  type error: string and int  compile error: string and int
//	cluster.name = "c1"  run error: no cluster    false                       compile error: unknown name
//	plan                 false                    error: the result is nil    compile error: unknown name
//
// An Untyped program is compiled once and knows no types until it runs,
// so a mistake shows as [CodeRunFailed], a.b fails when a is missing, and a
// nil result is false.
//
// A TypedDynamic program is typed against the top-level types of the
// variables it runs with, compiled once for each set of those types, so a
// mistake shows as [CodeTypeInvalid] when it runs. Member access is
// nil-safe: a.b is nil when a is missing or isn't a map. A nil result is an
// error. [Nest] turns flat dotted keys into the nested maps a TypedDynamic
// program reads.
//
// A TypedStatic program is compiled once against the declared variables,
// so an unknown name, a misspelled field or a wrong type is a compile error.
// A missing key of a map or any value, such as a field of parsed JSON, is
// nil. A nil result is an error.
//
// # Limits
//
// [Env.LimitNesting], [Env.LimitPattern], [Env.LimitNodes] and
// [Env.LimitMemory] bound what a program can cost: how deep list functions
// nest, how long a REGEXP pattern is, how many nodes the program has and
// how much it allocates in a run. Each limit is unset by default.
//
// # Schema, references and values
//
// [Env.Schema] describes an Env's names for a client, such as an editor
// that checks expressions as they are typed or a docs page: the declared
// vars of a TypedStatic Env, as expr's docgen describes them, and the
// limits programs compile with.
//
// [Program.References] lists the variables an expression reads, as paths
// such as tls.version. [Program.ReferenceValues] runs each of them with a
// set of variables and returns their values as text, to show what an
// expression saw when it didn't match.
//
// # Patches
//
// [Env.Patch] adds a caller's own rewrite of the syntax tree, such as
// reading body.x from a parsed copy of the body. A patch is a
// [github.com/expr-lang/expr/ast.Visitor], and the patches the package
// applies itself are in [github.com/SigNoz/baseplate.go/expr/patcher].
//
// # Usage
//
// Compile once and run as often as needed; a [Program] is safe for
// concurrent use:
//
//	program, err := expr.Compile(`env = "prod" AND region IN ["eu"]`, expr.TypedDynamic())
//	if err != nil {
//		return err
//	}
//
//	env, _ := expr.Nest(flat)
//	matched, err := program.Bool(env)
//
// [Compile] is for expressions whose result is a bool, and [CompileValue]
// for any value.
//
// # Errors
//
// Every error is a [github.com/SigNoz/baseplate.go/errors.TypeInvalidInput]
// error with one of the package's codes, such as [CodeSyntaxInvalid] or
// [CodeTypeInvalid], and a one-line message. An error at a place in the
// expression wraps an [*PositionError] with its offsets, line and column in the
// text as written:
//
//	if position, ok := errors.AsType[*expr.PositionError](err); ok {
//		fmt.Println(position.Line, position.Column)
//	}
//
// The error's text ends with the line and a caret under the error, as expr
// prints it.
package expr
