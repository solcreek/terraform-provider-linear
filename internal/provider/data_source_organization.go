package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var (
	_ datasource.DataSource              = (*organizationDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*organizationDataSource)(nil)
)

func NewOrganizationDataSource() datasource.DataSource {
	return &organizationDataSource{}
}

type organizationDataSource struct {
	client *linear.Client
}

type organizationDataSourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	URLKey      types.String `tfsdk:"url_key"`
	LogoURL     types.String `tfsdk:"logo_url"`
	SAMLEnabled types.Bool   `tfsdk:"saml_enabled"`
	SCIMEnabled types.Bool   `tfsdk:"scim_enabled"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}

func (d *organizationDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_organization"
}

func (d *organizationDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads metadata about the authenticated Linear workspace (organization).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the organization.",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Workspace display name.",
				Computed:            true,
			},
			"url_key": schema.StringAttribute{
				MarkdownDescription: "Workspace URL slug (`linear.app/<url_key>`).",
				Computed:            true,
			},
			"logo_url": schema.StringAttribute{
				MarkdownDescription: "URL of the workspace logo, if configured.",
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
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "RFC3339 last update timestamp.",
				Computed:            true,
			},
		},
	}
}

func (d *organizationDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (d *organizationDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	org, err := d.client.GetOrganization(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error reading Linear organization", err.Error())
		return
	}

	state := organizationDataSourceModel{
		ID:          types.StringValue(org.ID),
		Name:        types.StringValue(org.Name),
		URLKey:      types.StringValue(org.URLKey),
		LogoURL:     stringOrNull(org.LogoURL),
		SAMLEnabled: types.BoolValue(org.SAMLEnabled),
		SCIMEnabled: types.BoolValue(org.SCIMEnabled),
		CreatedAt:   types.StringValue(org.CreatedAt),
		UpdatedAt:   types.StringValue(org.UpdatedAt),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
