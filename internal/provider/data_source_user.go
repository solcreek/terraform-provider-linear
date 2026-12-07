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
	_ datasource.DataSource                     = (*userDataSource)(nil)
	_ datasource.DataSourceWithConfigure        = (*userDataSource)(nil)
	_ datasource.DataSourceWithConfigValidators = (*userDataSource)(nil)
)

func NewUserDataSource() datasource.DataSource {
	return &userDataSource{}
}

type userDataSource struct {
	client *linear.Client
}

type userDataSourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	DisplayName types.String `tfsdk:"display_name"`
	Email       types.String `tfsdk:"email"`
	Active      types.Bool   `tfsdk:"active"`
	Admin       types.Bool   `tfsdk:"admin"`
	Guest       types.Bool   `tfsdk:"guest"`
	App         types.Bool   `tfsdk:"app"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}

func (d *userDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user"
}

func (d *userDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Fetches a Linear workspace user by UUID (`id`) or `email`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the user. Exactly one of `id` or `email` must be specified.",
				Optional:            true,
				Computed:            true,
			},
			"email": schema.StringAttribute{
				MarkdownDescription: "Email address of the user. Exactly one of `id` or `email` must be specified.",
				Optional:            true,
				Computed:            true,
			},
			"name":         schema.StringAttribute{Computed: true},
			"display_name": schema.StringAttribute{Computed: true},
			"active":       schema.BoolAttribute{Computed: true},
			"admin":        schema.BoolAttribute{Computed: true},
			"guest":        schema.BoolAttribute{Computed: true},
			"app":          schema.BoolAttribute{Computed: true},
			"created_at":   schema.StringAttribute{Computed: true},
			"updated_at":   schema.StringAttribute{Computed: true},
		},
	}
}

func (d *userDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("email"),
		),
	}
}

func (d *userDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (d *userDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg userDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var u *linear.User
	var err error
	if !cfg.ID.IsNull() && cfg.ID.ValueString() != "" {
		u, err = d.client.GetUser(ctx, cfg.ID.ValueString())
	} else {
		u, err = d.client.GetUserByEmail(ctx, cfg.Email.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading Linear user", err.Error())
		return
	}

	state := userDataSourceModel{
		ID:          types.StringValue(u.ID),
		Name:        types.StringValue(u.Name),
		DisplayName: types.StringValue(u.DisplayName),
		Email:       types.StringValue(u.Email),
		Active:      types.BoolValue(u.Active),
		Admin:       types.BoolValue(u.Admin),
		Guest:       types.BoolValue(u.Guest),
		App:         types.BoolValue(u.App),
		CreatedAt:   types.StringValue(u.CreatedAt),
		UpdatedAt:   types.StringValue(u.UpdatedAt),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
