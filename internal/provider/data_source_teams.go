package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var (
	_ datasource.DataSource              = (*teamsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*teamsDataSource)(nil)
)

func NewTeamsDataSource() datasource.DataSource {
	return &teamsDataSource{}
}

type teamsDataSource struct {
	client *linear.Client
}

type teamListItemModel struct {
	ID                  types.String `tfsdk:"id"`
	Key                 types.String `tfsdk:"key"`
	Name                types.String `tfsdk:"name"`
	Description         types.String `tfsdk:"description"`
	Timezone            types.String `tfsdk:"timezone"`
	Private             types.Bool   `tfsdk:"private"`
	Visibility          types.String `tfsdk:"visibility"`
	ParentID            types.String `tfsdk:"parent_id"`
	CyclesEnabled       types.Bool   `tfsdk:"cycles_enabled"`
	TriageEnabled       types.Bool   `tfsdk:"triage_enabled"`
	IssueEstimationType types.String `tfsdk:"issue_estimation_type"`
}

type teamsDataSourceModel struct {
	Teams []teamListItemModel `tfsdk:"teams"`
}

func (d *teamsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_teams"
}

func (d *teamsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists all active teams in the Linear workspace.",
		Attributes: map[string]schema.Attribute{
			"teams": schema.ListNestedAttribute{
				MarkdownDescription: "Active Linear teams in the workspace.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":                    schema.StringAttribute{Computed: true},
						"key":                   schema.StringAttribute{Computed: true},
						"name":                  schema.StringAttribute{Computed: true},
						"description":           schema.StringAttribute{Computed: true},
						"timezone":              schema.StringAttribute{Computed: true},
						"private":               schema.BoolAttribute{Computed: true},
						"visibility":            schema.StringAttribute{Computed: true},
						"parent_id":             schema.StringAttribute{Computed: true},
						"cycles_enabled":        schema.BoolAttribute{Computed: true},
						"triage_enabled":        schema.BoolAttribute{Computed: true},
						"issue_estimation_type": schema.StringAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *teamsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (d *teamsDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	teams, err := d.client.ListTeams(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing Linear teams", err.Error())
		return
	}

	items := make([]teamListItemModel, 0, len(teams))
	for _, t := range teams {
		if t.ArchivedAt != nil {
			continue
		}
		items = append(items, teamListItemModel{
			ID:                  types.StringValue(t.ID),
			Key:                 types.StringValue(t.Key),
			Name:                types.StringValue(t.Name),
			Description:         stringOrNull(t.Description),
			Timezone:            types.StringValue(t.Timezone),
			Private:             types.BoolValue(t.Private),
			Visibility:          types.StringValue(t.Visibility),
			ParentID:            refIDOrNull(t.Parent),
			CyclesEnabled:       types.BoolValue(t.CyclesEnabled),
			TriageEnabled:       types.BoolValue(t.TriageEnabled),
			IssueEstimationType: types.StringValue(t.IssueEstimationType),
		})
	}

	state := teamsDataSourceModel{Teams: items}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
