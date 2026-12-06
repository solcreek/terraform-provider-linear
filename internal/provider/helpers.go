package provider

import (
	"fmt"
	"math/big"
	"regexp"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var (
	uuidRegex     = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	hexColorRegex = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

func isUUID(s string) bool {
	return uuidRegex.MatchString(s)
}

func hexColorValidator() validator.String {
	return stringvalidator.RegexMatches(hexColorRegex, "must be a 6-digit hex color such as #5e6ad2")
}

func requireLinearClient(providerData any, diags *diag.Diagnostics) *linear.Client {
	if providerData == nil {
		return nil
	}
	client, ok := providerData.(*linear.Client)
	if !ok {
		diags.AddError(
			"Unexpected Provider Data Type",
			fmt.Sprintf("Expected *linear.Client, got %T. Please report this issue.", providerData),
		)
		return nil
	}
	return client
}

func stringOrNull(s *string) types.String {
	if s == nil {
		return types.StringNull()
	}
	return types.StringValue(*s)
}

func float64OrNull(f *float64) types.Float64 {
	if f == nil {
		return types.Float64Null()
	}
	return types.Float64Value(*f)
}

func boolOrNull(b *bool) types.Bool {
	if b == nil {
		return types.BoolNull()
	}
	return types.BoolValue(*b)
}

func refIDOrNull(r *linear.Ref) types.String {
	if r == nil || r.ID == "" {
		return types.StringNull()
	}
	return types.StringValue(r.ID)
}

func decimalNumberValue(f float64) types.Number {
	s := strconv.FormatFloat(f, 'f', -1, 64)
	bf, _, err := big.ParseFloat(s, 10, 512, big.ToNearestEven)
	if err != nil {
		return types.NumberValue(big.NewFloat(f))
	}
	return types.NumberValue(bf)
}

func numberToFloat64(n types.Number) (float64, bool) {
	if n.IsNull() || n.IsUnknown() || n.ValueBigFloat() == nil {
		return 0, false
	}
	f, _ := n.ValueBigFloat().Float64()
	return f, true
}
