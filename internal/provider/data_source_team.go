package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var (
	_ datasource.DataSource                     = (*teamDataSource)(nil)
	_ datasource.DataSourceWithConfigure        = (*teamDataSource)(nil)
	_ datasource.DataSourceWithConfigValidators = (*teamDataSource)(nil)
)

func NewTeamDataSource() datasource.DataSource {
	return &teamDataSource{}
}

type teamDataSource struct {
	client *linear.Client
}

type teamDataSourceModel struct {
	ID                             types.String `tfsdk:"id"`
	Key                            types.String `tfsdk:"key"`
	Name                           types.String `tfsdk:"name"`
	Description                    types.String `tfsdk:"description"`
	Timezone                       types.String `tfsdk:"timezone"`
	Private                        types.Bool   `tfsdk:"private"`
	Visibility                     types.String `tfsdk:"visibility"`
	ParentID                       types.String `tfsdk:"parent_id"`
	CyclesEnabled                  types.Bool   `tfsdk:"cycles_enabled"`
	TriageEnabled                  types.Bool   `tfsdk:"triage_enabled"`
	IssueEstimationType            types.String `tfsdk:"issue_estimation_type"`
	DefaultIssueStateID            types.String `tfsdk:"default_issue_state_id"`
	AIDiscussionSummariesEnabled   types.Bool   `tfsdk:"ai_discussion_summaries_enabled"`
	AIThreadSummariesEnabled       types.Bool   `tfsdk:"ai_thread_summaries_enabled"`
	CreatedAt                      types.String `tfsdk:"created_at"`
	UpdatedAt                      types.String `tfsdk:"updated_at"`
}

func (d *teamDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team"
}

func (d *teamDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetches a Linear team by UUID (`id`) or short team key (`key`).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the team. Exactly one of `id` or `key` must be specified.",
				Optional:            true,
				Computed:            true,
			},
			"key": schema.StringAttribute{
				MarkdownDescription: "Short team key (e.g., `ENG`). Exactly one of `id` or `key` must be specified.",
				Optional:            true,
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Display name of the team.",
				Computed:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Team description.",
				Computed:            true,
			},
			"timezone": schema.StringAttribute{
				MarkdownDescription: "IANA timezone of the team.",
				Computed:            true,
			},
			"private": schema.BoolAttribute{
				MarkdownDescription: "Whether the team is private.",
				Computed:            true,
			},
			"visibility": schema.StringAttribute{
				MarkdownDescription: "Visibility (`public`, `private`, or `restricted`).",
				Computed:            true,
			},
			"parent_id": schema.StringAttribute{
				MarkdownDescription: "Parent team UUID, if this is a sub-team.",
				Computed:            true,
			},
			"cycles_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether cycles are enabled.",
				Computed:            true,
			},
			"triage_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether triage mode is enabled.",
				Computed:            true,
			},
			"issue_estimation_type": schema.StringAttribute{
				MarkdownDescription: "Estimation scale configured for the team.",
				Computed:            true,
			},
			"default_issue_state_id": schema.StringAttribute{
				MarkdownDescription: "Default workflow state UUID for new issues.",
				Computed:            true,
			},
			"ai_discussion_summaries_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether AI discussion summaries are enabled.",
				Computed:            true,
			},
			"ai_thread_summaries_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether AI thread summaries are enabled.",
				Computed:            true,
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "RFC3339 creation timestamp.",
				Computed:            true,
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "RFC3339 last update timestamp.",
				Computed:            true,
			},
		},
	}
}

func (d *teamDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("key"),
		),
	}
}

func (d *teamDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (d *teamDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg teamDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var team *linear.Team
	var err error
	if !cfg.ID.IsNull() && cfg.ID.ValueString() != "" {
		team, err = d.client.GetTeam(ctx, cfg.ID.ValueString())
	} else {
		team, err = d.client.GetTeamByKey(ctx, cfg.Key.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading Linear team", err.Error())
		return
	}

	state := teamDataSourceModel{
		ID:                           types.StringValue(team.ID),
		Key:                          types.StringValue(team.Key),
		Name:                         types.StringValue(team.Name),
		Description:                  stringOrNull(team.Description),
		Timezone:                     types.StringValue(team.Timezone),
		Private:                      types.BoolValue(team.Private),
		Visibility:                   types.StringValue(team.Visibility),
		ParentID:                     refIDOrNull(team.Parent),
		CyclesEnabled:                types.BoolValue(team.CyclesEnabled),
		TriageEnabled:                types.BoolValue(team.TriageEnabled),
		IssueEstimationType:          types.StringValue(team.IssueEstimationType),
		DefaultIssueStateID:          refIDOrNull(team.DefaultIssueState),
		AIDiscussionSummariesEnabled: types.BoolValue(team.AIDiscussionSummariesEnabled),
		AIThreadSummariesEnabled:     types.BoolValue(team.AIThreadSummariesEnabled),
		CreatedAt:                    types.StringValue(team.CreatedAt),
		UpdatedAt:                    types.StringValue(team.UpdatedAt),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
