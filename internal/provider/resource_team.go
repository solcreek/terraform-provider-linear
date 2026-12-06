package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var (
	_ resource.Resource                = (*teamResource)(nil)
	_ resource.ResourceWithConfigure   = (*teamResource)(nil)
	_ resource.ResourceWithImportState = (*teamResource)(nil)
)

func NewTeamResource() resource.Resource {
	return &teamResource{}
}

type teamResource struct {
	client *linear.Client
}

type teamSecuritySettingsModel struct {
	AgentSkillsManagement types.String `tfsdk:"agent_skills_management"`
	AutomationManagement  types.String `tfsdk:"automation_management"`
	IssueSharing          types.String `tfsdk:"issue_sharing"`
	LabelManagement       types.String `tfsdk:"label_management"`
	MemberManagement      types.String `tfsdk:"member_management"`
	PinnedViewManagement  types.String `tfsdk:"pinned_view_management"`
	TeamManagement        types.String `tfsdk:"team_management"`
	TemplateManagement    types.String `tfsdk:"template_management"`
}

type teamResourceModel struct {
	ID                             types.String               `tfsdk:"id"`
	Key                            types.String               `tfsdk:"key"`
	Name                           types.String               `tfsdk:"name"`
	Description                    types.String               `tfsdk:"description"`
	Icon                           types.String               `tfsdk:"icon"`
	Color                          types.String               `tfsdk:"color"`
	Timezone                       types.String               `tfsdk:"timezone"`
	Private                        types.Bool                 `tfsdk:"private"`
	Visibility                     types.String               `tfsdk:"visibility"`
	ParentID                       types.String               `tfsdk:"parent_id"`
	CopySettingsFromTeamID         types.String               `tfsdk:"copy_settings_from_team_id"`
	AutoArchivePeriod              types.Float64              `tfsdk:"auto_archive_period"`
	AutoClosePeriod                types.Float64              `tfsdk:"auto_close_period"`
	AutoCloseStateID               types.String               `tfsdk:"auto_close_state_id"`
	AutoCloseChildIssues           types.Bool                 `tfsdk:"auto_close_child_issues"`
	AutoCloseParentIssues          types.Bool                 `tfsdk:"auto_close_parent_issues"`
	CyclesEnabled                  types.Bool                 `tfsdk:"cycles_enabled"`
	CycleDuration                  types.Int64                `tfsdk:"cycle_duration"`
	CycleCooldownTime              types.Int64                `tfsdk:"cycle_cooldown_time"`
	CycleStartDay                  types.Int64                `tfsdk:"cycle_start_day"`
	CycleLockToActive              types.Bool                 `tfsdk:"cycle_lock_to_active"`
	CycleIssueAutoAssignStarted    types.Bool                 `tfsdk:"cycle_issue_auto_assign_started"`
	CycleIssueAutoAssignCompleted  types.Bool                 `tfsdk:"cycle_issue_auto_assign_completed"`
	UpcomingCycleCount             types.Int64                `tfsdk:"upcoming_cycle_count"`
	TriageEnabled                  types.Bool                 `tfsdk:"triage_enabled"`
	RequirePriorityToLeaveTriage   types.Bool                 `tfsdk:"require_priority_to_leave_triage"`
	DefaultIssueEstimate           types.Float64              `tfsdk:"default_issue_estimate"`
	IssueEstimationType            types.String               `tfsdk:"issue_estimation_type"`
	IssueEstimationAllowZero       types.Bool                 `tfsdk:"issue_estimation_allow_zero"`
	IssueEstimationExtended        types.Bool                 `tfsdk:"issue_estimation_extended"`
	GroupIssueHistory              types.Bool                 `tfsdk:"group_issue_history"`
	SetIssueSortOrderOnStateChange types.String               `tfsdk:"set_issue_sort_order_on_state_change"`
	InitiativesEnabled             types.Bool                 `tfsdk:"initiatives_enabled"`
	InheritWorkflowStatuses        types.Bool                 `tfsdk:"inherit_workflow_statuses"`
	InheritIssueEstimation         types.Bool                 `tfsdk:"inherit_issue_estimation"`
	AIDiscussionSummariesEnabled   types.Bool                 `tfsdk:"ai_discussion_summaries_enabled"`
	AIThreadSummariesEnabled       types.Bool                 `tfsdk:"ai_thread_summaries_enabled"`
	AllMembersCanJoin              types.Bool                 `tfsdk:"all_members_can_join"`
	JoinByDefault                  types.Bool                 `tfsdk:"join_by_default"`
	DefaultIssueStateID            types.String               `tfsdk:"default_issue_state_id"`
	DefaultProjectTemplateID       types.String               `tfsdk:"default_project_template_id"`
	DefaultTemplateForMembersID    types.String               `tfsdk:"default_template_for_members_id"`
	DefaultTemplateForNonMembersID types.String               `tfsdk:"default_template_for_non_members_id"`
	SecuritySettings               types.Object               `tfsdk:"security_settings"`
	CreatedAt                      types.String               `tfsdk:"created_at"`
	UpdatedAt                      types.String               `tfsdk:"updated_at"`
}

