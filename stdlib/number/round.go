package numberfunc

import (
	"context"
	"math"
	"math/big"

	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// ensure the implementation satisfies the expected interfaces
var _ function.Function = &roundFunction{}

// helper pseudo-constructor to simplify provider server and testing implementation
func NewRoundFunction() function.Function {
	return &roundFunction{}
}

// function implementation
type roundFunction struct{}

// function metadata
func (*roundFunction) Metadata(_ context.Context, req function.MetadataRequest, resp *function.MetadataResponse) {
	resp.Name = "round"
}

// define the provider-level definition for the function
func (*roundFunction) Definition(_ context.Context, _ function.DefinitionRequest, resp *function.DefinitionResponse) {
	resp.Definition = function.Definition{
		Summary:             "Determine rounding of a number",
		MarkdownDescription: "Return the nearest integer of an input parameter; rounding half away from zero.",
		Parameters: []function.Parameter{
			function.NumberParameter{
				Name:        "number",
				Description: "Input number parameter for determining the rounding.",
			},
		},
		VariadicParameter: function.BoolParameter{
			Name:                "even",
			MarkdownDescription: "If true then round 'ties' (i.e. `.5`) to the nearest even integer instead. Specifying `false` is the same as not providing an input value for this parameter (default behavior).",
		},
		Return: function.Int64Return{},
	}
}

func (*roundFunction) Run(ctx context.Context, req function.RunRequest, resp *function.RunResponse) {
	// initialize input parameters
	var inputNum *big.Float
	var evenVar []bool

	resp.Error = req.Arguments.Get(ctx, &inputNum, &evenVar)
	if resp.Error != nil {
		return
	}

	ctx = tflog.SetField(ctx, "round: number", inputNum)
	ctx = tflog.SetField(ctx, "round: even variadic", evenVar)

	// convert to float64
	float, _ := inputNum.Float64()
	if math.IsNaN(float) || math.IsInf(float, 0) {
		resp.Error = function.NewArgumentFuncError(0, "round: input number is beyond the limits of float64")
		return
	}

	// truncate and determine the fractional distance with arbitrary precision
	round, _ := inputNum.Int(nil)
	fraction := new(big.Float).SetPrec(inputNum.Prec()).Sub(inputNum, new(big.Float).SetInt(round))
	halfComparison := fraction.Abs(fraction).Cmp(big.NewFloat(0.5))

	// round halfway values away from zero, unless even rounding is requested and the integer is already even
	even := len(evenVar) > 0 && evenVar[0]
	if halfComparison > 0 || (halfComparison == 0 && (!even || round.Bit(0) == 1)) {
		round.Add(round, big.NewInt(int64(inputNum.Sign())))
	}

	// validate result
	if !round.IsInt64() {
		resp.Error = function.NewArgumentFuncError(0, "round: rounded input number is beyond the limits of int64")
		return
	}
	result := round.Int64()

	ctx = tflog.SetField(ctx, "round: round", result)

	// store the result as an int64
	resp.Error = resp.Result.Set(ctx, &result)
	if resp.Error != nil {
		return
	}

	tflog.Debug(ctx, "round: successful return", map[string]any{"success": true})
}
