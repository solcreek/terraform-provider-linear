package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/float64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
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
	_ resource.Resource                = (*workspaceSettingsResource)(nil)
	_ resource.ResourceWithConfigure   = (*workspaceSettingsResource)(nil)
	_ resource.ResourceWithImportState = (*workspaceSettingsResource)(nil)
)

func NewWorkspaceSettingsResource() resource.Resource {
	return &workspaceSettingsResource{}
}

type workspaceSettingsResource struct {
	client *linear.Client
}

type workspaceSettingsResourceModel struct {
	ID                                       types.String  `tfsdk:"id"`
	Name                                     types.String  `tfsdk:"name"`
	URLKey                                   types.String  `tfsdk:"url_key"`
	LogoURL                                  types.String  `tfsdk:"logo_url"`
	GitBranchFormat                          types.String  `tfsdk:"git_branch_format"`
	GitLinkbackMessagesEnabled               types.Bool    `tfsdk:"git_linkback_messages_enabled"`
	GitPublicLinkbackMessagesEnabled         types.Bool    `tfsdk:"git_public_linkback_messages_enabled"`
	GitLinkbackDescriptionsEnabled           types.Bool    `tfsdk:"git_linkback_descriptions_enabled"`
	SuggestedBranchNameEnabled               types.Bool    `tfsdk:"suggested_branch_name_enabled"`
	PullRequestIssueMode                     types.String  `tfsdk:"pull_request_issue_mode"`
	PullRequestTourEnabled                   types.Bool    `tfsdk:"pull_request_tour_enabled"`
	CustomersEnabled                         types.Bool    `tfsdk:"customers_enabled"`
	RoadmapEnabled                           types.Bool    `tfsdk:"roadmap_enabled"`
	FeedEnabled                              types.Bool    `tfsdk:"feed_enabled"`
	AIDiscussionSummariesEnabled             types.Bool    `tfsdk:"ai_discussion_summaries_enabled"`
	AIThreadSummariesEnabled                 types.Bool    `tfsdk:"ai_thread_summaries_enabled"`
	AITelemetryEnabled                       types.Bool    `tfsdk:"ai_telemetry_enabled"`
	GeneratedUpdatesEnabled                  types.Bool    `tfsdk:"generated_updates_enabled"`
	RestrictAgentInvocationToMembers         types.Bool    `tfsdk:"restrict_agent_invocation_to_members"`
	FiscalYearStartMonth                     types.Int64   `tfsdk:"fiscal_year_start_month"`
	WorkingDays                              types.List    `tfsdk:"working_days"`
	ProjectUpdateReminderFrequencyInWeeks    types.Float64 `tfsdk:"project_update_reminder_frequency_in_weeks"`
	ProjectUpdateRemindersDay                types.String  `tfsdk:"project_update_reminders_day"`
	ProjectUpdateRemindersHour               types.Int64   `tfsdk:"project_update_reminders_hour"`
	InitiativeUpdateReminderFrequencyInWeeks types.Float64 `tfsdk:"initiative_update_reminder_frequency_in_weeks"`
	InitiativeUpdateRemindersDay             types.String  `tfsdk:"initiative_update_reminders_day"`
	InitiativeUpdateRemindersHour            types.Int64   `tfsdk:"initiative_update_reminders_hour"`
	SlackAutoCreateProjectChannel            types.Bool    `tfsdk:"slack_auto_create_project_channel"`
	SlackProjectChannelPrefix                types.String  `tfsdk:"slack_project_channel_prefix"`
	SlackProjectChannelsEnabled              types.Bool    `tfsdk:"slack_project_channels_enabled"`
	SAMLEnabled                              types.Bool    `tfsdk:"saml_enabled"`
	SCIMEnabled                              types.Bool    `tfsdk:"scim_enabled"`
	CreatedAt                                types.String  `tfsdk:"created_at"`
	UpdatedAt                                types.String  `tfsdk:"updated_at"`
}

