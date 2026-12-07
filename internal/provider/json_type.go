package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/attr/xattr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var (
	_ basetypes.StringTypable                    = (*normalizedJSONType)(nil)
	_ basetypes.StringValuableWithSemanticEquals = (*normalizedJSONValue)(nil)
	_ xattr.ValidateableAttribute                = (*normalizedJSONValue)(nil)
)

type normalizedJSONType struct {
	basetypes.StringType
}

func (t normalizedJSONType) Equal(o attr.Type) bool {
	other, ok := o.(normalizedJSONType)
	if !ok {
		return false
	}
	return t.StringType.Equal(other.StringType)
}

func (t normalizedJSONType) String() string {
	return "normalizedJSONType"
}

func (t normalizedJSONType) ValueFromString(_ context.Context, in basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return normalizedJSONValue{StringValue: in}, nil
}

func (t normalizedJSONType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	attrValue, err := t.StringType.ValueFromTerraform(ctx, in)
	if err != nil {
		return nil, err
	}
	strVal, ok := attrValue.(basetypes.StringValue)
	if !ok {
		return nil, fmt.Errorf("unexpected value type %T", attrValue)
	}
	val, diags := t.ValueFromString(ctx, strVal)
	if diags.HasError() {
		return nil, fmt.Errorf("error converting string value to normalizedJSONValue")
	}
	return val, nil
}

func (t normalizedJSONType) ValueType(_ context.Context) attr.Value {
	return normalizedJSONValue{}
}

type normalizedJSONValue struct {
	basetypes.StringValue
}

func (v normalizedJSONValue) Equal(o attr.Value) bool {
	other, ok := o.(normalizedJSONValue)
	if !ok {
		return false
	}
	return v.StringValue.Equal(other.StringValue)
}

func (v normalizedJSONValue) Type(_ context.Context) attr.Type {
	return normalizedJSONType{}
}

func (v normalizedJSONValue) StringSemanticEquals(_ context.Context, newValuable basetypes.StringValuable) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	other, ok := newValuable.(normalizedJSONValue)
	if !ok {
		return false, diags
	}
	if v.IsNull() || v.IsUnknown() || other.IsNull() || other.IsUnknown() {
		return false, diags
	}
	var left, right any
	if err := json.Unmarshal([]byte(v.ValueString()), &left); err != nil {
		return false, diags
	}
	if err := json.Unmarshal([]byte(other.ValueString()), &right); err != nil {
		return false, diags
	}
	return reflect.DeepEqual(left, right), diags
}

func (v normalizedJSONValue) ValidateAttribute(_ context.Context, req xattr.ValidateAttributeRequest, resp *xattr.ValidateAttributeResponse) {
	if v.IsNull() || v.IsUnknown() {
		return
	}
	var parsed any
	if err := json.Unmarshal([]byte(v.ValueString()), &parsed); err != nil {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			"Invalid JSON String",
			fmt.Sprintf("Value must be valid JSON: %s", err.Error()),
		)
	}
}

// decodeTemplateData converts Linear's templateData (which may arrive as a JSON-encoded string or a JSON object)
// into a canonical JSON string suitable for HCL / jsonencode comparison.
func decodeTemplateData(raw json.RawMessage) (normalizedJSONValue, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return normalizedJSONValue{basetypes.NewStringValue("{}")}, nil
	}
	var asString string
	if err := json.Unmarshal(raw, &asString); err == nil {
		var parsed any
		if err := json.Unmarshal([]byte(asString), &parsed); err != nil {
			return normalizedJSONValue{}, fmt.Errorf("templateData string is not valid JSON: %w", err)
		}
		canon, err := json.Marshal(parsed)
		if err != nil {
			return normalizedJSONValue{}, err
		}
		return normalizedJSONValue{basetypes.NewStringValue(string(canon))}, nil
	}
	var parsed any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return normalizedJSONValue{}, fmt.Errorf("templateData is not valid JSON: %w", err)
	}
	canon, err := json.Marshal(parsed)
	if err != nil {
		return normalizedJSONValue{}, err
	}
	return normalizedJSONValue{basetypes.NewStringValue(string(canon))}, nil
}

func decodeOptionalJSON(raw json.RawMessage) (normalizedJSONValue, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return normalizedJSONValue{basetypes.NewStringNull()}, nil
	}
	return decodeTemplateData(raw)
}
