package numberfunc_test

import (
	"math"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/types"

	util "github.com/mschuchard/terraform-provider-stdlib/internal"
	numberfunc "github.com/mschuchard/terraform-provider-stdlib/stdlib/number"
)

func TestCombinationsFunction(test *testing.T) {
	// initialize initial result data
	resultData := function.NewResultData(types.Int64Unknown())

	testCases := util.TestCases{
		"three-choose-two": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{types.Int64Value(3), types.Int64Value(2)}),
			},
			Expected: function.RunResponse{
				Result: function.NewResultData(types.Int64Value(3)),
			},
		},
		"four-choose-five": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{types.Int64Value(4), types.Int64Value(5)}),
			},
			Expected: function.RunResponse{
				Result: function.NewResultData(types.Int64Value(0)),
			},
		},
		"negative-num-elements": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{types.Int64Value(-1), types.Int64Value(1)}),
			},
			Expected: function.RunResponse{
				Error:  function.NewArgumentFuncError(0, "combinations: the number of elements cannot be negative"),
				Result: resultData,
			},
		},
		"negative-selection-size": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{types.Int64Value(1), types.Int64Value(-1)}),
			},
			Expected: function.RunResponse{
				Error:  function.NewArgumentFuncError(1, "combinations: the selection size cannot be negative"),
				Result: resultData,
			},
		},
		"large-symmetric": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{types.Int64Value(1000000000), types.Int64Value(999999999)}),
			},
			Expected: function.RunResponse{
				Result: function.NewResultData(types.Int64Value(1000000000)),
			},
		},
		"max-int64-choose-one": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{types.Int64Value(math.MaxInt64), types.Int64Value(1)}),
			},
			Expected: function.RunResponse{
				Result: function.NewResultData(types.Int64Value(math.MaxInt64)),
			},
		},
		"largest-fitting-central": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{types.Int64Value(66), types.Int64Value(33)}),
			},
			Expected: function.RunResponse{
				Result: function.NewResultData(types.Int64Value(7219428434016265740)),
			},
		},
		"overflow-central": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{types.Int64Value(67), types.Int64Value(33)}),
			},
			Expected: function.RunResponse{
				Error:  function.NewFuncError("combinations: result exceeds maximum int64 value"),
				Result: resultData,
			},
		},
		"overflow-huge-input": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{types.Int64Value(math.MaxInt64), types.Int64Value(math.MaxInt64 / 2)}),
			},
			Expected: function.RunResponse{
				Error:  function.NewFuncError("combinations: result exceeds maximum int64 value"),
				Result: resultData,
			},
		},
	}

	util.UnitTests(testCases, resultData, numberfunc.NewCombinationsFunction(), test)
}