var validDaysOfWeek = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}

func (r *workspaceSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspace_settings"
}

func (r *workspaceSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages global settings for the authenticated Linear workspace (singleton). Destroying this resource removes it from OpenTofu state without deleting the Linear workspace.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the Linear workspace.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Workspace display name.",
				Optional:            true,
				Computed:            true,
			},
			"url_key": schema.StringAttribute{
				MarkdownDescription: "Workspace URL slug (`linear.app/<url_key>`).",
				Optional:            true,
				Computed:            true,
			},
			"logo_url": schema.StringAttribute{
				MarkdownDescription: "Workspace logo URL.",
				Optional:            true,
				Computed:            true,
			},
			"git_branch_format": schema.StringAttribute{
				MarkdownDescription: "Default Git branch name format (e.g. `feature/{issueIdentifier}-{issueTitle}`).",
				Optional:            true,
				Computed:            true,
			},
			"git_linkback_messages_enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable GitHub/GitLab linkback comments on issues.",
				Optional:            true,
				Computed:            true,
			},
			"git_public_linkback_messages_enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable linkback comments on public repositories.",
				Optional:            true,
				Computed:            true,
			},
			"git_linkback_descriptions_enabled": schema.BoolAttribute{
				MarkdownDescription: "Include Linear issue descriptions in Git linkback messages.",
				Optional:            true,
				Computed:            true,
			},
			"suggested_branch_name_enabled": schema.BoolAttribute{
				MarkdownDescription: "Show suggested branch name button on issues.",
				Optional:            true,
				Computed:            true,
			},
			"pull_request_issue_mode": schema.StringAttribute{
				MarkdownDescription: "Pull request issue mode.",
				Optional:            true,
				Computed:            true,
			},
			"pull_request_tour_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the pull request tour is enabled.",
				Optional:            true,
				Computed:            true,
			},
			"customers_enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable Linear Customers.",
				Optional:            true,
				Computed:            true,
			},
			"roadmap_enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable Roadmaps.",
				Optional:            true,
				Computed:            true,
			},
			"feed_enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable Pulse / Feed.",
				Optional:            true,
				Computed:            true,
			},
			"ai_discussion_summaries_enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable AI discussion summaries.",
				Optional:            true,
				Computed:            true,
			},
			"ai_thread_summaries_enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable AI thread summaries.",
				Optional:            true,
				Computed:            true,
			},
			"ai_telemetry_enabled": schema.BoolAttribute{
				MarkdownDescription: "Opt into AI telemetry.",
				Optional:            true,
				Computed:            true,
			},
			"generated_updates_enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable AI generated project updates.",
				Optional:            true,
				Computed:            true,
			},
			"restrict_agent_invocation_to_members": schema.BoolAttribute{
				MarkdownDescription: "Restrict AI agent invocation to full workspace members.",
				Optional:            true,
				Computed:            true,
			},
			"fiscal_year_start_month": schema.Int64Attribute{
				MarkdownDescription: "Fiscal year start month (`0` = January .. `11` = December).",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Int64{int64validator.Between(0, 11)},
			},
			"working_days": schema.ListAttribute{
				MarkdownDescription: "Working days of the week (`0` = Sunday .. `6` = Saturday, e.g. `[1, 2, 3, 4, 5]`).",
				ElementType:         types.Int64Type,
				Optional:            true,
				Computed:            true,
				Validators: []validator.List{
					listvalidator.ValueInt64sAre(int64validator.Between(0, 6)),
				},
			},
			"project_update_reminder_frequency_in_weeks": schema.Float64Attribute{
				MarkdownDescription: "Project update reminder frequency in weeks.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Float64{float64validator.AtLeast(0)},
			},
			"project_update_reminders_day": schema.StringAttribute{
				MarkdownDescription: "Day of the week for project update reminders (`Sunday`..`Saturday`).",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{stringvalidator.OneOf(validDaysOfWeek...)},
			},
			"project_update_reminders_hour": schema.Int64Attribute{
				MarkdownDescription: "Hour of day (`0`..`23`) for project update reminders.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Int64{int64validator.Between(0, 23)},
			},
			"initiative_update_reminder_frequency_in_weeks": schema.Float64Attribute{
				MarkdownDescription: "Initiative update reminder frequency in weeks.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Float64{float64validator.AtLeast(0)},
			},
			"initiative_update_reminders_day": schema.StringAttribute{
				MarkdownDescription: "Day of the week for initiative update reminders (`Sunday`..`Saturday`).",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{stringvalidator.OneOf(validDaysOfWeek...)},
			},
			"initiative_update_reminders_hour": schema.Int64Attribute{
				MarkdownDescription: "Hour of day (`0`..`23`) for initiative update reminders.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Int64{int64validator.Between(0, 23)},
			},
			"slack_auto_create_project_channel": schema.BoolAttribute{
				MarkdownDescription: "Automatically create a Slack channel for new projects.",
				Optional:            true,
				Computed:            true,
			},
			"slack_project_channel_prefix": schema.StringAttribute{
				MarkdownDescription: "Prefix for auto-created Slack project channels (e.g. `p-`).",
				Optional:            true,
				Computed:            true,
			},
			"slack_project_channels_enabled": schema.BoolAttribute{
				MarkdownDescription: "Enable Slack project channels integration.",
				Optional:            true,
				Computed:            true,
			},
			"saml_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether SAML SSO is enabled.",
				Computed:            true,
			},
			"scim_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether SCIM provisioning is enabled.",
				Computed:            true,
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

