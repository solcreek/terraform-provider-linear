package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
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
	_ resource.Resource                = (*projectStatusResource)(nil)
	_ resource.ResourceWithConfigure   = (*projectStatusResource)(nil)
	_ resource.ResourceWithImportState = (*projectStatusResource)(nil)
)

func NewProjectStatusResource() resource.Resource {
	return &projectStatusResource{}
}

type projectStatusResource struct {
	client *linear.Client
}

type projectStatusResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Type        types.String `tfsdk:"type"`
	Color       types.String `tfsdk:"color"`
	Description types.String `tfsdk:"description"`
	Indefinite  types.Bool   `tfsdk:"indefinite"`
	Position    types.Number `tfsdk:"position"`
	TeamID      types.String `tfsdk:"team_id"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}

func (r *projectStatusResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_project_status"
}

func (r *projectStatusResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Linear workspace or team project status.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the project status.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Display name of the project status.",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Project status category: `backlog`, `planned`, `started`, `paused`, `completed`, or `canceled`.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("backlog", "planned", "started", "paused", "completed", "canceled"),
				},
			},
			"color": schema.StringAttribute{
				MarkdownDescription: "Hex color (e.g. `#5e6ad2`).",
				Required:            true,
				Validators:          []validator.String{hexColorValidator()},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description.",
				Optional:            true,
			},
			"indefinite": schema.BoolAttribute{
				MarkdownDescription: "Whether projects in this status are indefinite (on hold). Defaults to `false`.",
				Optional:            true,
				Computed:            true,
			},
			"position": schema.NumberAttribute{
				MarkdownDescription: "Sort position within the status type group.",
				Required:            true,
				PlanModifiers: []planmodifier.Number{
					numberplanmodifier.UseStateForUnknown(),
				},
			},
			"team_id": schema.StringAttribute{
				MarkdownDescription: "Optional team UUID if scoped to a team instead of the workspace.",
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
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

func (r *projectStatusResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (r *projectStatusResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan projectStatusResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	pos, _ := numberToFloat64(plan.Position)
	input := map[string]any{
		"name":     plan.Name.ValueString(),
		"type":     plan.Type.ValueString(),
		"color":    plan.Color.ValueString(),
		"position": pos,
	}
	setStringIfKnown(input, "description", plan.Description)
	setBoolIfKnown(input, "indefinite", plan.Indefinite)
	setStringIfKnown(input, "teamId", plan.TeamID)

	created, err := r.client.CreateProjectStatus(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Linear project status", err.Error())
		return
	}
	mapProjectStatusToModel(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *projectStatusResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state projectStatusResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ps, err := r.client.GetProjectStatus(ctx, state.ID.ValueString())
	if err != nil {
		if errors.Is(err, linear.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Linear project status", err.Error())
		return
	}
	if ps.ArchivedAt != nil {
		resp.State.RemoveResource(ctx)
		return
	}
	mapProjectStatusToModel(ps, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *projectStatusResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan projectStatusResourceModel
	var state projectStatusResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := map[string]any{}
	setStringUpdate(input, "name", plan.Name, state.Name)
	setStringUpdate(input, "type", plan.Type, state.Type)
	setStringUpdate(input, "color", plan.Color, state.Color)
	setNullableStringUpdate(input, "description", plan.Description, state.Description)
	setBoolUpdate(input, "indefinite", plan.Indefinite, state.Indefinite)
	if !plan.Position.IsUnknown() && !plan.Position.IsNull() && !plan.Position.Equal(state.Position) {
		if pos, ok := numberToFloat64(plan.Position); ok {
			input["position"] = pos
		}
	}

	var ps *linear.ProjectStatus
	var err error
	if len(input) > 0 {
		ps, err = r.client.UpdateProjectStatus(ctx, state.ID.ValueString(), input)
	} else {
		ps, err = r.client.GetProjectStatus(ctx, state.ID.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Error updating Linear project status", err.Error())
		return
	}
	mapProjectStatusToModel(ps, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *projectStatusResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state projectStatusResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.ArchiveProjectStatus(ctx, state.ID.ValueString()); err != nil && !errors.Is(err, linear.ErrNotFound) {
		resp.Diagnostics.AddError("Error archiving Linear project status", err.Error())
	}
}

func (r *projectStatusResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if isUUID(req.ID) {
		resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
		return
	}

	statuses, err := r.client.ListProjectStatuses(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing Linear project statuses for import", err.Error())
		return
	}
	for _, ps := range statuses {
		if ps.ArchivedAt == nil && strings.EqualFold(ps.Name, req.ID) {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), ps.ID)...)
			return
		}
	}
	resp.Diagnostics.AddError(
		"Project status not found",
		fmt.Sprintf("No active project status named %q found.", req.ID),
	)
}

func mapProjectStatusToModel(ps *linear.ProjectStatus, m *projectStatusResourceModel) {
	m.ID = types.StringValue(ps.ID)
	m.Name = types.StringValue(ps.Name)
	m.Type = types.StringValue(ps.Type)
	m.Color = types.StringValue(ps.Color)
	m.Description = stringOrNull(ps.Description)
	m.Indefinite = types.BoolValue(ps.Indefinite)
	m.Position = decimalNumberValue(ps.Position)
	m.TeamID = refIDOrNull(ps.Team)
	m.CreatedAt = types.StringValue(ps.CreatedAt)
	m.UpdatedAt = types.StringValue(ps.UpdatedAt)
}
