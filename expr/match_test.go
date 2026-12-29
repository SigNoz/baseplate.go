package expr_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/SigNoz/baseplate.go/expr"
)

func TestEnvCompareAcrossTypes(t *testing.T) {
	testCases := []struct {
		name           string
		env            expr.Env
		expression     string
		vars           map[string]any
		expectedResult bool
	}{
		{name: "String_Equals_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `code = 200`, vars: map[string]any{"code": "200"}, expectedResult: true},
		{name: "String_Ordering_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `status >= 500`, vars: map[string]any{"status": "503"}, expectedResult: true},
		{name: "DecimalString_NegativeLiteral_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `delta > -1.5`, vars: map[string]any{"delta": "-1.25"}, expectedResult: true},
		{name: "LiteralFirst_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `404 == reply`, vars: map[string]any{"reply": "404"}, expectedResult: true},
		{name: "String_In_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `port IN [80, 443]`, vars: map[string]any{"port": "443"}, expectedResult: true},
		{name: "String_NotIn_Negates", env: expr.Untyped().CompareAcrossTypes(), expression: `shard NOT IN [1, 2]`, vars: map[string]any{"shard": "2"}, expectedResult: false},
		{name: "Number_Unchanged", env: expr.Untyped().CompareAcrossTypes(), expression: `retries < 3`, vars: map[string]any{"retries": int64(2)}, expectedResult: true},
		{name: "Word_NotEqual_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `level != 3`, vars: map[string]any{"level": "high"}, expectedResult: true},
		{name: "StringLiteral_Unchanged", env: expr.Untyped().CompareAcrossTypes(), expression: `version = "1.0"`, vars: map[string]any{"version": "1.00"}, expectedResult: false},
		{name: "Dynamic_String_Matches", env: expr.TypedDynamic().CompareAcrossTypes(), expression: `size > 10`, vars: map[string]any{"size": "11"}, expectedResult: true},
		{name: "Integer_Equals_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `code = "200"`, vars: map[string]any{"code": int64(200)}, expectedResult: true},
		{name: "Integer_NotEquals_NoMatch", env: expr.Untyped().CompareAcrossTypes(), expression: `status != "503"`, vars: map[string]any{"status": 503}, expectedResult: false},
		{name: "WholeFloat_Equals_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `bytes = "1000000"`, vars: map[string]any{"bytes": 1000000.0}, expectedResult: true},
		{name: "SmallFloat_Equals_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `loss = "0.00001"`, vars: map[string]any{"loss": 0.00001}, expectedResult: true},
		{name: "Float32_Equals_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `load = "0.1"`, vars: map[string]any{"load": float32(0.1)}, expectedResult: true},
		{name: "LiteralFirst_Equals_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `"0.5" = ratio`, vars: map[string]any{"ratio": 0.5}, expectedResult: true},
		{name: "Bool_StringLiteral_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `ok = "true"`, vars: map[string]any{"ok": true}, expectedResult: true},
		{name: "String_BoolLiteral_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `cached = false`, vars: map[string]any{"cached": "false"}, expectedResult: true},
		{name: "Bool_BoolLiteral_Unchanged", env: expr.Untyped().CompareAcrossTypes(), expression: `enabled != true`, vars: map[string]any{"enabled": true}, expectedResult: false},
		{name: "Missing_Equals_NoMatch", env: expr.Untyped().CompareAcrossTypes(), expression: `absent = ""`, vars: map[string]any{}, expectedResult: false},
		{name: "Integer_Contains_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `port CONTAINS "80"`, vars: map[string]any{"port": 8080}, expectedResult: true},
		{name: "String_ContainsNumberLiteral_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `path CONTAINS 42`, vars: map[string]any{"path": "/users/42"}, expectedResult: true},
		{name: "Integer_Regexp_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `reply REGEXP "^4"`, vars: map[string]any{"reply": 404}, expectedResult: true},
		{name: "Integer_InStrings_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `shard IN ["1", "2"]`, vars: map[string]any{"shard": 2}, expectedResult: true},
		{name: "String_InMixedList_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `level IN [-1, 2.5, true, "high"]`, vars: map[string]any{"level": "-1"}, expectedResult: true},
		{name: "Integer_InMixedList_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `grade IN [3, "none"]`, vars: map[string]any{"grade": 3}, expectedResult: true},
		{name: "Integer_InNumbers_Unchanged", env: expr.Untyped().CompareAcrossTypes(), expression: `zone IN [1, 2]`, vars: map[string]any{"zone": 1}, expectedResult: true},
		{name: "Integer_OrderedByNumberInString_AsNumbers", env: expr.Untyped().CompareAcrossTypes(), expression: `size > "9"`, vars: map[string]any{"size": 10}, expectedResult: true},
		{name: "LiteralFirst_OrderedByNumberInString_AsNumbers", env: expr.Untyped().CompareAcrossTypes(), expression: `"9.5" < delta`, vars: map[string]any{"delta": 10}, expectedResult: true},
		{name: "String_OrderedByNumberInString_AsText", env: expr.Untyped().CompareAcrossTypes(), expression: `version > "9"`, vars: map[string]any{"version": "10"}, expectedResult: false},
		{name: "Integer_OrderedByWord_False", env: expr.Untyped().CompareAcrossTypes(), expression: `rank < "a"`, vars: map[string]any{"rank": 7}, expectedResult: false},
		{name: "WithContainsFold_Bool_Matches", env: expr.Untyped().CompareAcrossTypes().ContainsFold(), expression: `valid CONTAINS "TRUE"`, vars: map[string]any{"valid": true}, expectedResult: true},
		{name: "Dynamic_NestedInteger_Matches", env: expr.TypedDynamic().CompareAcrossTypes(), expression: `http.code > "99" AND http.code = "200"`, vars: map[string]any{"http": map[string]any{"code": 200}}, expectedResult: true},
		{name: "Unset_Integer_NoMatch", env: expr.Untyped(), expression: `id = "7"`, vars: map[string]any{"id": 7}, expectedResult: false},
		{name: "Ordering_Missing_False", env: expr.Untyped().CompareAcrossTypes(), expression: `absent < 1`, vars: map[string]any{"name": "x", "size": 2, "code": "204"}, expectedResult: false},
		{name: "Ordering_Missing_Or_OtherBranchRuns", env: expr.Untyped().CompareAcrossTypes(), expression: `absent > 1 OR name = "x"`, vars: map[string]any{"name": "x", "size": 2, "code": "204"}, expectedResult: true},
		{name: "Ordering_Missing_Not_True", env: expr.Untyped().CompareAcrossTypes(), expression: `NOT (absent <= 1)`, vars: map[string]any{"name": "x", "size": 2, "code": "204"}, expectedResult: true},
		{name: "Ordering_Word_False", env: expr.Untyped().CompareAcrossTypes(), expression: `name >= 1`, vars: map[string]any{"name": "x", "size": 2, "code": "204"}, expectedResult: false},
		{name: "Ordering_Comparable_True", env: expr.Untyped().CompareAcrossTypes(), expression: `size >= 2 AND name < "y"`, vars: map[string]any{"name": "x", "size": 2, "code": "204"}, expectedResult: true},
		{name: "Member_MissingParent_NotEqual_True", env: expr.Untyped().CompareAcrossTypes(), expression: `user.id != 1`, vars: map[string]any{"name": "x", "size": 2, "code": "204"}, expectedResult: true},
		{name: "Member_MissingParent_EqualNil_True", env: expr.Untyped().CompareAcrossTypes(), expression: `user.id = nil`, vars: map[string]any{"name": "x", "size": 2, "code": "204"}, expectedResult: true},
		{name: "Member_PlainValueParent_Equal_False", env: expr.Untyped().CompareAcrossTypes(), expression: `name.first = "x"`, vars: map[string]any{"name": "x", "size": 2, "code": "204"}, expectedResult: false},
		{name: "In_NumberInStrings_Or_OtherBranchRuns", env: expr.Untyped().CompareAcrossTypes(), expression: `size IN ["a", "b"] OR name = "x"`, vars: map[string]any{"name": "x", "size": 2, "code": "204"}, expectedResult: true},
		{name: "In_NumberInStrings_NotIn_True", env: expr.Untyped().CompareAcrossTypes(), expression: `size NOT IN ["a"]`, vars: map[string]any{"name": "x", "size": 2, "code": "204"}, expectedResult: true},
		{name: "In_StringInStrings_True", env: expr.Untyped().CompareAcrossTypes(), expression: `name IN ["x", "y"]`, vars: map[string]any{"name": "x", "size": 2, "code": "204"}, expectedResult: true},
		{name: "In_Missing_False", env: expr.Untyped().CompareAcrossTypes(), expression: `absent IN ["", "a"]`, vars: map[string]any{"name": "x", "size": 2, "code": "204"}, expectedResult: false},
		{name: "In_PlainValue_False", env: expr.Untyped().CompareAcrossTypes(), expression: `"x" IN size`, vars: map[string]any{"name": "x", "size": 2, "code": "204"}, expectedResult: false},
		{name: "Ordering_MissingWithStrings_False", env: expr.Untyped().CompareAcrossTypes(), expression: `absent > "9" OR absent < "a"`, vars: map[string]any{"name": "x", "size": 2, "code": "204"}, expectedResult: false},
		{name: "Dynamic_Mismatch_Or_OtherBranchRuns", env: expr.TypedDynamic().CompareAcrossTypes(), expression: `name > 1 OR size = 2`, vars: map[string]any{"name": "x", "size": 2, "code": "204"}, expectedResult: true},
		{name: "Mixed_BothWays_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `count = "3" AND total = 4`, vars: map[string]any{"count": 3, "total": "4"}, expectedResult: true},
		{name: "Missing_NotEquals_True", env: expr.Untyped().CompareAcrossTypes(), expression: `tenant != "a"`, vars: map[string]any{}, expectedResult: true},
		{name: "Integer_EqualsDecimalString_Matches", env: expr.Untyped().CompareAcrossTypes(), expression: `price = "20.0"`, vars: map[string]any{"price": 20}, expectedResult: true},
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