func (r *workspaceSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (r *workspaceSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan workspaceSettingsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := buildWorkspaceSettingsCreateInput(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	var org *linear.Organization
	var err error
	if len(input) > 0 {
		org, err = r.client.UpdateOrganization(ctx, input)
	} else {
		org, err = r.client.GetOrganization(ctx)
	}
	if err != nil {
		resp.Diagnostics.AddError("Error configuring Linear workspace settings", err.Error())
		return
	}

	mapOrganizationToWorkspaceSettings(ctx, org, &plan, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *workspaceSettingsResource) Read(ctx context.Context, _ resource.ReadRequest, resp *resource.ReadResponse) {
	org, err := r.client.GetOrganization(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Linear workspace settings", err.Error())
		return
	}

	var state workspaceSettingsResourceModel
	mapOrganizationToWorkspaceSettings(ctx, org, &state, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *workspaceSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan workspaceSettingsResourceModel
	var state workspaceSettingsResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := buildWorkspaceSettingsUpdateInput(ctx, &plan, &state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	var org *linear.Organization
	var err error
	if len(input) > 0 {
		org, err = r.client.UpdateOrganization(ctx, input)
	} else {
		org, err = r.client.GetOrganization(ctx)
	}
	if err != nil {
		resp.Diagnostics.AddError("Error updating Linear workspace settings", err.Error())
		return
	}

	mapOrganizationToWorkspaceSettings(ctx, org, &plan, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *workspaceSettingsResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
	// Workspace settings is a singleton representing the organization; removing the resource
	// simply stops OpenTofu management without altering or deleting the Linear workspace.
}

func (r *workspaceSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	org, err := r.client.GetOrganization(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error importing Linear workspace settings", err.Error())
		return
	}

	raw := strings.TrimSpace(req.ID)
	if raw != "" && raw != "default" && raw != "current" && raw != org.ID && !strings.EqualFold(raw, org.URLKey) {
		resp.Diagnostics.AddError(
			"Workspace identifier mismatch",
			fmt.Sprintf("Import ID %q does not match the authenticated workspace %q (id=%s). Use \"default\", %q, or %q.", raw, org.URLKey, org.ID, org.URLKey, org.ID),
		)
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), org.ID)...)
}

func buildWorkspaceSettingsCreateInput(ctx context.Context, m *workspaceSettingsResourceModel, diags *diag.Diagnostics) map[string]any {
	input := map[string]any{}
	setStringIfKnown(input, "name", m.Name)
	setStringIfKnown(input, "urlKey", m.URLKey)
	setStringIfKnown(input, "logoUrl", m.LogoURL)
	setStringIfKnown(input, "gitBranchFormat", m.GitBranchFormat)
	setBoolIfKnown(input, "gitLinkbackMessagesEnabled", m.GitLinkbackMessagesEnabled)
	setBoolIfKnown(input, "gitPublicLinkbackMessagesEnabled", m.GitPublicLinkbackMessagesEnabled)
	setBoolIfKnown(input, "gitLinkbackDescriptionsEnabled", m.GitLinkbackDescriptionsEnabled)
	setBoolIfKnown(input, "suggestedBranchNameEnabled", m.SuggestedBranchNameEnabled)
	setStringIfKnown(input, "pullRequestIssueMode", m.PullRequestIssueMode)
	setBoolIfKnown(input, "pullRequestTourEnabled", m.PullRequestTourEnabled)
	setBoolIfKnown(input, "customersEnabled", m.CustomersEnabled)
	setBoolIfKnown(input, "roadmapEnabled", m.RoadmapEnabled)
	setBoolIfKnown(input, "feedEnabled", m.FeedEnabled)
	setBoolIfKnown(input, "aiDiscussionSummariesEnabled", m.AIDiscussionSummariesEnabled)
	setBoolIfKnown(input, "aiThreadSummariesEnabled", m.AIThreadSummariesEnabled)
	setBoolIfKnown(input, "aiTelemetryEnabled", m.AITelemetryEnabled)
	setBoolIfKnown(input, "generatedUpdatesEnabled", m.GeneratedUpdatesEnabled)
	setBoolIfKnown(input, "restrictAgentInvocationToMembers", m.RestrictAgentInvocationToMembers)
	setInt64IfKnown(input, "fiscalYearStartMonth", m.FiscalYearStartMonth)
	if !m.WorkingDays.IsNull() && !m.WorkingDays.IsUnknown() {
		var days []int64
		diags.Append(m.WorkingDays.ElementsAs(ctx, &days, false)...)
		if !diags.HasError() {
			input["workingDays"] = days
		}
	}
	setFloat64IfKnown(input, "projectUpdateReminderFrequencyInWeeks", m.ProjectUpdateReminderFrequencyInWeeks)
	setStringIfKnown(input, "projectUpdateRemindersDay", m.ProjectUpdateRemindersDay)
	setInt64IfKnown(input, "projectUpdateRemindersHour", m.ProjectUpdateRemindersHour)
	setFloat64IfKnown(input, "initiativeUpdateReminderFrequencyInWeeks", m.InitiativeUpdateReminderFrequencyInWeeks)
	setStringIfKnown(input, "initiativeUpdateRemindersDay", m.InitiativeUpdateRemindersDay)
	setInt64IfKnown(input, "initiativeUpdateRemindersHour", m.InitiativeUpdateRemindersHour)
	setBoolIfKnown(input, "slackAutoCreateProjectChannel", m.SlackAutoCreateProjectChannel)
	setStringIfKnown(input, "slackProjectChannelPrefix", m.SlackProjectChannelPrefix)
	setBoolIfKnown(input, "slackProjectChannelsEnabled", m.SlackProjectChannelsEnabled)
	return input
}

func buildWorkspaceSettingsUpdateInput(ctx context.Context, plan, state *workspaceSettingsResourceModel, diags *diag.Diagnostics) map[string]any {
	input := map[string]any{}
	setStringUpdate(input, "name", plan.Name, state.Name)
	setStringUpdate(input, "urlKey", plan.URLKey, state.URLKey)
	setNullableStringUpdate(input, "logoUrl", plan.LogoURL, state.LogoURL)
	setNullableStringUpdate(input, "gitBranchFormat", plan.GitBranchFormat, state.GitBranchFormat)
	setBoolUpdate(input, "gitLinkbackMessagesEnabled", plan.GitLinkbackMessagesEnabled, state.GitLinkbackMessagesEnabled)
	setBoolUpdate(input, "gitPublicLinkbackMessagesEnabled", plan.GitPublicLinkbackMessagesEnabled, state.GitPublicLinkbackMessagesEnabled)
	setBoolUpdate(input, "gitLinkbackDescriptionsEnabled", plan.GitLinkbackDescriptionsEnabled, state.GitLinkbackDescriptionsEnabled)
	setBoolUpdate(input, "suggestedBranchNameEnabled", plan.SuggestedBranchNameEnabled, state.SuggestedBranchNameEnabled)
	setStringUpdate(input, "pullRequestIssueMode", plan.PullRequestIssueMode, state.PullRequestIssueMode)
	setBoolUpdate(input, "pullRequestTourEnabled", plan.PullRequestTourEnabled, state.PullRequestTourEnabled)
	setBoolUpdate(input, "customersEnabled", plan.CustomersEnabled, state.CustomersEnabled)
	setBoolUpdate(input, "roadmapEnabled", plan.RoadmapEnabled, state.RoadmapEnabled)
	setBoolUpdate(input, "feedEnabled", plan.FeedEnabled, state.FeedEnabled)
	setBoolUpdate(input, "aiDiscussionSummariesEnabled", plan.AIDiscussionSummariesEnabled, state.AIDiscussionSummariesEnabled)
	setBoolUpdate(input, "aiThreadSummariesEnabled", plan.AIThreadSummariesEnabled, state.AIThreadSummariesEnabled)
	setBoolUpdate(input, "aiTelemetryEnabled", plan.AITelemetryEnabled, state.AITelemetryEnabled)
	setBoolUpdate(input, "generatedUpdatesEnabled", plan.GeneratedUpdatesEnabled, state.GeneratedUpdatesEnabled)
	setBoolUpdate(input, "restrictAgentInvocationToMembers", plan.RestrictAgentInvocationToMembers, state.RestrictAgentInvocationToMembers)
	setInt64Update(input, "fiscalYearStartMonth", plan.FiscalYearStartMonth, state.FiscalYearStartMonth)
	if !plan.WorkingDays.IsUnknown() && !plan.WorkingDays.IsNull() && !plan.WorkingDays.Equal(state.WorkingDays) {
		var days []int64
		diags.Append(plan.WorkingDays.ElementsAs(ctx, &days, false)...)
		if !diags.HasError() {
			input["workingDays"] = days
		}
	}
	setNullableFloat64Update(input, "projectUpdateReminderFrequencyInWeeks", plan.ProjectUpdateReminderFrequencyInWeeks, state.ProjectUpdateReminderFrequencyInWeeks)
	setStringUpdate(input, "projectUpdateRemindersDay", plan.ProjectUpdateRemindersDay, state.ProjectUpdateRemindersDay)
	setInt64Update(input, "projectUpdateRemindersHour", plan.ProjectUpdateRemindersHour, state.ProjectUpdateRemindersHour)
	setNullableFloat64Update(input, "initiativeUpdateReminderFrequencyInWeeks", plan.InitiativeUpdateReminderFrequencyInWeeks, state.InitiativeUpdateReminderFrequencyInWeeks)
	setStringUpdate(input, "initiativeUpdateRemindersDay", plan.InitiativeUpdateRemindersDay, state.InitiativeUpdateRemindersDay)
	setInt64Update(input, "initiativeUpdateRemindersHour", plan.InitiativeUpdateRemindersHour, state.InitiativeUpdateRemindersHour)
	setBoolUpdate(input, "slackAutoCreateProjectChannel", plan.SlackAutoCreateProjectChannel, state.SlackAutoCreateProjectChannel)
	setStringUpdate(input, "slackProjectChannelPrefix", plan.SlackProjectChannelPrefix, state.SlackProjectChannelPrefix)
	setBoolUpdate(input, "slackProjectChannelsEnabled", plan.SlackProjectChannelsEnabled, state.SlackProjectChannelsEnabled)
	return input
}

func mapOrganizationToWorkspaceSettings(ctx context.Context, org *linear.Organization, m *workspaceSettingsResourceModel, diags *diag.Diagnostics) {
	m.ID = types.StringValue(org.ID)
	m.Name = types.StringValue(org.Name)
	m.URLKey = types.StringValue(org.URLKey)
	m.LogoURL = stringOrNull(org.LogoURL)
	m.GitBranchFormat = stringOrNull(org.GitBranchFormat)
	m.GitLinkbackMessagesEnabled = types.BoolValue(org.GitLinkbackMessagesEnabled)
	m.GitPublicLinkbackMessagesEnabled = types.BoolValue(org.GitPublicLinkbackMessagesEnabled)
	m.GitLinkbackDescriptionsEnabled = types.BoolValue(org.GitLinkbackDescriptionsEnabled)
	m.SuggestedBranchNameEnabled = types.BoolValue(org.SuggestedBranchNameEnabled)
	m.PullRequestIssueMode = types.StringValue(org.PullRequestIssueMode)
	m.PullRequestTourEnabled = types.BoolValue(org.PullRequestTourEnabled)
	m.CustomersEnabled = types.BoolValue(org.CustomersEnabled)
	m.RoadmapEnabled = types.BoolValue(org.RoadmapEnabled)
	m.FeedEnabled = types.BoolValue(org.FeedEnabled)
	m.AIDiscussionSummariesEnabled = types.BoolValue(org.AIDiscussionSummariesEnabled)
	m.AIThreadSummariesEnabled = types.BoolValue(org.AIThreadSummariesEnabled)
	m.AITelemetryEnabled = types.BoolValue(org.AITelemetryEnabled)
	m.GeneratedUpdatesEnabled = types.BoolValue(org.GeneratedUpdatesEnabled)
	m.RestrictAgentInvocationToMembers = boolOrNull(org.RestrictAgentInvocationToMembers)
	m.FiscalYearStartMonth = types.Int64Value(int64(org.FiscalYearStartMonth))

	days := make([]int64, 0, len(org.WorkingDays))
	for _, d := range org.WorkingDays {
		days = append(days, int64(d))
	}
	daysVal, d := types.ListValueFrom(ctx, types.Int64Type, days)
	diags.Append(d...)
	m.WorkingDays = daysVal

	m.ProjectUpdateReminderFrequencyInWeeks = float64OrNull(org.ProjectUpdateReminderFrequencyInWeeks)
	m.ProjectUpdateRemindersDay = types.StringValue(org.ProjectUpdateRemindersDay)
	m.ProjectUpdateRemindersHour = types.Int64Value(int64(org.ProjectUpdateRemindersHour))
	m.InitiativeUpdateReminderFrequencyInWeeks = float64OrNull(org.InitiativeUpdateReminderFrequencyInWeeks)
	m.InitiativeUpdateRemindersDay = types.StringValue(org.InitiativeUpdateRemindersDay)
	m.InitiativeUpdateRemindersHour = types.Int64Value(int64(org.InitiativeUpdateRemindersHour))
	m.SlackAutoCreateProjectChannel = types.BoolValue(org.SlackAutoCreateProjectChannel)
	m.SlackProjectChannelPrefix = types.StringValue(org.SlackProjectChannelPrefix)
	m.SlackProjectChannelsEnabled = types.BoolValue(org.SlackProjectChannelsEnabled)
	m.SAMLEnabled = types.BoolValue(org.SAMLEnabled)
	m.SCIMEnabled = types.BoolValue(org.SCIMEnabled)
	m.CreatedAt = types.StringValue(org.CreatedAt)
	m.UpdatedAt = types.StringValue(org.UpdatedAt)
}
