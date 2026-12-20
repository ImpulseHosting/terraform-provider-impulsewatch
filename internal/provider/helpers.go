package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// oneOfStringValidator validates that a configured string attribute matches one
// of an allowlisted set of values without pulling in extra module dependencies.
type oneOfStringValidator struct {
	allowed []string
}

func stringOneOf(values ...string) validator.String {
	return oneOfStringValidator{allowed: values}
}

func (v oneOfStringValidator) Description(_ context.Context) string {
	return fmt.Sprintf("value must be one of: %s", strings.Join(v.allowed, ", "))
}

func (v oneOfStringValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v oneOfStringValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	val := req.ConfigValue.ValueString()
	for _, allowed := range v.allowed {
		if val == allowed {
			return
		}
	}
	resp.Diagnostics.AddAttributeError(
		req.Path,
		"Invalid Attribute Value",
		fmt.Sprintf("Expected %s to be one of [%s], got %q.", req.Path, strings.Join(v.allowed, ", "), val),
	)
}

// syncStringList synchronizes an API string slice into a Terraform List attribute
// while preserving null when an optional list was omitted and the API returned empty.
func syncStringList(ctx context.Context, target *types.List, apiVals []string) {
	if len(apiVals) > 0 {
		if listVal, d := types.ListValueFrom(ctx, types.StringType, apiVals); !d.HasError() {
			*target = listVal
		}
		return
	}
	if !target.IsNull() && !target.IsUnknown() {
		if listVal, d := types.ListValueFrom(ctx, types.StringType, []string{}); !d.HasError() {
			*target = listVal
		}
	}
}
