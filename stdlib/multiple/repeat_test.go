package multiple_test

import (
	"math"
	"math/big"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/types"

	util "github.com/mschuchard/terraform-provider-stdlib/internal"
	"github.com/mschuchard/terraform-provider-stdlib/stdlib/multiple"
)

func TestRepeatFunction(test *testing.T) {
	// initialize initial result data
	resultData := function.NewResultData(types.DynamicUnknown())

	testCases := util.TestCases{
		"list-double": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.DynamicValue(types.ListValueMust(types.StringType, []attr.Value{types.StringValue("zero"), types.StringValue("one"), types.StringValue("two")})),
					types.Int32Value(2),
				}),
			},
			Expected: function.RunResponse{
				Result: function.NewResultData(types.DynamicValue(types.ListValueMust(types.StringType, []attr.Value{types.StringValue("zero"), types.StringValue("one"), types.StringValue("two"), types.StringValue("zero"), types.StringValue("one"), types.StringValue("two")}))),
			},
		},
		"string-double": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.DynamicValue(types.StringValue("pizza")),
					types.Int32Value(2),
				}),
			},
			Expected: function.RunResponse{
				Result: function.NewResultData(types.DynamicValue(types.StringValue("pizzapizza"))),
			},
		},
		"tuple-double": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.DynamicValue(types.TupleValueMust([]attr.Type{types.StringType, types.BoolType}, []attr.Value{types.StringValue("foo"), types.BoolValue(true)})),
					types.Int32Value(2),
				}),
			},
			Expected: function.RunResponse{
				Result: function.NewResultData(
					types.DynamicValue(types.TupleValueMust([]attr.Type{types.StringType, types.BoolType, types.StringType, types.BoolType}, []attr.Value{types.StringValue("foo"), types.BoolValue(true), types.StringValue("foo"), types.BoolValue(true)})),
				),
			},
		},
		"list-empty": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.DynamicValue(types.ListValueMust(types.StringType, []attr.Value{types.StringValue("zero"), types.StringValue("one"), types.StringValue("two")})),
					types.Int32Value(0),
				}),
			},
			Expected: function.RunResponse{
				Result: function.NewResultData(types.DynamicValue(types.ListValueMust(types.StringType, []attr.Value{}))),
			},
		},
		"string-empty": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.DynamicValue(types.StringValue("pizza")),
					types.Int32Value(0),
				}),
			},
			Expected: function.RunResponse{
				Result: function.NewResultData(types.DynamicValue(types.StringValue(""))),
			},
		},
		"tuple-empty": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.DynamicValue(types.TupleValueMust([]attr.Type{types.StringType, types.Int64Type}, []attr.Value{types.StringValue("foo"), types.Int64Value(2)})),
					types.Int32Value(0),
				}),
			},
			Expected: function.RunResponse{
				Result: function.NewResultData(types.DynamicValue(types.TupleValueMust([]attr.Type{}, []attr.Value{}))),
			},
		},
		"repeater-list-length": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.DynamicValue(types.ListValueMust(types.StringType, []attr.Value{})),
					types.Int32Value(0),
				}),
			},
			Expected: function.RunResponse{
				Error:  function.NewArgumentFuncError(0, "repeat: repeater parameter length must be at least 1"),
				Result: resultData,
			},
		},
		"repeater-string-length": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.DynamicValue(types.StringValue("")),
					types.Int32Value(0),
				}),
			},
			Expected: function.RunResponse{
				Error:  function.NewArgumentFuncError(0, "repeat: repeater parameter length must be at least 1"),
				Result: resultData,
			},
		},
		"count-negative": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.DynamicValue(types.ListValueMust(types.StringType, []attr.Value{types.StringValue("foo")})),
					types.Int32Value(-1),
				}),
			},
			Expected: function.RunResponse{
				Error:  function.NewArgumentFuncError(1, "repeat: count parameter value cannot be negative"),
				Result: resultData,
			},
		},
		"invalid-type": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.DynamicValue(types.SetValueMust(types.StringType, []attr.Value{types.StringValue("foo")})),
					types.Int32Value(2),
				}),
			},
			Expected: function.RunResponse{
				Error:  function.NewArgumentFuncError(0, "repeat: invalid input parameter type"),
				Result: resultData,
			},
		},
		"string-at-limit": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.DynamicValue(types.StringValue("a")),
					types.Int32Value(1 << 20),
				}),
			},
			Expected: function.RunResponse{
				Result: function.NewResultData(types.DynamicValue(types.StringValue(strings.Repeat("a", 1<<20)))),
			},
		},
		"string-over-limit": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.DynamicValue(types.StringValue("a")),
					types.Int32Value(1<<20 + 1),
				}),
			},
			Expected: function.RunResponse{
				Error:  function.NewArgumentFuncError(1, "repeat: repeated result length cannot exceed 1048576"),
				Result: resultData,
			},
		},
		"string-max-count": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.DynamicValue(types.StringValue("pizza")),
					types.Int32Value(math.MaxInt32),
				}),
			},
			Expected: function.RunResponse{
				Error:  function.NewArgumentFuncError(1, "repeat: repeated result length cannot exceed 1048576"),
				Result: resultData,
			},
		},
		"list-over-limit": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.DynamicValue(types.ListValueMust(types.StringType, []attr.Value{types.StringValue("foo"), types.StringValue("bar")})),
					types.Int32Value(1<<19 + 1),
				}),
			},
			Expected: function.RunResponse{
				Error:  function.NewArgumentFuncError(1, "repeat: repeated result length cannot exceed 1048576"),
				Result: resultData,
			},
		},
		"tuple-over-limit": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{
					types.DynamicValue(types.TupleValueMust([]attr.Type{types.StringType, types.BoolType}, []attr.Value{types.StringValue("foo"), types.BoolValue(true)})),
					types.Int32Value(1<<19 + 1),
				}),
			},
			Expected: function.RunResponse{
				Error:  function.NewArgumentFuncError(1, "repeat: repeated result length cannot exceed 1048576"),
				Result: resultData,
			},
		},
		"list-number-double": {
			Request: function.RunRequest{
				Arguments: function.NewArgumentsData([]attr.Value{types.DynamicValue(types.ListValueMust(types.NumberType, []attr.Value{types.NumberValue(big.NewFloat(1)), types.NumberValue(big.NewFloat(2))})), types.Int32Value(2)}),
			},
			Expected: function.RunResponse{
				Result: function.NewResultData(types.DynamicValue(types.ListValueMust(types.NumberType, []attr.Value{types.NumberValue(big.NewFloat(1)), types.NumberValue(big.NewFloat(2)), types.NumberValue(big.NewFloat(1)), types.NumberValue(big.NewFloat(2))}))),
			},
		},
	}

	util.UnitTests(testCases, resultData, multiple.NewRepeatFunction(), test)
}
