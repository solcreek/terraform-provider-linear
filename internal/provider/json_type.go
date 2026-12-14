package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/attr/xattr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var (
	_ basetypes.StringTypable                    = (*normalizedJSONType)(nil)
	_ basetypes.StringValuableWithSemanticEquals = (*normalizedJSONValue)(nil)
	_ xattr.ValidateableAttribute                = (*normalizedJSONValue)(nil)

	_ basetypes.StringTypable                    = (*templateDataJSONType)(nil)
	_ basetypes.StringValuableWithSemanticEquals = (*templateDataJSONValue)(nil)
	_ xattr.ValidateableAttribute                = (*templateDataJSONValue)(nil)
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
	return jsonSemanticEquals(v.ValueString(), other.ValueString(), nil), diags
}

func (v normalizedJSONValue) ValidateAttribute(_ context.Context, req xattr.ValidateAttributeRequest, resp *xattr.ValidateAttributeResponse) {
	validateJSONString(v.StringValue, req.Path, &resp.Diagnostics)
}

type templateDataJSONType struct {
	basetypes.StringType
}

func (t templateDataJSONType) Equal(o attr.Type) bool {
	_, ok := o.(templateDataJSONType)
	return ok
}

func (t templateDataJSONType) String() string {
	return "templateDataJSONType"
}

func (t templateDataJSONType) ValueFromString(_ context.Context, in basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics) {
	return templateDataJSONValue{StringValue: in}, nil
}

func (t templateDataJSONType) ValueFromTerraform(ctx context.Context, in tftypes.Value) (attr.Value, error) {
	return valueFromTerraformString(ctx, t.StringType, in, t.ValueFromString)
}

func (t templateDataJSONType) ValueType(_ context.Context) attr.Value {
	return templateDataJSONValue{}
}

type templateDataJSONValue struct {
	basetypes.StringValue
}

func (v templateDataJSONValue) Equal(o attr.Value) bool {
	other, ok := o.(templateDataJSONValue)
	if !ok {
		return false
	}
	return v.StringValue.Equal(other.StringValue)
}

func (v templateDataJSONValue) Type(_ context.Context) attr.Type {
	return templateDataJSONType{}
}

func (v templateDataJSONValue) StringSemanticEquals(_ context.Context, newValuable basetypes.StringValuable) (bool, diag.Diagnostics) {
	var diags diag.Diagnostics
	other, ok := newValuable.(templateDataJSONValue)
	if !ok {
		return false, diags
	}
	if v.IsNull() || v.IsUnknown() || other.IsNull() || other.IsUnknown() {
		return false, diags
	}
	return jsonSemanticEquals(v.ValueString(), other.ValueString(), stripRecurringLastRecurredAt), diags
}

func (v templateDataJSONValue) ValidateAttribute(_ context.Context, req xattr.ValidateAttributeRequest, resp *xattr.ValidateAttributeResponse) {
	validateJSONString(v.StringValue, req.Path, &resp.Diagnostics)
}

func valueFromTerraformString(
	ctx context.Context,
	st basetypes.StringType,
	in tftypes.Value,
	conv func(context.Context, basetypes.StringValue) (basetypes.StringValuable, diag.Diagnostics),
) (attr.Value, error) {
	attrValue, err := st.ValueFromTerraform(ctx, in)
	if err != nil {
		return nil, err
	}
	strVal, ok := attrValue.(basetypes.StringValue)
	if !ok {
		return nil, fmt.Errorf("unexpected value type %T", attrValue)
	}
	val, diags := conv(ctx, strVal)
	if diags.HasError() {
		return nil, fmt.Errorf("error converting string value to custom JSON value")
	}
	return val, nil
}

func jsonSemanticEquals(leftStr, rightStr string, transform func(any) any) bool {
	var left, right any
	if err := json.Unmarshal([]byte(leftStr), &left); err != nil {
		return false
	}
	if err := json.Unmarshal([]byte(rightStr), &right); err != nil {
		return false
	}
	if transform != nil {
		left = transform(left)
		right = transform(right)
	}
	return reflect.DeepEqual(left, right)
}

