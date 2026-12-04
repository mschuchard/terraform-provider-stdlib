package slicefunc_test

import (
	"math"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/types"

	util "github.com/mschuchard/terraform-provider-stdlib/internal"
	slicefunc "github.com/mschuchard/terraform-provider-stdlib/stdlib/slice"
)

func TestMeanFunction(test *testing.T) {
	// initialize initial result data
	resultData := function.NewResultData(types.Float64Unknown())

	testCases := util.TestCases{
		"normal": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.ListValueMust(types.Float64Type, []attr.Value{types.Float64Value(2.5), types.Float64Value(4), types.Float64Value(6), types.Float64Value(7.5)}),
				}),
			},
			Expected: function.RunResponse{
				Result: function.NewResultData(types.Float64Value(5.0)),
			},
		},
		"list-length": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.ListValueMust(types.Float64Type, []attr.Value{}),
				}),
			},
			Expected: function.RunResponse{
				Error:  function.NewArgumentFuncError(0, "mean: list parameter length must be at least 1"),
				Result: resultData,
			},
		},
		"sum-overflow": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.ListValueMust(types.Float64Type, []attr.Value{types.Float64Value(math.MaxFloat64), types.Float64Value(math.MaxFloat64)}),
				}),
			},
			Expected: function.RunResponse{
				Error:  function.NewFuncError("mean: sum of list elements exceeds maximum float64 value"),
				Result: resultData,
			},
		},
	}

	util.UnitTests(testCases, resultData, slicefunc.NewMeanFunction(), test)
}
