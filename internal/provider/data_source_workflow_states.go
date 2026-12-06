package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var (
	_ datasource.DataSource              = (*workflowStatesDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*workflowStatesDataSource)(nil)
)

func NewWorkflowStatesDataSource() datasource.DataSource {
	return &workflowStatesDataSource{}
}

type workflowStatesDataSource struct {
	client *linear.Client
}

type workflowStateItemModel struct {
	ID          types.String  `tfsdk:"id"`
	Name        types.String  `tfsdk:"name"`
	Type        types.String  `tfsdk:"type"`
	Color       types.String  `tfsdk:"color"`
	Description types.String  `tfsdk:"description"`
	Position    types.Float64 `tfsdk:"position"`
}

type workflowStatesDataSourceModel struct {
	TeamID types.String             `tfsdk:"team_id"`
	Type   types.String             `tfsdk:"type"`
	Name   types.String             `tfsdk:"name"`
	States []workflowStateItemModel `tfsdk:"states"`
}

func (d *workflowStatesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workflow_states"
}

func (d *workflowStatesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists active workflow states for a Linear team, optionally filtered by `type` or `name`.",
		Attributes: map[string]schema.Attribute{
			"team_id": schema.StringAttribute{
				MarkdownDescription: "UUID of the Linear team.",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Optional filter by state type (`triage`, `backlog`, `unstarted`, `started`, `completed`, `canceled`, `duplicate`).",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("triage", "backlog", "unstarted", "started", "completed", "canceled", "duplicate"),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Optional case-insensitive filter by state name.",
				Optional:            true,
			},
			"states": schema.ListNestedAttribute{
				MarkdownDescription: "Matching active workflow states.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.StringAttribute{
							Computed: true,
						},
						"name": schema.StringAttribute{
							Computed: true,
						},
						"type": schema.StringAttribute{
							Computed: true,
						},
						"color": schema.StringAttribute{
							Computed: true,
						},
						"description": schema.StringAttribute{
							Computed: true,
						},
						"position": schema.Float64Attribute{
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func (d *workflowStatesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (d *workflowStatesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg workflowStatesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	filter := map[string]any{
		"team": map[string]any{
			"id": map[string]any{"eq": cfg.TeamID.ValueString()},
		},
	}
	if !cfg.Type.IsNull() && cfg.Type.ValueString() != "" {
		filter["type"] = map[string]any{"eq": cfg.Type.ValueString()}
	}

	states, err := d.client.ListWorkflowStates(ctx, filter)
	if err != nil {
		resp.Diagnostics.AddError("Error listing Linear workflow states", err.Error())
		return
	}

	nameFilter := ""
	if !cfg.Name.IsNull() {
		nameFilter = cfg.Name.ValueString()
	}

	items := make([]workflowStateItemModel, 0, len(states))
	for _, st := range states {
		if st.ArchivedAt != nil {
			continue
		}
		if nameFilter != "" && !strings.EqualFold(st.Name, nameFilter) {
			continue
		}
		items = append(items, workflowStateItemModel{
			ID:          types.StringValue(st.ID),
			Name:        types.StringValue(st.Name),
			Type:        types.StringValue(st.Type),
			Color:       types.StringValue(st.Color),
			Description: stringOrNull(st.Description),
			Position:    types.Float64Value(st.Position),
		})
	}

	cfg.States = items
	resp.Diagnostics.Append(resp.State.Set(ctx, &cfg)...)
}
