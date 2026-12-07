package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var (
	_ datasource.DataSource              = (*usersDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*usersDataSource)(nil)
)

func NewUsersDataSource() datasource.DataSource {
	return &usersDataSource{}
}

type usersDataSource struct {
	client *linear.Client
}

type userListItemModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	DisplayName types.String `tfsdk:"display_name"`
	Email       types.String `tfsdk:"email"`
	Active      types.Bool   `tfsdk:"active"`
	Admin       types.Bool   `tfsdk:"admin"`
	Guest       types.Bool   `tfsdk:"guest"`
	App         types.Bool   `tfsdk:"app"`
}

type usersDataSourceModel struct {
	IncludeDisabled types.Bool          `tfsdk:"include_disabled"`
	IncludeGuests   types.Bool          `tfsdk:"include_guests"`
	Users           []userListItemModel `tfsdk:"users"`
}

func (d *usersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_users"
}

func (d *usersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists users in the Linear workspace.",
		Attributes: map[string]schema.Attribute{
			"include_disabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to include suspended/disabled users. Defaults to `false`.",
				Optional:            true,
			},
			"include_guests": schema.BoolAttribute{
				MarkdownDescription: "Whether to include guest users. Defaults to `true`.",
				Optional:            true,
			},
			"users": schema.ListNestedAttribute{
				MarkdownDescription: "Matching Linear workspace users.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":           schema.StringAttribute{Computed: true},
						"name":         schema.StringAttribute{Computed: true},
						"display_name": schema.StringAttribute{Computed: true},
						"email":        schema.StringAttribute{Computed: true},
						"active":       schema.BoolAttribute{Computed: true},
						"admin":        schema.BoolAttribute{Computed: true},
						"guest":        schema.BoolAttribute{Computed: true},
						"app":          schema.BoolAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *usersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (d *usersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg usersDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	includeDisabled := !cfg.IncludeDisabled.IsNull() && cfg.IncludeDisabled.ValueBool()
	includeGuests := cfg.IncludeGuests.IsNull() || cfg.IncludeGuests.ValueBool()

	users, err := d.client.ListUsers(ctx, nil, includeDisabled)
	if err != nil {
		resp.Diagnostics.AddError("Error listing Linear users", err.Error())
		return
	}

	items := make([]userListItemModel, 0, len(users))
	for _, u := range users {
		if u.ArchivedAt != nil {
			continue
		}
		if !includeGuests && u.Guest {
			continue
		}
		items = append(items, userListItemModel{
			ID:          types.StringValue(u.ID),
			Name:        types.StringValue(u.Name),
			DisplayName: types.StringValue(u.DisplayName),
			Email:       types.StringValue(u.Email),
			Active:      types.BoolValue(u.Active),
			Admin:       types.BoolValue(u.Admin),
			Guest:       types.BoolValue(u.Guest),
			App:         types.BoolValue(u.App),
		})
	}

	cfg.Users = items
	resp.Diagnostics.Append(resp.State.Set(ctx, &cfg)...)
}
