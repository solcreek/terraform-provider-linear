package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/numberplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var (
	_ resource.Resource                = (*teamMembershipResource)(nil)
	_ resource.ResourceWithConfigure   = (*teamMembershipResource)(nil)
	_ resource.ResourceWithImportState = (*teamMembershipResource)(nil)
)

func NewTeamMembershipResource() resource.Resource {
	return &teamMembershipResource{}
}

type teamMembershipResource struct {
	client *linear.Client
}

type teamMembershipResourceModel struct {
	ID        types.String `tfsdk:"id"`
	TeamID    types.String `tfsdk:"team_id"`
	UserID    types.String `tfsdk:"user_id"`
	Owner     types.Bool   `tfsdk:"owner"`
	SortOrder types.Number `tfsdk:"sort_order"`
	CreatedAt types.String `tfsdk:"created_at"`
	UpdatedAt types.String `tfsdk:"updated_at"`
}

func (r *teamMembershipResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_team_membership"
}

func (r *teamMembershipResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a user's membership and owner role within a Linear team.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the team membership.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"team_id": schema.StringAttribute{
				MarkdownDescription: "UUID of the Linear team.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"user_id": schema.StringAttribute{
				MarkdownDescription: "UUID of the Linear user.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"owner": schema.BoolAttribute{
				MarkdownDescription: "Whether the user is an owner of this team.",
				Optional:            true,
				Computed:            true,
			},
			"sort_order": schema.NumberAttribute{
				MarkdownDescription: "Relative sort order of the team in the user's sidebar.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Number{
					numberplanmodifier.UseStateForUnknown(),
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

func (r *teamMembershipResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func (r *teamMembershipResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan teamMembershipResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := map[string]any{
		"teamId": plan.TeamID.ValueString(),
		"userId": plan.UserID.ValueString(),
	}
	setBoolIfKnown(input, "owner", plan.Owner)
	if so, ok := numberToFloat64(plan.SortOrder); ok {
		input["sortOrder"] = so
	}

	created, err := r.client.CreateTeamMembership(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Linear team membership", err.Error())
		return
	}
	mapTeamMembershipToModel(created, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *teamMembershipResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state teamMembershipResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tm, err := r.client.GetTeamMembership(ctx, state.ID.ValueString())
	if err != nil {
		if errors.Is(err, linear.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Linear team membership", err.Error())
		return
	}
	if tm.ArchivedAt != nil {
		resp.State.RemoveResource(ctx)
		return
	}
	mapTeamMembershipToModel(tm, &state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *teamMembershipResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan teamMembershipResourceModel
	var state teamMembershipResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := map[string]any{}
	setBoolUpdate(input, "owner", plan.Owner, state.Owner)
	if !plan.SortOrder.IsUnknown() && !plan.SortOrder.IsNull() && !plan.SortOrder.Equal(state.SortOrder) {
		if so, ok := numberToFloat64(plan.SortOrder); ok {
			input["sortOrder"] = so
		}
	}

	var tm *linear.TeamMembership
	var err error
	if len(input) > 0 {
		tm, err = r.client.UpdateTeamMembership(ctx, state.ID.ValueString(), input)
	} else {
		tm, err = r.client.GetTeamMembership(ctx, state.ID.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Error updating Linear team membership", err.Error())
		return
	}

	mapTeamMembershipToModel(tm, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *teamMembershipResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state teamMembershipResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteTeamMembership(ctx, state.ID.ValueString()); err != nil && !errors.Is(err, linear.ErrNotFound) {
		resp.Diagnostics.AddError("Error deleting Linear team membership", err.Error())
	}
}

func (r *teamMembershipResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if isUUID(req.ID) {
		resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
		return
	}

	parts := strings.SplitN(req.ID, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError(
			"Invalid team membership import ID",
			fmt.Sprintf("Expected a membership UUID or <team_key>:<user_email>, got %q.", req.ID),
		)
		return
	}

	team, err := r.client.GetTeamByKey(ctx, parts[0])
	if err != nil {
		resp.Diagnostics.AddError("Error resolving team key for team membership import", err.Error())
		return
	}
	memberships, err := r.client.ListTeamMemberships(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing Linear team memberships for import", err.Error())
		return
	}
	for _, m := range memberships {
		if m.ArchivedAt == nil && m.Team != nil && m.Team.ID == team.ID && m.User != nil && strings.EqualFold(m.User.Email, parts[1]) {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), m.ID)...)
			return
		}
	}
	resp.Diagnostics.AddError(
		"Team membership not found",
		fmt.Sprintf("No active membership found for user %q in team %q.", parts[1], parts[0]),
	)
}

func mapTeamMembershipToModel(tm *linear.TeamMembership, m *teamMembershipResourceModel) {
	m.ID = types.StringValue(tm.ID)
	m.TeamID = refIDOrNull(tm.Team)
	if tm.User != nil {
		m.UserID = types.StringValue(tm.User.ID)
	} else {
		m.UserID = types.StringNull()
	}
	m.Owner = types.BoolValue(tm.Owner)
	m.SortOrder = decimalNumberValue(tm.SortOrder)
	m.CreatedAt = types.StringValue(tm.CreatedAt)
	m.UpdatedAt = types.StringValue(tm.UpdatedAt)
}
