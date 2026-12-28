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
