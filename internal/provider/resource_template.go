package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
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
	_ resource.Resource                = (*templateResource)(nil)
	_ resource.ResourceWithConfigure   = (*templateResource)(nil)
	_ resource.ResourceWithImportState = (*templateResource)(nil)
)

func NewTemplateResource() resource.Resource {
	return &templateResource{}
}

type templateResource struct {
	client *linear.Client
}

type templateResourceModel struct {
	ID           types.String          `tfsdk:"id"`
	Name         types.String          `tfsdk:"name"`
	Type         types.String          `tfsdk:"type"`
	TemplateData templateDataJSONValue `tfsdk:"template_data"`
	Description  types.String          `tfsdk:"description"`
	Icon         types.String          `tfsdk:"icon"`
	Color        types.String          `tfsdk:"color"`
	TeamID       types.String          `tfsdk:"team_id"`
	SortOrder    types.Number          `tfsdk:"sort_order"`
	CreatedAt    types.String          `tfsdk:"created_at"`
	UpdatedAt    types.String          `tfsdk:"updated_at"`
}

func (r *templateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_template"
}

func (r *templateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Linear workspace or team template (`issue`, `project`, `document`, `releaseNote`, or `recurringIssue`).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the template.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Display name of the template.",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Template type: `issue`, `project`, `document`, `releaseNote`, or `recurringIssue`.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("issue", "project", "document", "releaseNote", "recurringIssue"),
				},
			},
			"template_data": schema.StringAttribute{
				CustomType:          templateDataJSONType{},
				MarkdownDescription: "JSON payload defining the template fields (use `jsonencode(...)`). Semantically compared so key ordering differences do not cause drift; for `recurringIssue` templates, Linear's server-managed `schedule.lastRecurredAt` cursor is also ignored for drift and preserved across updates.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description of the template.",
				Optional:            true,
			},
			"icon": schema.StringAttribute{
				MarkdownDescription: "Optional icon name.",
				Optional:            true,
			},
			"color": schema.StringAttribute{
				MarkdownDescription: "Optional hex color (e.g. `#5e6ad2`).",
				Optional:            true,
				Validators:          []validator.String{hexColorValidator()},
			},
			"team_id": schema.StringAttribute{
				MarkdownDescription: "Optional team UUID. Omit for a workspace-wide template.",
				Optional:            true,
			},
			"sort_order": schema.NumberAttribute{
				MarkdownDescription: "Relative sort order.",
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

func (r *templateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (r *templateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan templateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var parsedData any
	if err := json.Unmarshal([]byte(plan.TemplateData.ValueString()), &parsedData); err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("template_data"), "Invalid template_data JSON", err.Error())
		return
	}

	input := map[string]any{
		"name":         plan.Name.ValueString(),
		"type":         plan.Type.ValueString(),
		"templateData": parsedData,
	}
	setStringIfKnown(input, "description", plan.Description)
	setStringIfKnown(input, "icon", plan.Icon)
	setStringIfKnown(input, "color", plan.Color)
	setStringIfKnown(input, "teamId", plan.TeamID)
	if so, ok := numberToFloat64(plan.SortOrder); ok {
		input["sortOrder"] = so
	}

	savedPlanTD := plan.TemplateData
	created, err := r.client.CreateTemplate(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Linear template", err.Error())
		return
	}
	mapTemplateToModel(created, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	preserveEquivalentTemplateData(ctx, savedPlanTD, &plan.TemplateData, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *templateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state templateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tpl, err := r.client.GetTemplate(ctx, state.ID.ValueString())
	if err != nil {
		if errors.Is(err, linear.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Linear template", err.Error())
		return
	}
	if tpl.ArchivedAt != nil {
		resp.State.RemoveResource(ctx)
		return
	}

	priorTD := state.TemplateData
	mapTemplateToModel(tpl, &state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	preserveEquivalentTemplateData(ctx, priorTD, &state.TemplateData, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *templateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan templateResourceModel
	var state templateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	savedPlanTD := plan.TemplateData
	input := map[string]any{}
	setStringUpdate(input, "name", plan.Name, state.Name)
	setNullableStringUpdate(input, "description", plan.Description, state.Description)
	setNullableStringUpdate(input, "icon", plan.Icon, state.Icon)
	setNullableStringUpdate(input, "color", plan.Color, state.Color)
	setNullableStringUpdate(input, "teamId", plan.TeamID, state.TeamID)
	if !plan.SortOrder.IsUnknown() && !plan.SortOrder.IsNull() && !plan.SortOrder.Equal(state.SortOrder) {
		if so, ok := numberToFloat64(plan.SortOrder); ok {
			input["sortOrder"] = so
		}
	}

	eq, d := plan.TemplateData.StringSemanticEquals(ctx, state.TemplateData)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !eq {
		var parsedData any
		if err := json.Unmarshal([]byte(plan.TemplateData.ValueString()), &parsedData); err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("template_data"), "Invalid template_data JSON", err.Error())
			return
		}
		if plan.Type.ValueString() == "recurringIssue" {
			if m, ok := parsedData.(map[string]any); ok {
				if sched, ok := m["schedule"].(map[string]any); ok {
					if _, hasLast := sched["lastRecurredAt"]; !hasLast {
						live, err := r.client.GetTemplate(ctx, state.ID.ValueString())
						if err != nil {
							resp.Diagnostics.AddError("Error reading live Linear template before update", err.Error())
							return
						}
						if lastRecurredAt, ok := extractRecurringLastRecurredAt(live.TemplateData); ok {
							sched["lastRecurredAt"] = lastRecurredAt
						}
					}
				}
			}
		}
		input["templateData"] = parsedData
	}

	var tpl *linear.Template
	var err error
	if len(input) > 0 {
		tpl, err = r.client.UpdateTemplate(ctx, state.ID.ValueString(), input)
	} else {
		tpl, err = r.client.GetTemplate(ctx, state.ID.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Error updating Linear template", err.Error())
		return
	}

	mapTemplateToModel(tpl, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	preserveEquivalentTemplateData(ctx, savedPlanTD, &plan.TemplateData, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *templateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state templateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteTemplate(ctx, state.ID.ValueString()); err != nil && !errors.Is(err, linear.ErrNotFound) {
		resp.Diagnostics.AddError("Error deleting Linear template", err.Error())
	}
}

func (r *templateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func preserveEquivalentTemplateData(ctx context.Context, prior templateDataJSONValue, dst *templateDataJSONValue, diags *diag.Diagnostics) {
	if prior.IsNull() || prior.IsUnknown() {
		return
	}
	eq, d := prior.StringSemanticEquals(ctx, *dst)
	diags.Append(d...)
	if !diags.HasError() && eq {
		*dst = prior
	}
}

func mapTemplateToModel(tpl *linear.Template, m *templateResourceModel, diags *diag.Diagnostics) {
	m.ID = types.StringValue(tpl.ID)
	m.Name = types.StringValue(tpl.Name)
	m.Type = types.StringValue(tpl.Type)
	m.Description = stringOrNull(tpl.Description)
	m.Icon = stringOrNull(tpl.Icon)
	m.Color = stringOrNull(tpl.Color)
	m.TeamID = refIDOrNull(tpl.Team)
	m.SortOrder = decimalNumberValue(tpl.SortOrder)
	m.CreatedAt = types.StringValue(tpl.CreatedAt)
	m.UpdatedAt = types.StringValue(tpl.UpdatedAt)

	td, err := decodeTemplateDataForType(tpl.TemplateData, tpl.Type)
	if err != nil {
		diags.AddError("Error decoding templateData from Linear", fmt.Sprintf("template %s: %s", tpl.ID, err.Error()))
		return
	}
	m.TemplateData = td
}
