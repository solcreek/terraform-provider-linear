package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/numberplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var (
	_ resource.Resource                = (*customerTierResource)(nil)
	_ resource.ResourceWithConfigure   = (*customerTierResource)(nil)
	_ resource.ResourceWithImportState = (*customerTierResource)(nil)
)

func NewCustomerTierResource() resource.Resource {
	return &customerTierResource{}
}

type customerTierResource struct {
	client *linear.Client
}

type customerTierResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	DisplayName types.String `tfsdk:"display_name"`
	Color       types.String `tfsdk:"color"`
	Description types.String `tfsdk:"description"`
	Position    types.Number `tfsdk:"position"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}

func (r *customerTierResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_customer_tier"
}

func (r *customerTierResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Linear customer tier (when Linear Customers is enabled).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the customer tier.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Internal name of the customer tier.",
				Required:            true,
			},
			"display_name": schema.StringAttribute{
				MarkdownDescription: "Display name of the customer tier.",
				Optional:            true,
				Computed:            true,
			},
			"color": schema.StringAttribute{
				MarkdownDescription: "Hex color (e.g. `#8A8F98`).",
				Required:            true,
				Validators:          []validator.String{hexColorValidator()},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description.",
				Optional:            true,
			},
			"position": schema.NumberAttribute{
				MarkdownDescription: "Relative sort position.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Number{
					numberplanmodifier.UseStateForUnknown(),
				},
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "RFC3339 creation timestamp.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "RFC3339 last update timestamp.",
				Computed:            true,
			},
		},
	}
}

func (r *customerTierResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (r *customerTierResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan customerTierResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := map[string]any{
		"name":  plan.Name.ValueString(),
		"color": plan.Color.ValueString(),
	}
	setStringIfKnown(input, "displayName", plan.DisplayName)
	setStringIfKnown(input, "description", plan.Description)
	if pos, ok := numberToFloat64(plan.Position); ok {
		input["position"] = pos
	}

	created, err := r.client.CreateCustomerTier(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Linear customer tier", err.Error())
		return
	}
	mapCustomerTierToModel(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *customerTierResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state customerTierResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ct, err := r.client.GetCustomerTier(ctx, state.ID.ValueString())
	if err != nil {
		if errors.Is(err, linear.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Linear customer tier", err.Error())
		return
	}
	if ct.ArchivedAt != nil {
		resp.State.RemoveResource(ctx)
		return
	}
	mapCustomerTierToModel(ct, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *customerTierResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan customerTierResourceModel
	var state customerTierResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := map[string]any{}
	setStringUpdate(input, "name", plan.Name, state.Name)
	setStringUpdate(input, "displayName", plan.DisplayName, state.DisplayName)
	setStringUpdate(input, "color", plan.Color, state.Color)
	setNullableStringUpdate(input, "description", plan.Description, state.Description)
	if !plan.Position.IsUnknown() && !plan.Position.IsNull() && !plan.Position.Equal(state.Position) {
		if pos, ok := numberToFloat64(plan.Position); ok {
			input["position"] = pos
		}
	}

	var ct *linear.CustomerTier
	var err error
	if len(input) > 0 {
		ct, err = r.client.UpdateCustomerTier(ctx, state.ID.ValueString(), input)
	} else {
		ct, err = r.client.GetCustomerTier(ctx, state.ID.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Error updating Linear customer tier", err.Error())
		return
	}
	mapCustomerTierToModel(ct, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *customerTierResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state customerTierResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteCustomerTier(ctx, state.ID.ValueString()); err != nil && !errors.Is(err, linear.ErrNotFound) {
		resp.Diagnostics.AddError("Error deleting Linear customer tier", err.Error())
	}
}

func (r *customerTierResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if isUUID(req.ID) {
		resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
		return
	}

	items, err := r.client.ListCustomerTiers(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing Linear customer tiers for import", err.Error())
		return
	}
	for _, ct := range items {
		if ct.ArchivedAt == nil && (strings.EqualFold(ct.Name, req.ID) || strings.EqualFold(ct.DisplayName, req.ID)) {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), ct.ID)...)
			return
		}
	}
	resp.Diagnostics.AddError(
		"Customer tier not found",
		fmt.Sprintf("No active customer tier named %q found.", req.ID),
	)
}

func mapCustomerTierToModel(ct *linear.CustomerTier, m *customerTierResourceModel) {
	m.ID = types.StringValue(ct.ID)
	m.Name = types.StringValue(ct.Name)
	m.DisplayName = types.StringValue(ct.DisplayName)
	m.Color = types.StringValue(ct.Color)
	m.Description = stringOrNull(ct.Description)
	m.Position = decimalNumberValue(ct.Position)
	m.CreatedAt = types.StringValue(ct.CreatedAt)
	m.UpdatedAt = types.StringValue(ct.UpdatedAt)
}
