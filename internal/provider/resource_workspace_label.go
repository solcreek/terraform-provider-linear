package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var (
	_ resource.Resource                   = (*workspaceLabelResource)(nil)
	_ resource.ResourceWithConfigure      = (*workspaceLabelResource)(nil)
	_ resource.ResourceWithValidateConfig = (*workspaceLabelResource)(nil)
	_ resource.ResourceWithImportState    = (*workspaceLabelResource)(nil)
)

func NewWorkspaceLabelResource() resource.Resource {
	return &workspaceLabelResource{}
}

type workspaceLabelResource struct {
	client *linear.Client
}

type workspaceLabelResourceModel struct {
	ID                types.String `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	Color             types.String `tfsdk:"color"`
	Description       types.String `tfsdk:"description"`
	IsGroup           types.Bool   `tfsdk:"is_group"`
	GroupType         types.String `tfsdk:"group_type"`
	ParentID          types.String `tfsdk:"parent_id"`
	ReplaceTeamLabels types.Bool   `tfsdk:"replace_team_labels"`
	Retired           types.Bool   `tfsdk:"retired"`
	CreatedAt         types.String `tfsdk:"created_at"`
	UpdatedAt         types.String `tfsdk:"updated_at"`
}

func (m *workspaceLabelResourceModel) toCommon() *labelModel {
	return &labelModel{
		ID:                m.ID,
		Name:              m.Name,
		Color:             m.Color,
		Description:       m.Description,
		IsGroup:           m.IsGroup,
		GroupType:         m.GroupType,
		ParentID:          m.ParentID,
		ReplaceTeamLabels: m.ReplaceTeamLabels,
		Retired:           m.Retired,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
	}
}

func (m *workspaceLabelResourceModel) applyFromAPI(lbl *linear.IssueLabel) {
	m.ID = types.StringValue(lbl.ID)
	m.Name = types.StringValue(lbl.Name)
	m.Color = types.StringValue(lbl.Color)
	m.Description = stringOrNull(lbl.Description)
	m.IsGroup = types.BoolValue(lbl.IsGroup)
	m.GroupType = stringOrNull(lbl.GroupType)
	m.ParentID = refIDOrNull(lbl.Parent)
	m.Retired = types.BoolValue(lbl.RetiredAt != nil)
	m.CreatedAt = types.StringValue(lbl.CreatedAt)
	m.UpdatedAt = types.StringValue(lbl.UpdatedAt)
}

func (r *workspaceLabelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspace_label"
}

func (r *workspaceLabelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Linear workspace-wide issue label or label group available across all teams.",
		Attributes:          commonLabelAttributes(true),
	}
}

func (r *workspaceLabelResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (r *workspaceLabelResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var cfg workspaceLabelResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateLabelGroupConfig(cfg.IsGroup, cfg.GroupType, &resp.Diagnostics)
}

func (r *workspaceLabelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan workspaceLabelResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, ok := createLabelCommon(ctx, r.client, plan.toCommon(), true, &resp.Diagnostics)
	if !ok {
		return
	}
	plan.applyFromAPI(created)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *workspaceLabelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state workspaceLabelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	lbl, removed, ok := readLabelCommon(ctx, r.client, state.ID.ValueString(), true, &resp.Diagnostics)
	if !ok {
		return
	}
	if removed {
		resp.State.RemoveResource(ctx)
		return
	}
	state.applyFromAPI(lbl)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *workspaceLabelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan workspaceLabelResourceModel
	var state workspaceLabelResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, ok := updateLabelCommon(ctx, r.client, plan.toCommon(), state.toCommon(), true, &resp.Diagnostics)
	if !ok {
		return
	}
	plan.applyFromAPI(updated)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *workspaceLabelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state workspaceLabelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	deleteLabelCommon(ctx, r.client, state.ID.ValueString(), &resp.Diagnostics)
}

func (r *workspaceLabelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if isUUID(req.ID) {
		resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
		return
	}

	lbl, err := findWorkspaceLabelByName(ctx, r.client, req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error importing Linear workspace label", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), lbl.ID)...)
}
