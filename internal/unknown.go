package util

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
)

// determines whether values, including all of their nested elements, are known
func IsFullyKnown(ctx context.Context, values ...attr.Value) bool {
	for _, value := range values {
		terraformValue, err := value.ToTerraformValue(ctx)
		if err != nil || !terraformValue.IsFullyKnown() {
			return false
		}
	}

	return true
}
