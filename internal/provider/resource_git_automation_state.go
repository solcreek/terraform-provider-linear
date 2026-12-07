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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var (
	_ resource.Resource                = (*gitAutomationStateResource)(nil)
	_ resource.ResourceWithConfigure   = (*gitAutomationStateResource)(nil)
	_ resource.ResourceWithImportState = (*gitAutomationStateResource)(nil)
)

func NewGitAutomationStateResource() resource.Resource {
	return &gitAutomationStateResource{}
}

type gitAutomationStateResource struct {
	client *linear.Client
}

type gitAutomationStateResourceModel struct {
	ID             types.String `tfsdk:"id"`
	TeamID         types.String `tfsdk:"team_id"`
	Event          types.String `tfsdk:"event"`
	StateID        types.String `tfsdk:"state_id"`
	TargetBranchID types.String `tfsdk:"target_branch_id"`
	CreatedAt      types.String `tfsdk:"created_at"`
	UpdatedAt      types.String `tfsdk:"updated_at"`
}

func (r *gitAutomationStateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_git_automation_state"
}

func (r *gitAutomationStateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Linear Git automation rule mapping a PR/branch event (`draft`, `start`, `review`, `mergeable`, `merge`) to a team workflow state.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the git automation state rule.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"team_id": schema.StringAttribute{
				MarkdownDescription: "UUID of the Linear team.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"event": schema.StringAttribute{
				MarkdownDescription: "Git automation event trigger: `draft`, `start`, `review`, `mergeable`, or `merge`.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("draft", "start", "review", "mergeable", "merge"),
				},
			},
			"state_id": schema.StringAttribute{
				MarkdownDescription: "Workflow state UUID to transition linked issues into when the event fires.",
				Optional:            true,
			},
			"target_branch_id": schema.StringAttribute{
				MarkdownDescription: "Optional git automation target branch rule UUID.",
				Optional:            true,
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

func (r *gitAutomationStateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (r *gitAutomationStateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan gitAutomationStateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := map[string]any{
		"teamId": plan.TeamID.ValueString(),
		"event":  plan.Event.ValueString(),
	}
	setStringIfKnown(input, "stateId", plan.StateID)
	setStringIfKnown(input, "targetBranchId", plan.TargetBranchID)

	created, err := r.client.CreateGitAutomationState(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Linear git automation state", err.Error())
		return
	}
	mapGitAutomationStateToModel(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *gitAutomationStateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state gitAutomationStateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	items, err := r.client.ListTeamGitAutomationStates(ctx, state.TeamID.ValueString())
	if err != nil {
		if errors.Is(err, linear.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Linear git automation state", err.Error())
		return
	}

	id := state.ID.ValueString()
	for i := range items {
		if items[i].ID == id && items[i].ArchivedAt == nil {
			mapGitAutomationStateToModel(&items[i], &state)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *gitAutomationStateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan gitAutomationStateResourceModel
	var state gitAutomationStateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := map[string]any{}
	setStringUpdate(input, "event", plan.Event, state.Event)
	setNullableStringUpdate(input, "stateId", plan.StateID, state.StateID)
	setNullableStringUpdate(input, "targetBranchId", plan.TargetBranchID, state.TargetBranchID)

	if len(input) > 0 {
		updated, err := r.client.UpdateGitAutomationState(ctx, state.ID.ValueString(), input)
		if err != nil {
			resp.Diagnostics.AddError("Error updating Linear git automation state", err.Error())
			return
		}
		mapGitAutomationStateToModel(updated, &plan)
	} else {
		items, err := r.client.ListTeamGitAutomationStates(ctx, state.TeamID.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Error reading Linear git automation state", err.Error())
			return
		}
		for i := range items {
			if items[i].ID == state.ID.ValueString() {
				mapGitAutomationStateToModel(&items[i], &plan)
				break
			}
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *gitAutomationStateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state gitAutomationStateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteGitAutomationState(ctx, state.ID.ValueString()); err != nil && !errors.Is(err, linear.ErrNotFound) {
		resp.Diagnostics.AddError("Error deleting Linear git automation state", err.Error())
	}
}

func (r *gitAutomationStateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			"Invalid git automation state import ID",
			fmt.Sprintf("Expected <team_key>:<event> (e.g. ENG:review) or <team_key>:<rule_uuid>, got %q.", req.ID),
		)
		return
	}

	team, err := r.client.GetTeamByKey(ctx, parts[0])
	if err != nil {
		resp.Diagnostics.AddError("Error resolving team key for git automation state import", err.Error())
		return
	}
	items, err := r.client.ListTeamGitAutomationStates(ctx, team.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error listing team git automation states for import", err.Error())
		return
	}

	target := parts[1]
	for _, g := range items {
		if g.ArchivedAt != nil {
			continue
		}
		if g.ID == target || (strings.EqualFold(g.Event, target) && g.TargetBranch == nil) {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), g.ID)...)
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("team_id"), team.ID)...)
			return
		}
	}
	resp.Diagnostics.AddError(
		"Git automation state not found",
		fmt.Sprintf("No active git automation state matching %q found in team %q.", target, parts[0]),
	)
}

func mapGitAutomationStateToModel(g *linear.GitAutomationState, m *gitAutomationStateResourceModel) {
	m.ID = types.StringValue(g.ID)
	m.TeamID = refIDOrNull(g.Team)
	m.Event = types.StringValue(g.Event)
	m.StateID = refIDOrNull(g.State)
	m.TargetBranchID = refIDOrNull(g.TargetBranch)
	m.CreatedAt = types.StringValue(g.CreatedAt)
	m.UpdatedAt = types.StringValue(g.UpdatedAt)
}