var securitySettingsAttrTypes = map[string]attr.Type{
	"agent_skills_management": types.StringType,
	"automation_management":   types.StringType,
	"issue_sharing":           types.StringType,
	"label_management":        types.StringType,
	"member_management":       types.StringType,
	"pinned_view_management":  types.StringType,
	"team_management":         types.StringType,
	"template_management":     types.StringType,
}

func (r *teamResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team"
}

func teamRoleAttribute(desc string) schema.StringAttribute {
	return schema.StringAttribute{
		MarkdownDescription: desc,
		Optional:            true,
		Computed:            true,
		Validators: []validator.String{
			stringvalidator.OneOf("member", "owner"),
		},
	}
}

func (r *teamResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Linear team, including cycles, triage, estimation, sub-team inheritance, AI summaries, and Business/Enterprise security settings.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the team.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Display name of the team.",
				Required:            true,
			},
			"key": schema.StringAttribute{
				MarkdownDescription: "Short team key (e.g., `ENG`). If omitted, Linear generates one from the team name.",
				Optional:            true,
				Computed:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Team description.",
				Optional:            true,
			},
			"icon": schema.StringAttribute{
				MarkdownDescription: "Team icon name.",
				Optional:            true,
			},
			"color": schema.StringAttribute{
				MarkdownDescription: "Team hex color (e.g., `#5e6ad2`).",
				Optional:            true,
				Validators:          []validator.String{hexColorValidator()},
			},
			"timezone": schema.StringAttribute{
				MarkdownDescription: "IANA timezone of the team (defaults to `America/Los_Angeles`).",
				Optional:            true,
				Computed:            true,
			},
			"private": schema.BoolAttribute{
				MarkdownDescription: "Whether the team is private (available on Business/Enterprise plans).",
				Optional:            true,
				Computed:            true,
			},
			"visibility": schema.StringAttribute{
				MarkdownDescription: "Computed visibility of the team (`public`, `private`, or `restricted`).",
				Computed:            true,
			},
			"parent_id": schema.StringAttribute{
				MarkdownDescription: "UUID of the parent team when configuring a sub-team.",
				Optional:            true,
			},
			"copy_settings_from_team_id": schema.StringAttribute{
				MarkdownDescription: "UUID of an existing team to copy initial settings and workflow states from at creation time.",
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"auto_archive_period": schema.Float64Attribute{
				MarkdownDescription: "Months after which closed issues are auto-archived (`0` disables).",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Float64{float64validator.AtLeast(0)},
			},
			"auto_close_period": schema.Float64Attribute{
				MarkdownDescription: "Months after which stale issues are auto-closed.",
				Optional:            true,
				Validators:          []validator.Float64{float64validator.AtLeast(0)},
			},
			"auto_close_state_id": schema.StringAttribute{
				MarkdownDescription: "Canceled workflow state UUID assigned to auto-closed issues.",
				Optional:            true,
			},
			"auto_close_child_issues": schema.BoolAttribute{
				MarkdownDescription: "Automatically close sub-issues when their parent issue is closed.",
				Optional:            true,
				Computed:            true,
			},
			"auto_close_parent_issues": schema.BoolAttribute{
				MarkdownDescription: "Automatically close a parent issue when all its sub-issues are closed.",
				Optional:            true,
				Computed:            true,
			},
			"cycles_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether cycles are enabled for the team.",
				Optional:            true,
				Computed:            true,
			},
			"cycle_duration": schema.Int64Attribute{
				MarkdownDescription: "Duration of each cycle in weeks.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Int64{int64validator.AtLeast(1)},
			},
			"cycle_cooldown_time": schema.Int64Attribute{
				MarkdownDescription: "Cooldown period between cycles in weeks.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Int64{int64validator.AtLeast(0)},
			},
			"cycle_start_day": schema.Int64Attribute{
				MarkdownDescription: "Day of the week a new cycle starts (`0` = Sunday .. `6` = Saturday).",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Int64{int64validator.Between(0, 6)},
			},
			"cycle_lock_to_active": schema.BoolAttribute{
				MarkdownDescription: "Only allow issues with cycles in Active Issues.",
				Optional:            true,
				Computed:            true,
			},
			"cycle_issue_auto_assign_started": schema.BoolAttribute{
				MarkdownDescription: "Auto-assign started issues to the active cycle.",
				Optional:            true,
				Computed:            true,
			},
			"cycle_issue_auto_assign_completed": schema.BoolAttribute{
				MarkdownDescription: "Auto-assign completed issues to the active cycle.",
				Optional:            true,
				Computed:            true,
			},
			"upcoming_cycle_count": schema.Int64Attribute{
				MarkdownDescription: "Number of upcoming cycles to keep created.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Int64{int64validator.AtLeast(0)},
			},
			"triage_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether triage mode is enabled for the team.",
				Optional:            true,
				Computed:            true,
			},
			"require_priority_to_leave_triage": schema.BoolAttribute{
				MarkdownDescription: "Whether an issue requires a priority before leaving triage.",
				Optional:            true,
				Computed:            true,
			},
			"default_issue_estimate": schema.Float64Attribute{
				MarkdownDescription: "Default estimate for unestimated issues.",
				Optional:            true,
				Computed:            true,
			},
			"issue_estimation_type": schema.StringAttribute{
				MarkdownDescription: "Estimation scale: `notUsed`, `exponential`, `fibonacci`, `linear`, or `tShirt`.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("notUsed", "exponential", "fibonacci", "linear", "tShirt"),
				},
			},
			"issue_estimation_allow_zero": schema.BoolAttribute{
				MarkdownDescription: "Allow zero in issue estimates.",
				Optional:            true,
				Computed:            true,
			},
			"issue_estimation_extended": schema.BoolAttribute{
				MarkdownDescription: "Add extended points to the estimation scale.",
				Optional:            true,
				Computed:            true,
			},
			"group_issue_history": schema.BoolAttribute{
				MarkdownDescription: "Group recent issue history entries.",
				Optional:            true,
				Computed:            true,
			},
			"set_issue_sort_order_on_state_change": schema.StringAttribute{
				MarkdownDescription: "Where to move issues when changing state (e.g., `bottom`, `top`).",
				Optional:            true,
				Computed:            true,
			},
			"initiatives_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether initiatives appear in the team sidebar.",
				Optional:            true,
				Computed:            true,
			},
			"inherit_workflow_statuses": schema.BoolAttribute{
				MarkdownDescription: "Whether a sub-team inherits workflow states from its parent team.",
				Optional:            true,
				Computed:            true,
			},
			"inherit_issue_estimation": schema.BoolAttribute{
				MarkdownDescription: "Whether a sub-team inherits estimation settings from its parent team.",
				Optional:            true,
				Computed:            true,
			},
			"ai_discussion_summaries_enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable AI discussion summaries for issues in this team.",
				Optional:            true,
				Computed:            true,
			},
			"ai_thread_summaries_enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable AI thread summaries in this team.",
				Optional:            true,
				Computed:            true,
			},
			"all_members_can_join": schema.BoolAttribute{
				MarkdownDescription: "Whether all workspace members can join this public team.",
				Optional:            true,
				Computed:            true,
			},
			"join_by_default": schema.BoolAttribute{
				MarkdownDescription: "Whether new workspace users join this team by default (requires admin/owner).",
				Optional:            true,
				Computed:            true,
			},
			"default_issue_state_id": schema.StringAttribute{
				MarkdownDescription: "Default workflow state UUID for newly created issues.",
				Optional:            true,
				Computed:            true,
			},
			"default_project_template_id": schema.StringAttribute{
				MarkdownDescription: "Default project template UUID for this team.",
				Optional:            true,
			},
			"default_template_for_members_id": schema.StringAttribute{
				MarkdownDescription: "Default issue template UUID for team members.",
				Optional:            true,
			},
			"default_template_for_non_members_id": schema.StringAttribute{
				MarkdownDescription: "Default issue template UUID for non-members.",
				Optional:            true,
			},
			"security_settings": schema.SingleNestedAttribute{
				MarkdownDescription: "Role-based team security restrictions (Business/Enterprise plans).",
				Optional:            true,
				Computed:            true,
				Attributes: map[string]schema.Attribute{
					"agent_skills_management": teamRoleAttribute("Minimum role (`member` or `owner`) to manage agent skills."),
					"automation_management":   teamRoleAttribute("Minimum role (`member` or `owner`) to manage loops/automations."),
					"issue_sharing":           teamRoleAttribute("Minimum role (`member` or `owner`) to share issues externally."),
					"label_management":        teamRoleAttribute("Minimum role (`member` or `owner`) to manage team labels."),
					"member_management":       teamRoleAttribute("Minimum role (`member` or `owner`) to manage team members."),
					"pinned_view_management":  teamRoleAttribute("Minimum role (`member` or `owner`) to manage pinned views."),
					"team_management":         teamRoleAttribute("Minimum role (`member` or `owner`) to manage team settings."),
					"template_management":     teamRoleAttribute("Minimum role (`member` or `owner`) to manage team templates."),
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

func (r *teamResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (r *teamResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan teamResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createInput := buildTeamCreateInput(&plan)
	var copyFrom *string
	if !plan.CopySettingsFromTeamID.IsNull() && !plan.CopySettingsFromTeamID.IsUnknown() {
		v := plan.CopySettingsFromTeamID.ValueString()
		copyFrom = &v
	}

	created, err := r.client.CreateTeam(ctx, createInput, copyFrom)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Linear team", err.Error())
		return
	}

	updateOnly := buildTeamUpdateOnlyFields(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if len(updateOnly) > 0 {
		updated, err := r.client.UpdateTeamWithRetry(ctx, created.ID, updateOnly)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error applying post-create team settings",
				fmt.Sprintf("Team %s (%s) was created, but applying update-only fields failed: %s", created.Name, created.ID, err.Error()),
			)
			return
		}
		created = updated
	}

	mapTeamToModel(ctx, created, &plan, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *teamResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state teamResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	team, err := r.client.GetTeam(ctx, state.ID.ValueString())
	if err != nil {
		if errors.Is(err, linear.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Linear team", err.Error())
		return
	}
	if team.ArchivedAt != nil {
		resp.State.RemoveResource(ctx)
		return
	}

	mapTeamToModel(ctx, team, &state, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *teamResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan teamResourceModel
	var state teamResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateInput := buildTeamUpdateInput(ctx, &plan, &state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var updated *linear.Team
	var err error
	if len(updateInput) > 0 {
		updated, err = r.client.UpdateTeam(ctx, state.ID.ValueString(), updateInput)
	} else {
		updated, err = r.client.GetTeam(ctx, state.ID.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Error updating Linear team", err.Error())
		return
	}

	mapTeamToModel(ctx, updated, &plan, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *teamResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state teamResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteTeam(ctx, state.ID.ValueString())
	if err != nil {
		if errors.Is(err, linear.ErrNotFound) {
			return
		}
		resp.Diagnostics.AddError(
			"Error deleting Linear team",
			fmt.Sprintf("Linear teamDelete schedules deletion with a 30-day grace period and cannot delete the workspace's last active team: %s", err.Error()),
		)
	}
}

func (r *teamResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idOrKey := req.ID
	if isUUID(idOrKey) {
		resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
		return
	}

	team, err := r.client.GetTeamByKey(ctx, idOrKey)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error importing Linear team",
			fmt.Sprintf("Could not resolve team key %q: %s", idOrKey, err.Error()),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), team.ID)...)
}

func buildTeamCreateInput(m *teamResourceModel) map[string]any {
	input := map[string]any{
		"name": m.Name.ValueString(),
	}
	setStringIfKnown(input, "key", m.Key)
	setStringIfKnown(input, "description", m.Description)
	setStringIfKnown(input, "icon", m.Icon)
	setStringIfKnown(input, "color", m.Color)
	setStringIfKnown(input, "timezone", m.Timezone)
	setBoolIfKnown(input, "private", m.Private)
	setStringIfKnown(input, "parentId", m.ParentID)
	setFloat64IfKnown(input, "autoArchivePeriod", m.AutoArchivePeriod)
	setFloat64IfKnown(input, "autoClosePeriod", m.AutoClosePeriod)
	setStringIfKnown(input, "autoCloseStateId", m.AutoCloseStateID)
	setBoolIfKnown(input, "cyclesEnabled", m.CyclesEnabled)
	setInt64IfKnown(input, "cycleDuration", m.CycleDuration)
	setInt64IfKnown(input, "cycleCooldownTime", m.CycleCooldownTime)
	setInt64IfKnown(input, "cycleStartDay", m.CycleStartDay)
	setBoolIfKnown(input, "cycleLockToActive", m.CycleLockToActive)
	setBoolIfKnown(input, "cycleIssueAutoAssignStarted", m.CycleIssueAutoAssignStarted)
	setBoolIfKnown(input, "cycleIssueAutoAssignCompleted", m.CycleIssueAutoAssignCompleted)
	setInt64IfKnown(input, "upcomingCycleCount", m.UpcomingCycleCount)
	setBoolIfKnown(input, "triageEnabled", m.TriageEnabled)
	setBoolIfKnown(input, "requirePriorityToLeaveTriage", m.RequirePriorityToLeaveTriage)
	setFloat64IfKnown(input, "defaultIssueEstimate", m.DefaultIssueEstimate)
	setStringIfKnown(input, "issueEstimationType", m.IssueEstimationType)
	setBoolIfKnown(input, "issueEstimationAllowZero", m.IssueEstimationAllowZero)
	setBoolIfKnown(input, "issueEstimationExtended", m.IssueEstimationExtended)
	setBoolIfKnown(input, "groupIssueHistory", m.GroupIssueHistory)
	setStringIfKnown(input, "setIssueSortOrderOnStateChange", m.SetIssueSortOrderOnStateChange)
	setBoolIfKnown(input, "initiativesEnabled", m.InitiativesEnabled)
	setBoolIfKnown(input, "inheritWorkflowStatuses", m.InheritWorkflowStatuses)
	setBoolIfKnown(input, "inheritIssueEstimation", m.InheritIssueEstimation)
	setStringIfKnown(input, "defaultProjectTemplateId", m.DefaultProjectTemplateID)
	setStringIfKnown(input, "defaultTemplateForMembersId", m.DefaultTemplateForMembersID)
	setStringIfKnown(input, "defaultTemplateForNonMembersId", m.DefaultTemplateForNonMembersID)
	return input
}

func buildTeamUpdateOnlyFields(ctx context.Context, m *teamResourceModel, diags *diag.Diagnostics) map[string]any {
	input := map[string]any{}
	setBoolIfKnown(input, "aiDiscussionSummariesEnabled", m.AIDiscussionSummariesEnabled)
	setBoolIfKnown(input, "aiThreadSummariesEnabled", m.AIThreadSummariesEnabled)
	setBoolIfKnown(input, "allMembersCanJoin", m.AllMembersCanJoin)
	setBoolIfKnown(input, "autoCloseChildIssues", m.AutoCloseChildIssues)
	setBoolIfKnown(input, "autoCloseParentIssues", m.AutoCloseParentIssues)
	setBoolIfKnown(input, "joinByDefault", m.JoinByDefault)
	setStringIfKnown(input, "defaultIssueStateId", m.DefaultIssueStateID)
	if sec := buildSecuritySettingsMap(ctx, m.SecuritySettings, diags); len(sec) > 0 {
		input["securitySettings"] = sec
	}
	return input
}

func buildTeamUpdateInput(ctx context.Context, plan, state *teamResourceModel, diags *diag.Diagnostics) map[string]any {
	input := map[string]any{}

	if !plan.Name.Equal(state.Name) {
		input["name"] = plan.Name.ValueString()
	}
	setStringUpdate(input, "key", plan.Key, state.Key)
	setNullableStringUpdate(input, "description", plan.Description, state.Description)
	setNullableStringUpdate(input, "icon", plan.Icon, state.Icon)
	setNullableStringUpdate(input, "color", plan.Color, state.Color)
	setStringUpdate(input, "timezone", plan.Timezone, state.Timezone)
	setBoolUpdate(input, "private", plan.Private, state.Private)
	setNullableStringUpdate(input, "parentId", plan.ParentID, state.ParentID)
	setFloat64Update(input, "autoArchivePeriod", plan.AutoArchivePeriod, state.AutoArchivePeriod)
	setNullableFloat64Update(input, "autoClosePeriod", plan.AutoClosePeriod, state.AutoClosePeriod)
	setNullableStringUpdate(input, "autoCloseStateId", plan.AutoCloseStateID, state.AutoCloseStateID)
	setBoolUpdate(input, "autoCloseChildIssues", plan.AutoCloseChildIssues, state.AutoCloseChildIssues)
	setBoolUpdate(input, "autoCloseParentIssues", plan.AutoCloseParentIssues, state.AutoCloseParentIssues)
	setBoolUpdate(input, "cyclesEnabled", plan.CyclesEnabled, state.CyclesEnabled)
	setInt64Update(input, "cycleDuration", plan.CycleDuration, state.CycleDuration)
	setInt64Update(input, "cycleCooldownTime", plan.CycleCooldownTime, state.CycleCooldownTime)
	setInt64Update(input, "cycleStartDay", plan.CycleStartDay, state.CycleStartDay)
	setBoolUpdate(input, "cycleLockToActive", plan.CycleLockToActive, state.CycleLockToActive)
	setBoolUpdate(input, "cycleIssueAutoAssignStarted", plan.CycleIssueAutoAssignStarted, state.CycleIssueAutoAssignStarted)
	setBoolUpdate(input, "cycleIssueAutoAssignCompleted", plan.CycleIssueAutoAssignCompleted, state.CycleIssueAutoAssignCompleted)
	setInt64Update(input, "upcomingCycleCount", plan.UpcomingCycleCount, state.UpcomingCycleCount)
	setBoolUpdate(input, "triageEnabled", plan.TriageEnabled, state.TriageEnabled)
	setBoolUpdate(input, "requirePriorityToLeaveTriage", plan.RequirePriorityToLeaveTriage, state.RequirePriorityToLeaveTriage)
	setFloat64Update(input, "defaultIssueEstimate", plan.DefaultIssueEstimate, state.DefaultIssueEstimate)
	setStringUpdate(input, "issueEstimationType", plan.IssueEstimationType, state.IssueEstimationType)
	setBoolUpdate(input, "issueEstimationAllowZero", plan.IssueEstimationAllowZero, state.IssueEstimationAllowZero)
	setBoolUpdate(input, "issueEstimationExtended", plan.IssueEstimationExtended, state.IssueEstimationExtended)
	setBoolUpdate(input, "groupIssueHistory", plan.GroupIssueHistory, state.GroupIssueHistory)
	setStringUpdate(input, "setIssueSortOrderOnStateChange", plan.SetIssueSortOrderOnStateChange, state.SetIssueSortOrderOnStateChange)
	setBoolUpdate(input, "initiativesEnabled", plan.InitiativesEnabled, state.InitiativesEnabled)
	setBoolUpdate(input, "inheritWorkflowStatuses", plan.InheritWorkflowStatuses, state.InheritWorkflowStatuses)
	setBoolUpdate(input, "inheritIssueEstimation", plan.InheritIssueEstimation, state.InheritIssueEstimation)
	setBoolUpdate(input, "aiDiscussionSummariesEnabled", plan.AIDiscussionSummariesEnabled, state.AIDiscussionSummariesEnabled)
	setBoolUpdate(input, "aiThreadSummariesEnabled", plan.AIThreadSummariesEnabled, state.AIThreadSummariesEnabled)
	setBoolUpdate(input, "allMembersCanJoin", plan.AllMembersCanJoin, state.AllMembersCanJoin)
	setBoolUpdate(input, "joinByDefault", plan.JoinByDefault, state.JoinByDefault)
	setStringUpdate(input, "defaultIssueStateId", plan.DefaultIssueStateID, state.DefaultIssueStateID)
	setNullableStringUpdate(input, "defaultProjectTemplateId", plan.DefaultProjectTemplateID, state.DefaultProjectTemplateID)
	setNullableStringUpdate(input, "defaultTemplateForMembersId", plan.DefaultTemplateForMembersID, state.DefaultTemplateForMembersID)
	setNullableStringUpdate(input, "defaultTemplateForNonMembersId", plan.DefaultTemplateForNonMembersID, state.DefaultTemplateForNonMembersID)

	if !plan.SecuritySettings.IsNull() && !plan.SecuritySettings.IsUnknown() && !plan.SecuritySettings.Equal(state.SecuritySettings) {
		if sec := buildSecuritySettingsMap(ctx, plan.SecuritySettings, diags); len(sec) > 0 {
			input["securitySettings"] = sec
		}
	}
	return input
}

func buildSecuritySettingsMap(ctx context.Context, obj types.Object, diags *diag.Diagnostics) map[string]any {
	if obj.IsNull() || obj.IsUnknown() {
		return nil
	}
	var s teamSecuritySettingsModel
	diags.Append(obj.As(ctx, &s, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return nil
	}
	m := map[string]any{}
	setStringIfKnown(m, "agentSkillsManagement", s.AgentSkillsManagement)
	setStringIfKnown(m, "automationManagement", s.AutomationManagement)
	setStringIfKnown(m, "issueSharing", s.IssueSharing)
	setStringIfKnown(m, "labelManagement", s.LabelManagement)
	setStringIfKnown(m, "memberManagement", s.MemberManagement)
	setStringIfKnown(m, "pinnedViewManagement", s.PinnedViewManagement)
	setStringIfKnown(m, "teamManagement", s.TeamManagement)
	setStringIfKnown(m, "templateManagement", s.TemplateManagement)
	return m
}

func mapTeamToModel(ctx context.Context, t *linear.Team, m *teamResourceModel, diags *diag.Diagnostics) {
	m.ID = types.StringValue(t.ID)
	m.Key = types.StringValue(t.Key)
	m.Name = types.StringValue(t.Name)
	m.Description = stringOrNull(t.Description)
	m.Icon = stringOrNull(t.Icon)
	m.Color = stringOrNull(t.Color)
	m.Timezone = types.StringValue(t.Timezone)
	m.Private = types.BoolValue(t.Private)
	m.Visibility = types.StringValue(t.Visibility)
	m.ParentID = refIDOrNull(t.Parent)
	m.AutoArchivePeriod = types.Float64Value(t.AutoArchivePeriod)
	m.AutoClosePeriod = float64OrNull(t.AutoClosePeriod)
	m.AutoCloseStateID = stringOrNull(t.AutoCloseStateID)
	m.AutoCloseChildIssues = boolOrNull(t.AutoCloseChildIssues)
	m.AutoCloseParentIssues = boolOrNull(t.AutoCloseParentIssues)
	m.CyclesEnabled = types.BoolValue(t.CyclesEnabled)
	m.CycleDuration = types.Int64Value(int64(t.CycleDuration))
	m.CycleCooldownTime = types.Int64Value(int64(t.CycleCooldownTime))
	m.CycleStartDay = types.Int64Value(int64(t.CycleStartDay))
	m.CycleLockToActive = types.BoolValue(t.CycleLockToActive)
	m.CycleIssueAutoAssignStarted = types.BoolValue(t.CycleIssueAutoAssignStarted)
	m.CycleIssueAutoAssignCompleted = types.BoolValue(t.CycleIssueAutoAssignCompleted)
	m.UpcomingCycleCount = types.Int64Value(int64(t.UpcomingCycleCount))
	m.TriageEnabled = types.BoolValue(t.TriageEnabled)
	m.RequirePriorityToLeaveTriage = types.BoolValue(t.RequirePriorityToLeaveTriage)
	m.DefaultIssueEstimate = types.Float64Value(t.DefaultIssueEstimate)
	m.IssueEstimationType = types.StringValue(t.IssueEstimationType)
	m.IssueEstimationAllowZero = types.BoolValue(t.IssueEstimationAllowZero)
	m.IssueEstimationExtended = types.BoolValue(t.IssueEstimationExtended)
	m.GroupIssueHistory = types.BoolValue(t.GroupIssueHistory)
	m.SetIssueSortOrderOnStateChange = types.StringValue(t.SetIssueSortOrderOnStateChange)
	m.InitiativesEnabled = types.BoolValue(t.InitiativesEnabled)
	m.InheritWorkflowStatuses = types.BoolValue(t.InheritWorkflowStatuses)
	m.InheritIssueEstimation = types.BoolValue(t.InheritIssueEstimation)
	m.AIDiscussionSummariesEnabled = types.BoolValue(t.AIDiscussionSummariesEnabled)
	m.AIThreadSummariesEnabled = types.BoolValue(t.AIThreadSummariesEnabled)
	m.AllMembersCanJoin = boolOrNull(t.AllMembersCanJoin)
	m.JoinByDefault = boolOrNull(t.JoinByDefault)
	m.DefaultIssueStateID = refIDOrNull(t.DefaultIssueState)
	m.DefaultProjectTemplateID = refIDOrNull(t.DefaultProjectTemplate)
	m.DefaultTemplateForMembersID = refIDOrNull(t.DefaultTemplateForMembers)
	m.DefaultTemplateForNonMembersID = refIDOrNull(t.DefaultTemplateForNonMembers)
	m.CreatedAt = types.StringValue(t.CreatedAt)
	m.UpdatedAt = types.StringValue(t.UpdatedAt)

	if t.SecuritySettings != nil {
		secModel := teamSecuritySettingsModel{
			AgentSkillsManagement: stringOrNull(t.SecuritySettings.AgentSkillsManagement),
			AutomationManagement:  stringOrNull(t.SecuritySettings.AutomationManagement),
			IssueSharing:          stringOrNull(t.SecuritySettings.IssueSharing),
			LabelManagement:       stringOrNull(t.SecuritySettings.LabelManagement),
			MemberManagement:      stringOrNull(t.SecuritySettings.MemberManagement),
			PinnedViewManagement:  stringOrNull(t.SecuritySettings.PinnedViewManagement),
			TeamManagement:        stringOrNull(t.SecuritySettings.TeamManagement),
			TemplateManagement:    stringOrNull(t.SecuritySettings.TemplateManagement),
		}
		secObj, objDiags := types.ObjectValueFrom(ctx, securitySettingsAttrTypes, secModel)
		diags.Append(objDiags...)
		m.SecuritySettings = secObj
	} else {
		m.SecuritySettings = types.ObjectNull(securitySettingsAttrTypes)
	}
}

func setStringIfKnown(m map[string]any, key string, v types.String) {
	if !v.IsNull() && !v.IsUnknown() {
		m[key] = v.ValueString()
	}
}

func setBoolIfKnown(m map[string]any, key string, v types.Bool) {
	if !v.IsNull() && !v.IsUnknown() {
		m[key] = v.ValueBool()
	}
}

func setInt64IfKnown(m map[string]any, key string, v types.Int64) {
	if !v.IsNull() && !v.IsUnknown() {
		m[key] = v.ValueInt64()
	}
}

func setFloat64IfKnown(m map[string]any, key string, v types.Float64) {
	if !v.IsNull() && !v.IsUnknown() {
		m[key] = v.ValueFloat64()
	}
}

func setStringUpdate(m map[string]any, key string, plan, state types.String) {
	if !plan.IsUnknown() && !plan.IsNull() && !plan.Equal(state) {
		m[key] = plan.ValueString()
	}
}

func setNullableStringUpdate(m map[string]any, key string, plan, state types.String) {
	if plan.IsUnknown() || plan.Equal(state) {
		return
	}
	if plan.IsNull() {
		m[key] = nil
	} else {
		m[key] = plan.ValueString()
	}
}

func setBoolUpdate(m map[string]any, key string, plan, state types.Bool) {
	if !plan.IsUnknown() && !plan.IsNull() && !plan.Equal(state) {
		m[key] = plan.ValueBool()
	}
}

func setInt64Update(m map[string]any, key string, plan, state types.Int64) {
	if !plan.IsUnknown() && !plan.IsNull() && !plan.Equal(state) {
		m[key] = plan.ValueInt64()
	}
}

func setFloat64Update(m map[string]any, key string, plan, state types.Float64) {
	if !plan.IsUnknown() && !plan.IsNull() && !plan.Equal(state) {
		m[key] = plan.ValueFloat64()
	}
}

func setNullableFloat64Update(m map[string]any, key string, plan, state types.Float64) {
	if plan.IsUnknown() || plan.Equal(state) {
		return
	}
	if plan.IsNull() {
		m[key] = nil
	} else {
		m[key] = plan.ValueFloat64()
	}
}
