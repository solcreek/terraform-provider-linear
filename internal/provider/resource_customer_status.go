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
	_ resource.Resource                = (*customerStatusResource)(nil)
	_ resource.ResourceWithConfigure   = (*customerStatusResource)(nil)
	_ resource.ResourceWithImportState = (*customerStatusResource)(nil)
)

func NewCustomerStatusResource() resource.Resource {
	return &customerStatusResource{}
}

type customerStatusResource struct {
	client *linear.Client
}

type customerStatusResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	DisplayName types.String `tfsdk:"display_name"`
	Color       types.String `tfsdk:"color"`
	Description types.String `tfsdk:"description"`
	Position    types.Number `tfsdk:"position"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}

func (r *customerStatusResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_customer_status"
}

func (r *customerStatusResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Linear customer lifecycle status (when Linear Customers is enabled).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the customer status.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Internal name of the customer status.",
				Required:            true,
			},
			"display_name": schema.StringAttribute{
				MarkdownDescription: "Display name of the customer status.",
				Optional:            true,
				Computed:            true,
			},
			"color": schema.StringAttribute{
				MarkdownDescription: "Hex color (e.g. `#5E6AD2`).",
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

func (r *customerStatusResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (r *customerStatusResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan customerStatusResourceModel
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

	created, err := r.client.CreateCustomerStatus(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Linear customer status", err.Error())
		return
	}
	mapCustomerStatusToModel(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *customerStatusResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state customerStatusResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	cs, err := r.client.GetCustomerStatus(ctx, state.ID.ValueString())
	if err != nil {
		if errors.Is(err, linear.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Linear customer status", err.Error())
		return
	}
	if cs.ArchivedAt != nil {
		resp.State.RemoveResource(ctx)
		return
	}
	mapCustomerStatusToModel(cs, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *customerStatusResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan customerStatusResourceModel
	var state customerStatusResourceModel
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

	var cs *linear.CustomerStatus
	var err error
	if len(input) > 0 {
		cs, err = r.client.UpdateCustomerStatus(ctx, state.ID.ValueString(), input)
	} else {
		cs, err = r.client.GetCustomerStatus(ctx, state.ID.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Error updating Linear customer status", err.Error())
		return
	}
	mapCustomerStatusToModel(cs, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *customerStatusResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state customerStatusResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteCustomerStatus(ctx, state.ID.ValueString()); err != nil && !errors.Is(err, linear.ErrNotFound) {
		resp.Diagnostics.AddError("Error deleting Linear customer status", err.Error())
	}
}

func (r *customerStatusResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if isUUID(req.ID) {
		resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
		return
	}

	items, err := r.client.ListCustomerStatuses(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing Linear customer statuses for import", err.Error())
		return
	}
	for _, cs := range items {
		if cs.ArchivedAt == nil && (strings.EqualFold(cs.Name, req.ID) || strings.EqualFold(cs.DisplayName, req.ID)) {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), cs.ID)...)
			return
		}
	}
	resp.Diagnostics.AddError(
		"Customer status not found",
		fmt.Sprintf("No active customer status named %q found.", req.ID),
	)
}

func mapCustomerStatusToModel(cs *linear.CustomerStatus, m *customerStatusResourceModel) {
	m.ID = types.StringValue(cs.ID)
	m.Name = types.StringValue(cs.Name)
	m.DisplayName = types.StringValue(cs.DisplayName)
	m.Color = types.StringValue(cs.Color)
	m.Description = stringOrNull(cs.Description)
	m.Position = decimalNumberValue(cs.Position)
	m.CreatedAt = types.StringValue(cs.CreatedAt)
	m.UpdatedAt = types.StringValue(cs.UpdatedAt)
}
