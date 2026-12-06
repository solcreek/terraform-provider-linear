package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var (
	_ resource.Resource                   = (*teamLabelResource)(nil)
	_ resource.ResourceWithConfigure      = (*teamLabelResource)(nil)
	_ resource.ResourceWithValidateConfig = (*teamLabelResource)(nil)
	_ resource.ResourceWithImportState    = (*teamLabelResource)(nil)
)

func NewTeamLabelResource() resource.Resource {
	return &teamLabelResource{}
}

type teamLabelResource struct {
	client *linear.Client
}

type teamLabelResourceModel struct {
	ID          types.String `tfsdk:"id"`
	TeamID      types.String `tfsdk:"team_id"`
	Name        types.String `tfsdk:"name"`
	Color       types.String `tfsdk:"color"`
	Description types.String `tfsdk:"description"`
	IsGroup     types.Bool   `tfsdk:"is_group"`
	GroupType   types.String `tfsdk:"group_type"`
	ParentID    types.String `tfsdk:"parent_id"`
	Retired     types.Bool   `tfsdk:"retired"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}

func (m *teamLabelResourceModel) toCommon() *labelModel {
	return &labelModel{
		ID:          m.ID,
		TeamID:      m.TeamID,
		Name:        m.Name,
		Color:       m.Color,
		Description: m.Description,
		IsGroup:     m.IsGroup,
		GroupType:   m.GroupType,
		ParentID:    m.ParentID,
		Retired:     m.Retired,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func (m *teamLabelResourceModel) applyFromAPI(lbl *linear.IssueLabel) {
	m.ID = types.StringValue(lbl.ID)
	m.TeamID = refIDOrNull(lbl.Team)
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

func (r *teamLabelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team_label"
}

func (r *teamLabelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Linear issue label or label group scoped to a single team.",
		Attributes:          commonLabelAttributes(false),
	}
}

func (r *teamLabelResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (r *teamLabelResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var cfg teamLabelResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	validateLabelGroupConfig(cfg.IsGroup, cfg.GroupType, &resp.Diagnostics)
}

func (r *teamLabelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan teamLabelResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, ok := createLabelCommon(ctx, r.client, plan.toCommon(), false, &resp.Diagnostics)
	if !ok {
		return
	}
	plan.applyFromAPI(created)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *teamLabelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state teamLabelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	lbl, removed, ok := readLabelCommon(ctx, r.client, state.ID.ValueString(), false, &resp.Diagnostics)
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

func (r *teamLabelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan teamLabelResourceModel
	var state teamLabelResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, ok := updateLabelCommon(ctx, r.client, plan.toCommon(), state.toCommon(), false, &resp.Diagnostics)
	if !ok {
		return
	}
	plan.applyFromAPI(updated)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *teamLabelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state teamLabelResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	deleteLabelCommon(ctx, r.client, state.ID.ValueString(), &resp.Diagnostics)
}

func (r *teamLabelResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if isUUID(req.ID) {
		resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
		return
	}

	parts := strings.SplitN(req.ID, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			"Invalid team label import ID",
			fmt.Sprintf("Expected a label UUID or <team_key>:<label_name>, got %q.", req.ID),
		)
		return
	}

	lbl, err := findTeamLabelByKeyAndName(ctx, r.client, parts[0], parts[1])
	if err != nil {
		resp.Diagnostics.AddError("Error importing Linear team label", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), lbl.ID)...)
}
