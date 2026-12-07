package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var (
	_ resource.Resource                   = (*webhookResource)(nil)
	_ resource.ResourceWithConfigure      = (*webhookResource)(nil)
	_ resource.ResourceWithValidateConfig = (*webhookResource)(nil)
	_ resource.ResourceWithImportState    = (*webhookResource)(nil)
)

func NewWebhookResource() resource.Resource {
	return &webhookResource{}
}

type webhookResource struct {
	client *linear.Client
}

type webhookResourceModel struct {
	ID             types.String `tfsdk:"id"`
	URL            types.String `tfsdk:"url"`
	Label          types.String `tfsdk:"label"`
	Enabled        types.Bool   `tfsdk:"enabled"`
	AllPublicTeams types.Bool   `tfsdk:"all_public_teams"`
	TeamID         types.String `tfsdk:"team_id"`
	ResourceTypes  types.Set    `tfsdk:"resource_types"`
	Secret         types.String `tfsdk:"secret"`
	CreatedAt      types.String `tfsdk:"created_at"`
	UpdatedAt      types.String `tfsdk:"updated_at"`
}

func (r *webhookResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_webhook"
}

func (r *webhookResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Linear outbound HTTP webhook scoped to a team or all public teams.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the webhook.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "HTTPS target URL that receives webhook events.",
				Required:            true,
			},
			"resource_types": schema.SetAttribute{
				MarkdownDescription: "Set of Linear resource types to subscribe to (e.g. `Issue`, `Comment`, `IssueLabel`, `Project`, `ProjectUpdate`, `Document`).",
				ElementType:         types.StringType,
				Required:            true,
				Validators: []validator.Set{
					setvalidator.SizeAtLeast(1),
				},
			},
			"label": schema.StringAttribute{
				MarkdownDescription: "Human-readable label for the webhook.",
				Optional:            true,
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the webhook is active. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
			},
			"all_public_teams": schema.BoolAttribute{
				MarkdownDescription: "Subscribe to events across all public teams in the workspace. Conflicts with `team_id`.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
			"team_id": schema.StringAttribute{
				MarkdownDescription: "UUID of a specific team to scope the webhook to. Conflicts with `all_public_teams = true`.",
				Optional:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"secret": schema.StringAttribute{
				MarkdownDescription: "HMAC signing secret for verifying webhook payloads. Linear generates one automatically if omitted.",
				Optional:            true,
				Computed:            true,
				Sensitive:           true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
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

func (r *webhookResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (r *webhookResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var cfg webhookResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !cfg.TeamID.IsNull() && !cfg.TeamID.IsUnknown() &&
		!cfg.AllPublicTeams.IsNull() && !cfg.AllPublicTeams.IsUnknown() &&
		cfg.AllPublicTeams.ValueBool() {
		resp.Diagnostics.AddAttributeError(
			path.Root("all_public_teams"),
			"Conflicting webhook scope",
			"all_public_teams cannot be true when team_id is specified.",
		)
	}
}

func (r *webhookResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan webhookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var resourceTypes []string
	resp.Diagnostics.Append(plan.ResourceTypes.ElementsAs(ctx, &resourceTypes, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := map[string]any{
		"url":           plan.URL.ValueString(),
		"resourceTypes": resourceTypes,
	}
	setStringIfKnown(input, "label", plan.Label)
	setBoolIfKnown(input, "enabled", plan.Enabled)
	setBoolIfKnown(input, "allPublicTeams", plan.AllPublicTeams)
	setStringIfKnown(input, "teamId", plan.TeamID)
	setStringIfKnown(input, "secret", plan.Secret)

	created, err := r.client.CreateWebhook(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Linear webhook", err.Error())
		return
	}
	mapWebhookToModel(ctx, created, &plan, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *webhookResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state webhookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	wh, err := r.client.GetWebhook(ctx, state.ID.ValueString())
	if err != nil {
		if errors.Is(err, linear.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Linear webhook", err.Error())
		return
	}
	if wh.ArchivedAt != nil {
		resp.State.RemoveResource(ctx)
		return
	}

	mapWebhookToModel(ctx, wh, &state, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *webhookResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan webhookResourceModel
	var state webhookResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := map[string]any{}
	setStringUpdate(input, "url", plan.URL, state.URL)
	setNullableStringUpdate(input, "label", plan.Label, state.Label)
	setBoolUpdate(input, "enabled", plan.Enabled, state.Enabled)
	setStringUpdate(input, "secret", plan.Secret, state.Secret)

	if !plan.ResourceTypes.Equal(state.ResourceTypes) {
		var rts []string
		resp.Diagnostics.Append(plan.ResourceTypes.ElementsAs(ctx, &rts, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		input["resourceTypes"] = rts
	}

	var wh *linear.Webhook
	var err error
	if len(input) > 0 {
		wh, err = r.client.UpdateWebhook(ctx, state.ID.ValueString(), input)
	} else {
		wh, err = r.client.GetWebhook(ctx, state.ID.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Error updating Linear webhook", err.Error())
		return
	}

	mapWebhookToModel(ctx, wh, &plan, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *webhookResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state webhookResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteWebhook(ctx, state.ID.ValueString()); err != nil && !errors.Is(err, linear.ErrNotFound) {
		resp.Diagnostics.AddError("Error deleting Linear webhook", err.Error())
	}
}

func (r *webhookResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func mapWebhookToModel(ctx context.Context, wh *linear.Webhook, m *webhookResourceModel, diags *diag.Diagnostics) {
	m.ID = types.StringValue(wh.ID)
	m.URL = stringOrNull(wh.URL)
	m.Label = stringOrNull(wh.Label)
	m.Enabled = types.BoolValue(wh.Enabled)
	m.AllPublicTeams = types.BoolValue(wh.AllPublicTeams)
	m.TeamID = refIDOrNull(wh.Team)
	if wh.Secret != nil {
		m.Secret = types.StringValue(*wh.Secret)
	} else if m.Secret.IsUnknown() {
		m.Secret = types.StringNull()
	}
	rtSet, d := types.SetValueFrom(ctx, types.StringType, wh.ResourceTypes)
	diags.Append(d...)
	m.ResourceTypes = rtSet
	m.CreatedAt = types.StringValue(wh.CreatedAt)
	m.UpdatedAt = types.StringValue(wh.UpdatedAt)
}
