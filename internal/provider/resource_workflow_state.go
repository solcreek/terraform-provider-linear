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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/numberplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var (
	_ resource.Resource                = (*workflowStateResource)(nil)
	_ resource.ResourceWithConfigure   = (*workflowStateResource)(nil)
	_ resource.ResourceWithImportState = (*workflowStateResource)(nil)
)

func NewWorkflowStateResource() resource.Resource {
	return &workflowStateResource{}
}

type workflowStateResource struct {
	client *linear.Client
}

type workflowStateResourceModel struct {
	ID              types.String `tfsdk:"id"`
	TeamID          types.String `tfsdk:"team_id"`
	Name            types.String `tfsdk:"name"`
	Type            types.String `tfsdk:"type"`
	Color           types.String `tfsdk:"color"`
	Description     types.String `tfsdk:"description"`
	Position        types.Number `tfsdk:"position"`
	AdoptExisting   types.Bool   `tfsdk:"adopt_existing"`
	InheritedFromID types.String `tfsdk:"inherited_from_id"`
	CreatedAt       types.String `tfsdk:"created_at"`
	UpdatedAt       types.String `tfsdk:"updated_at"`
}

func (r *workflowStateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workflow_state"
}

func (r *workflowStateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Linear workflow state for a team. Supports adopting default states created automatically by Linear when `adopt_existing = true`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the workflow state.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"team_id": schema.StringAttribute{
				MarkdownDescription: "UUID of the team that owns this workflow state.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Display name of the workflow state (e.g., `In Review`).",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Workflow state category: `triage`, `backlog`, `unstarted`, `started`, `completed`, `canceled`, or `duplicate`. Creating a new `triage` or `duplicate` state requires `adopt_existing = true` or `import`.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf("triage", "backlog", "unstarted", "started", "completed", "canceled", "duplicate"),
				},
			},
			"color": schema.StringAttribute{
				MarkdownDescription: "Hex color of the state (e.g., `#f2c94c`).",
				Required:            true,
				Validators:          []validator.String{hexColorValidator()},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description of the workflow state.",
				Optional:            true,
			},
			"position": schema.NumberAttribute{
				MarkdownDescription: "Relative sort position within the state's type group.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Number{
					numberplanmodifier.UseStateForUnknown(),
				},
			},
			"adopt_existing": schema.BoolAttribute{
				MarkdownDescription: "If `true`, adopts an existing active workflow state on the team matching `(name, type)` (such as default states seeded when a team is created) and updates its color, description, and position. On destroy, adopted states are released from OpenTofu state without archiving them in Linear.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"inherited_from_id": schema.StringAttribute{
				MarkdownDescription: "Parent team workflow state UUID if inherited.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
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

func (r *workflowStateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (r *workflowStateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan workflowStateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	adopt := !plan.AdoptExisting.IsNull() && plan.AdoptExisting.ValueBool()
	if adopt {
		states, err := r.client.ListWorkflowStates(ctx, map[string]any{
			"team": map[string]any{
				"id": map[string]any{"eq": plan.TeamID.ValueString()},
			},
		})
		if err != nil {
			resp.Diagnostics.AddError("Error listing team workflow states for adoption", err.Error())
			return
		}
		for i := range states {
			st := &states[i]
			if st.ArchivedAt == nil && strings.EqualFold(st.Name, plan.Name.ValueString()) && st.Type == plan.Type.ValueString() {
				updateInput := map[string]any{
					"name":  plan.Name.ValueString(),
					"color": plan.Color.ValueString(),
				}
				if !plan.Description.IsNull() && !plan.Description.IsUnknown() {
					updateInput["description"] = plan.Description.ValueString()
				}
				if pos, ok := numberToFloat64(plan.Position); ok {
					updateInput["position"] = pos
				}
				updated, err := r.client.UpdateWorkflowState(ctx, st.ID, updateInput)
				if err != nil {
					resp.Diagnostics.AddError("Error adopting existing Linear workflow state", err.Error())
					return
				}
				mapWorkflowStateToModel(updated, &plan)
				resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
				return
			}
		}
	}

	if plan.Type.ValueString() == "triage" {
		resp.Diagnostics.AddAttributeError(
			path.Root("type"),
			"Cannot create workflow state of type triage",
			"Linear creates the triage state automatically when triage is enabled on a team. Set adopt_existing = true or import the existing triage state instead.",
		)
		return
	}
	if plan.Type.ValueString() == "duplicate" {
		resp.Diagnostics.AddAttributeError(
			path.Root("type"),
			"Cannot create workflow state of type duplicate",
			"Linear creates the Duplicate state automatically for every team. Set adopt_existing = true or import the existing duplicate state instead.",
		)
		return
	}

	input := map[string]any{
		"teamId": plan.TeamID.ValueString(),
		"name":   plan.Name.ValueString(),
		"type":   plan.Type.ValueString(),
		"color":  plan.Color.ValueString(),
	}
	setStringIfKnown(input, "description", plan.Description)
	if pos, ok := numberToFloat64(plan.Position); ok {
		input["position"] = pos
	}

	created, err := r.client.CreateWorkflowState(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Linear workflow state", err.Error())
		return
	}

	mapWorkflowStateToModel(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *workflowStateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state workflowStateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ws, err := r.client.GetWorkflowState(ctx, state.ID.ValueString())
	if err != nil {
		if errors.Is(err, linear.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Linear workflow state", err.Error())
		return
	}
	if ws.ArchivedAt != nil {
		resp.State.RemoveResource(ctx)
		return
	}

	if state.AdoptExisting.IsNull() || state.AdoptExisting.IsUnknown() {
		state.AdoptExisting = types.BoolValue(false)
	}
	mapWorkflowStateToModel(ws, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *workflowStateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan workflowStateResourceModel
	var state workflowStateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := map[string]any{}
	setStringUpdate(input, "name", plan.Name, state.Name)
	setStringUpdate(input, "color", plan.Color, state.Color)
	setNullableStringUpdate(input, "description", plan.Description, state.Description)
	if !plan.Position.IsUnknown() && !plan.Position.IsNull() && !plan.Position.Equal(state.Position) {
		if pos, ok := numberToFloat64(plan.Position); ok {
			input["position"] = pos
		}
	}

	var ws *linear.WorkflowState
	var err error
	if len(input) > 0 {
		ws, err = r.client.UpdateWorkflowState(ctx, state.ID.ValueString(), input)
	} else {
		ws, err = r.client.GetWorkflowState(ctx, state.ID.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Error updating Linear workflow state", err.Error())
		return
	}

	mapWorkflowStateToModel(ws, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *workflowStateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state workflowStateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !state.AdoptExisting.IsNull() && state.AdoptExisting.ValueBool() {
		// Adopted built-in states are released from state without archiving so they do not race with
		// custom states of the same type or fail destroy when they are the last state of their type.
		return
	}

	err := r.client.ArchiveWorkflowState(ctx, state.ID.ValueString())
	if err != nil {
		if errors.Is(err, linear.ErrNotFound) {
			return
		}
		resp.Diagnostics.AddError(
			"Error archiving Linear workflow state",
			fmt.Sprintf("Linear cannot archive a workflow state if it still has active issues or is the last remaining state of its type on an active team: %s", err.Error()),
		)
	}
}

func (r *workflowStateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	raw := req.ID
	if isUUID(raw) {
		resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
		return
	}

	parts := strings.SplitN(raw, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			"Invalid workflow state import ID",
			fmt.Sprintf("Expected a workflow state UUID or <team_key>:<state_name>, got %q.", raw),
		)
		return
	}

	team, err := r.client.GetTeamByKey(ctx, parts[0])
	if err != nil {
		resp.Diagnostics.AddError("Error resolving team key for workflow state import", err.Error())
		return
	}

	states, err := r.client.ListWorkflowStates(ctx, map[string]any{
		"team": map[string]any{"id": map[string]any{"eq": team.ID}},
	})
	if err != nil {
		resp.Diagnostics.AddError("Error listing team workflow states for import", err.Error())
		return
	}

	for _, st := range states {
		if st.ArchivedAt == nil && strings.EqualFold(st.Name, parts[1]) {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), st.ID)...)
			return
		}
	}

	resp.Diagnostics.AddError(
		"Workflow state not found",
		fmt.Sprintf("No active workflow state named %q found in team %q.", parts[1], parts[0]),
	)
}

func mapWorkflowStateToModel(ws *linear.WorkflowState, m *workflowStateResourceModel) {
	m.ID = types.StringValue(ws.ID)
	m.TeamID = refIDOrNull(ws.Team)
	m.Name = types.StringValue(ws.Name)
	m.Type = types.StringValue(ws.Type)
	m.Color = types.StringValue(ws.Color)
	m.Description = stringOrNull(ws.Description)
	m.Position = decimalNumberValue(ws.Position)
	m.InheritedFromID = refIDOrNull(ws.InheritedFrom)
	m.CreatedAt = types.StringValue(ws.CreatedAt)
	m.UpdatedAt = types.StringValue(ws.UpdatedAt)
}
