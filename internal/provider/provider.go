package provider

import (
	"context"
	"os"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var _ provider.Provider = (*LinearProvider)(nil)

// LinearProvider implements the OpenTofu/Terraform Plugin Framework provider for Linear.
type LinearProvider struct {
	version string
}

type linearProviderModel struct {
	APIKey         types.String `tfsdk:"api_key"`
	Endpoint       types.String `tfsdk:"endpoint"`
	MaxConcurrency types.Int64  `tfsdk:"max_concurrency"`
	MaxRetries     types.Int64  `tfsdk:"max_retries"`
}

// New returns a provider factory function.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &LinearProvider{version: version}
	}
}

func (p *LinearProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "linear"
	resp.Version = p.version
}

func (p *LinearProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage Linear workspace teams, workflow states, and labels as code using OpenTofu.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				MarkdownDescription: "Linear personal API key (`lin_api_...`) or OAuth token (`Bearer ...`). May also be set via `LINEAR_API_KEY`.",
				Optional:            true,
				Sensitive:           true,
			},
			"endpoint": schema.StringAttribute{
				MarkdownDescription: "Linear GraphQL API endpoint. Defaults to `https://api.linear.app/graphql` or `LINEAR_API_URL`.",
				Optional:            true,
			},
			"max_concurrency": schema.Int64Attribute{
				MarkdownDescription: "Maximum concurrent GraphQL requests sent by this provider. Defaults to `4` to avoid rate limits.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 20),
				},
			},
			"max_retries": schema.Int64Attribute{
				MarkdownDescription: "Maximum retry attempts for HTTP 429 rate limits and transient 5xx errors. Defaults to `5`.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(0, 20),
				},
			},
		},
	}
}

func (p *LinearProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data linearProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.APIKey.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Unknown Linear API Key",
			"The provider cannot create the Linear API client while api_key is unknown. Set a concrete value or use LINEAR_API_KEY.",
		)
	}
	if data.Endpoint.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("endpoint"),
			"Unknown Linear API Endpoint",
			"The provider cannot create the Linear API client while endpoint is unknown.",
		)
	}
	if resp.Diagnostics.HasError() {
		return
	}

	apiKey := os.Getenv("LINEAR_API_KEY")
	if !data.APIKey.IsNull() && data.APIKey.ValueString() != "" {
		apiKey = data.APIKey.ValueString()
	}
	if apiKey == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("api_key"),
			"Missing Linear API Key",
			"Provide api_key in the provider block or set the LINEAR_API_KEY environment variable.",
		)
		return
	}

	endpoint := os.Getenv("LINEAR_API_URL")
	if !data.Endpoint.IsNull() && data.Endpoint.ValueString() != "" {
		endpoint = data.Endpoint.ValueString()
	}
	if endpoint == "" {
		endpoint = linear.DefaultEndpoint
	}

	maxConc := 4
	if !data.MaxConcurrency.IsNull() && !data.MaxConcurrency.IsUnknown() {
		maxConc = int(data.MaxConcurrency.ValueInt64())
	}

	maxRetries := 5
	if envRetries := os.Getenv("LINEAR_MAX_RETRIES"); envRetries != "" {
		if n, err := strconv.Atoi(envRetries); err == nil {
			maxRetries = n
		}
	}
	if !data.MaxRetries.IsNull() && !data.MaxRetries.IsUnknown() {
		maxRetries = int(data.MaxRetries.ValueInt64())
	}

	client, err := linear.NewClient(linear.Config{
		APIKey:         apiKey,
		Endpoint:       endpoint,
		MaxConcurrency: maxConc,
		MaxRetries:     maxRetries,
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to initialize Linear client", err.Error())
		return
	}

	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *LinearProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewTeamResource,
		NewWorkflowStateResource,
		NewWorkspaceLabelResource,
		NewTeamLabelResource,
		NewTeamMembershipResource,
		NewGitAutomationStateResource,
		NewWebhookResource,
		NewTemplateResource,
		NewProjectStatusResource,
		NewCustomerStatusResource,
		NewCustomerTierResource,
		NewCustomViewResource,
		NewWorkspaceSettingsResource,
	}
}

func (p *LinearProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewOrganizationDataSource,
		NewTeamDataSource,
		NewTeamsDataSource,
		NewWorkflowStatesDataSource,
		NewLabelsDataSource,
		NewUserDataSource,
		NewUsersDataSource,
	}
}
