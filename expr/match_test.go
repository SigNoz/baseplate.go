package expr_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/SigNoz/baseplate.go/expr"
)

func TestEnvCaseInsensitiveContains(t *testing.T) {
	testCases := []struct {
		name           string
		env            expr.Env
		expression     string
		vars           map[string]any
		expectedResult bool
	}{
		{name: "Untyped_OtherCase_Matches", env: expr.Untyped().CaseInsensitiveContains(), expression: `method CONTAINS "get"`, vars: map[string]any{"method": "GET"}, expectedResult: true},
		{name: "Untyped_NotContains_Negates", env: expr.Untyped().CaseInsensitiveContains(), expression: `body NOT CONTAINS "Timeout"`, vars: map[string]any{"body": "request TIMEOUT"}, expectedResult: false},
		{name: "Untyped_Missing_NoMatch", env: expr.Untyped().CaseInsensitiveContains(), expression: `absent CONTAINS "x"`, vars: map[string]any{}, expectedResult: false},
		{name: "Dynamic_OtherCase_Matches", env: expr.TypedDynamic().CaseInsensitiveContains(), expression: `host contains "WEB"`, vars: map[string]any{"host": "web-1"}, expectedResult: true},
		{name: "Unset_OtherCase_NoMatch", env: expr.Untyped(), expression: `agent CONTAINS "curl"`, vars: map[string]any{"agent": "CURL"}, expectedResult: false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			program, err := expr.Compile(testCase.expression, testCase.env)
			require.NoError(t, err)

			result, err := program.Bool(testCase.vars)
			require.NoError(t, err)
			assert.Equal(t, testCase.expectedResult, result)
		})
	}
}

func TestEnvParseNumbers(t *testing.T) {
	testCases := []struct {
		name           string
		env            expr.Env
		expression     string
		vars           map[string]any
		expectedResult bool
	}{
		{name: "String_Equals_Matches", env: expr.Untyped().ParseNumbers(), expression: `code = 200`, vars: map[string]any{"code": "200"}, expectedResult: true},
		{name: "String_Ordering_Matches", env: expr.Untyped().ParseNumbers(), expression: `status >= 500`, vars: map[string]any{"status": "503"}, expectedResult: true},
		{name: "DecimalString_NegativeLiteral_Matches", env: expr.Untyped().ParseNumbers(), expression: `delta > -1.5`, vars: map[string]any{"delta": "-1.25"}, expectedResult: true},
		{name: "LiteralFirst_Matches", env: expr.Untyped().ParseNumbers(), expression: `404 == reply`, vars: map[string]any{"reply": "404"}, expectedResult: true},
		{name: "String_In_Matches", env: expr.Untyped().ParseNumbers(), expression: `port IN [80, 443]`, vars: map[string]any{"port": "443"}, expectedResult: true},
		{name: "String_NotIn_Negates", env: expr.Untyped().ParseNumbers(), expression: `shard NOT IN [1, 2]`, vars: map[string]any{"shard": "2"}, expectedResult: false},
		{name: "Number_Unchanged", env: expr.Untyped().ParseNumbers(), expression: `retries < 3`, vars: map[string]any{"retries": int64(2)}, expectedResult: true},
		{name: "Word_NotEqual_Matches", env: expr.Untyped().ParseNumbers(), expression: `level != 3`, vars: map[string]any{"level": "high"}, expectedResult: true},
		{name: "StringLiteral_Unchanged", env: expr.Untyped().ParseNumbers(), expression: `version = "1.0"`, vars: map[string]any{"version": "1.00"}, expectedResult: false},
		{name: "Dynamic_String_Matches", env: expr.TypedDynamic().ParseNumbers(), expression: `size > 10`, vars: map[string]any{"size": "11"}, expectedResult: true},
		{name: "Unset_String_NoMatch", env: expr.Untyped(), expression: `zone = 1`, vars: map[string]any{"zone": "1"}, expectedResult: false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			program, err := expr.Compile(testCase.expression, testCase.env)
			require.NoError(t, err)

			result, err := program.Bool(testCase.vars)
			require.NoError(t, err)
			assert.Equal(t, testCase.expectedResult, result)
		})
	}
}

func TestEnvUncomparableAsFalse(t *testing.T) {
	testCases := []struct {
		name           string
		env            expr.Env
		expression     string
		expectedResult bool
	}{
		{name: "Ordering_Missing_False", env: expr.Untyped(), expression: `absent < 1`, expectedResult: false},
		{name: "Ordering_Missing_Or_OtherBranchRuns", env: expr.Untyped(), expression: `absent > 1 OR name = "x"`, expectedResult: true},
		{name: "Ordering_Missing_Not_True", env: expr.Untyped(), expression: `NOT (absent <= 1)`, expectedResult: true},
		{name: "Ordering_Word_False", env: expr.Untyped(), expression: `name >= 1`, expectedResult: false},
		{name: "Ordering_Comparable_True", env: expr.Untyped(), expression: `size >= 2 AND name < "y"`, expectedResult: true},
		{name: "Member_MissingParent_NotEqual_True", env: expr.Untyped(), expression: `user.id != 1`, expectedResult: true},
		{name: "Member_MissingParent_NotExists_True", env: expr.Untyped(), expression: `user.id NOT EXISTS`, expectedResult: true},
		{name: "Member_PlainValueParent_Equal_False", env: expr.Untyped(), expression: `name.first = "x"`, expectedResult: false},
		{name: "Contains_Number_False", env: expr.Untyped(), expression: `size CONTAINS "2"`, expectedResult: false},
		{name: "Contains_Number_NotContains_True", env: expr.Untyped(), expression: `size NOT CONTAINS "2"`, expectedResult: true},
		{name: "Regexp_Number_False", env: expr.Untyped(), expression: `size REGEXP "2"`, expectedResult: false},
		{name: "In_NumberInStrings_Or_OtherBranchRuns", env: expr.Untyped(), expression: `size IN ["a", "b"] OR name = "x"`, expectedResult: true},
		{name: "In_NumberInStrings_NotIn_True", env: expr.Untyped(), expression: `size NOT IN ["a"]`, expectedResult: true},
		{name: "In_StringInStrings_True", env: expr.Untyped(), expression: `name IN ["x", "y"]`, expectedResult: true},
		{name: "In_Missing_False", env: expr.Untyped(), expression: `absent IN ["", "a"]`, expectedResult: false},
		{name: "In_PlainValue_False", env: expr.Untyped(), expression: `"x" IN size`, expectedResult: false},
		{name: "WithOtherOptions_ParsedString_True", env: expr.Untyped().ParseNumbers().CaseInsensitiveContains(), expression: `code >= 200 AND name CONTAINS "X"`, expectedResult: true},
		{name: "Dynamic_Mismatch_Or_OtherBranchRuns", env: expr.TypedDynamic(), expression: `name > 1 OR size = 2`, expectedResult: true},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			program, err := expr.Compile(testCase.expression, testCase.env.UncomparableAsFalse())
			require.NoError(t, err)

			result, err := program.Bool(map[string]any{"name": "x", "size": 2, "code": "204"})
			require.NoError(t, err)
			assert.Equal(t, testCase.expectedResult, result)
		})
	}
}
