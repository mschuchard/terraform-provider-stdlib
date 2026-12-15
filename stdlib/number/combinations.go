package numberfunc

import (
	"context"
	"math"
	"math/bits"

	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// ensure the implementation satisfies the expected interfaces
var _ function.Function = &combinationsFunction{}

// helper pseudo-constructor to simplify provider server and testing implementation
func NewCombinationsFunction() function.Function {
	return &combinationsFunction{}
}

// function implementation
type combinationsFunction struct{}

// function metadata
func (*combinationsFunction) Metadata(_ context.Context, req function.MetadataRequest, resp *function.MetadataResponse) {
	resp.Name = "combinations"
}

// define the provider-level definition for the function
func (*combinationsFunction) Definition(_ context.Context, _ function.DefinitionRequest, resp *function.DefinitionResponse) {
	resp.Definition = function.Definition{
		Summary:             "Determine the number of combinations",
		MarkdownDescription: "Return the number of combinations given a set with a number of elements, and a selection size.",
		Parameters: []function.Parameter{
			function.Int64Parameter{
				Name:        "num_elements",
				Description: "Input number parameter for the number of elements in a set from which to make a selection. This value cannot be negative since the resultant 'NaN' is not allowed in Terraform types.",
			},
			function.Int64Parameter{
				Name:        "selection_size",
				Description: "Input number parameter for the number of elements to select from the set. This value cannot be negative since the resultant 'NaN' is not allowed in Terraform types.",
			},
		},
		Return: function.Int64Return{},
	}
}

func (*combinationsFunction) Run(ctx context.Context, req function.RunRequest, resp *function.RunResponse) {
	// initialize input parameters
	var numElements, selectionSize int64

	resp.Error = req.Arguments.Get(ctx, &numElements, &selectionSize)
	if resp.Error != nil {
		return
	}

	ctx = tflog.SetField(ctx, "combinations: num_elements", numElements)
	ctx = tflog.SetField(ctx, "combinations: selection_size", selectionSize)

	// validate input parameters
	if numElements < 0 {
		resp.Error = function.ConcatFuncErrors(resp.Error, function.NewArgumentFuncError(0, "combinations: the number of elements cannot be negative"))
	}
	if selectionSize < 0 {
		resp.Error = function.ConcatFuncErrors(resp.Error, function.NewArgumentFuncError(1, "combinations: the selection size cannot be negative"))
	}
	if resp.Error != nil {
		return
	}

	// initalize result
	var combinations int64

	// determine number of combinations
	if selectionSize > numElements {
		// in this situation the result is zero and should not be calculated
		combinations = 0
	} else {
		// use the symmetry C(n, k) == C(n, n-k) to minimize the number of iterations
		smallerSize := min(selectionSize, numElements-selectionSize)

		// multiplicative form: C(n-k+i, i) == C(n-k+i-1, i-1) * (n-k+i) / i, where every intermediate result is itself a binomial coefficient and therefore the division is exact
		combinations = 1
		for index := int64(1); index <= smallerSize; index++ {
			// the 128-bit product cannot overflow, so the check below detects overflow of the quotient instead
			high, low := bits.Mul64(uint64(combinations), uint64(numElements-smallerSize+index))
			if high >= uint64(index) {
				resp.Error = function.NewFuncError("combinations: result exceeds maximum int64 value")
				return
			}
			quotient, _ := bits.Div64(high, low, uint64(index))
			// intermediate results never decrease, so exceeding the maximum here means the final result also exceeds it
			if quotient > math.MaxInt64 {
				resp.Error = function.NewFuncError("combinations: result exceeds maximum int64 value")
				return
			}
			combinations = int64(quotient)
		}
	}

	ctx = tflog.SetField(ctx, "combinations: combinations", combinations)

	// store the result as an int64
	resp.Error = resp.Result.Set(ctx, &combinations)
	if resp.Error != nil {
		return
	}

	tflog.Debug(ctx, "combinations: successful return", map[string]any{"success": true})
}