func validateJSONString(v basetypes.StringValue, attrPath path.Path, diags *diag.Diagnostics) {
	if v.IsNull() || v.IsUnknown() {
		return
	}
	var parsed any
	if err := json.Unmarshal([]byte(v.ValueString()), &parsed); err != nil {
		diags.AddAttributeError(
			attrPath,
			"Invalid JSON String",
			fmt.Sprintf("Value must be valid JSON: %s", err.Error()),
		)
	}
}

// decodeRawJSONAny decodes Linear's JSON payload (which may arrive wire-encoded as a JSON string
// or directly as a JSON object/array/value) into an untyped Go value.
func decodeRawJSONAny(raw json.RawMessage) (any, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return map[string]any{}, nil
	}
	var asString string
	if err := json.Unmarshal(raw, &asString); err == nil {
		var parsed any
		if err := json.Unmarshal([]byte(asString), &parsed); err != nil {
			return nil, fmt.Errorf("templateData string is not valid JSON: %w", err)
		}
		return parsed, nil
	}
	var parsed any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("templateData is not valid JSON: %w", err)
	}
	return parsed, nil
}

// stripRecurringLastRecurredAt returns a shallow-cloned JSON object with schedule.lastRecurredAt removed,
// without mutating the caller's map. Linear updates schedule.lastRecurredAt automatically each time a
// recurringIssue template fires.
func stripRecurringLastRecurredAt(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	sched, ok := m["schedule"].(map[string]any)
	if !ok {
		return v
	}
	if _, hasLast := sched["lastRecurredAt"]; !hasLast {
		return v
	}

	out := make(map[string]any, len(m))
	for k, val := range m {
		out[k] = val
	}
	schedCopy := make(map[string]any, len(sched))
	for k, val := range sched {
		if k == "lastRecurredAt" {
			continue
		}
		schedCopy[k] = val
	}
	out["schedule"] = schedCopy
	return out
}

// extractRecurringLastRecurredAt extracts Linear's live schedule.lastRecurredAt cursor from wire templateData.
func extractRecurringLastRecurredAt(raw json.RawMessage) (any, bool) {
	parsed, err := decodeRawJSONAny(raw)
	if err != nil {
		return nil, false
	}
	m, ok := parsed.(map[string]any)
	if !ok {
		return nil, false
	}
	sched, ok := m["schedule"].(map[string]any)
	if !ok {
		return nil, false
	}
	val, ok := sched["lastRecurredAt"]
	if !ok || val == nil {
		return nil, false
	}
	return val, true
}

// applyLiveRecurringLastRecurredAt overwrites schedule.lastRecurredAt with Linear's live cursor,
// or removes any configured cursor when Linear has not recorded one yet.
func applyLiveRecurringLastRecurredAt(sched map[string]any, liveRaw json.RawMessage) {
	if lastRecurredAt, ok := extractRecurringLastRecurredAt(liveRaw); ok {
		sched["lastRecurredAt"] = lastRecurredAt
	} else {
		delete(sched, "lastRecurredAt")
	}
}

// decodeTemplateData converts Linear's wire payload into a canonical JSON string suitable for HCL / jsonencode comparison.
func decodeTemplateData(raw json.RawMessage) (normalizedJSONValue, error) {
	parsed, err := decodeRawJSONAny(raw)
	if err != nil {
		return normalizedJSONValue{}, err
	}
	canon, err := json.Marshal(parsed)
	if err != nil {
		return normalizedJSONValue{}, err
	}
	return normalizedJSONValue{basetypes.NewStringValue(string(canon))}, nil
}

// decodeTemplateDataForType converts Linear's templateData into a canonical JSON string for linear_template,
// stripping server-managed schedule.lastRecurredAt for recurringIssue templates.
func decodeTemplateDataForType(raw json.RawMessage, tplType string) (templateDataJSONValue, error) {
	parsed, err := decodeRawJSONAny(raw)
	if err != nil {
		return templateDataJSONValue{}, err
	}
	if tplType == "recurringIssue" {
		parsed = stripRecurringLastRecurredAt(parsed)
	}
	canon, err := json.Marshal(parsed)
	if err != nil {
		return templateDataJSONValue{}, err
	}
	return templateDataJSONValue{basetypes.NewStringValue(string(canon))}, nil
}

func decodeOptionalJSON(raw json.RawMessage) (normalizedJSONValue, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return normalizedJSONValue{basetypes.NewStringNull()}, nil
	}
	return decodeTemplateData(raw)
}
