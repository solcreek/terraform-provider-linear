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
	_ datasource.DataSource                     = (*labelsDataSource)(nil)
	_ datasource.DataSourceWithConfigure        = (*labelsDataSource)(nil)
	_ datasource.DataSourceWithConfigValidators = (*labelsDataSource)(nil)
)

func NewLabelsDataSource() datasource.DataSource {
	return &labelsDataSource{}
}

type labelsDataSource struct {
	client *linear.Client
}

type labelItemModel struct {
	ID          types.String `tfsdk:"id"`
	TeamID      types.String `tfsdk:"team_id"`
	Name        types.String `tfsdk:"name"`
	Color       types.String `tfsdk:"color"`
	Description types.String `tfsdk:"description"`
	IsGroup     types.Bool   `tfsdk:"is_group"`
	GroupType   types.String `tfsdk:"group_type"`
	ParentID    types.String `tfsdk:"parent_id"`
	Retired     types.Bool   `tfsdk:"retired"`
}

type labelsDataSourceModel struct {
	TeamID        types.String     `tfsdk:"team_id"`
	WorkspaceOnly types.Bool       `tfsdk:"workspace_only"`
	Labels        []labelItemModel `tfsdk:"labels"`
}

func (d *labelsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_labels"
}

func (d *labelsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists active Linear issue labels, optionally scoped to a specific team or to workspace-only labels.",
		Attributes: map[string]schema.Attribute{
			"team_id": schema.StringAttribute{
				MarkdownDescription: "Filter to labels owned by this team UUID. Conflicts with `workspace_only = true`.",
				Optional:            true,
			},
			"workspace_only": schema.BoolAttribute{
				MarkdownDescription: "If `true`, return only workspace-level labels (`team` is null).",
				Optional:            true,
			},
			"labels": schema.ListNestedAttribute{
				MarkdownDescription: "Matching issue labels.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":          schema.StringAttribute{Computed: true},
						"team_id":     schema.StringAttribute{Computed: true},
						"name":        schema.StringAttribute{Computed: true},
						"color":       schema.StringAttribute{Computed: true},
						"description": schema.StringAttribute{Computed: true},
						"is_group":    schema.BoolAttribute{Computed: true},
						"group_type":  schema.StringAttribute{Computed: true},
						"parent_id":   schema.StringAttribute{Computed: true},
						"retired":     schema.BoolAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *labelsDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.Conflicting(
			path.MatchRoot("team_id"),
			path.MatchRoot("workspace_only"),
		),
	}
}

func (d *labelsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (d *labelsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg labelsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var filter map[string]any
	if !cfg.TeamID.IsNull() && cfg.TeamID.ValueString() != "" {
		filter = map[string]any{
			"team": map[string]any{"id": map[string]any{"eq": cfg.TeamID.ValueString()}},
		}
	} else if !cfg.WorkspaceOnly.IsNull() && cfg.WorkspaceOnly.ValueBool() {
		filter = map[string]any{
			"team": map[string]any{"null": true},
		}
	}

	labels, err := d.client.ListIssueLabels(ctx, filter)
	if err != nil {
		resp.Diagnostics.AddError("Error listing Linear labels", err.Error())
		return
	}

	items := make([]labelItemModel, 0, len(labels))
	for _, lbl := range labels {
		if lbl.ArchivedAt != nil {
			continue
		}
		items = append(items, labelItemModel{
			ID:          types.StringValue(lbl.ID),
			TeamID:      refIDOrNull(lbl.Team),
			Name:        types.StringValue(lbl.Name),
			Color:       types.StringValue(lbl.Color),
			Description: stringOrNull(lbl.Description),
			IsGroup:     types.BoolValue(lbl.IsGroup),
			GroupType:   stringOrNull(lbl.GroupType),
			ParentID:    refIDOrNull(lbl.Parent),
			Retired:     types.BoolValue(lbl.RetiredAt != nil),
		})
	}

	cfg.Labels = items
	resp.Diagnostics.Append(resp.State.Set(ctx, &cfg)...)
}
