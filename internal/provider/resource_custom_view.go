package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

var (
	_ resource.Resource                = (*customViewResource)(nil)
	_ resource.ResourceWithConfigure   = (*customViewResource)(nil)
	_ resource.ResourceWithImportState = (*customViewResource)(nil)
)

func NewCustomViewResource() resource.Resource {
	return &customViewResource{}
}

type customViewResource struct {
	client *linear.Client
}

type customViewResourceModel struct {
	ID                   types.String        `tfsdk:"id"`
	Name                 types.String        `tfsdk:"name"`
	Description          types.String        `tfsdk:"description"`
	Icon                 types.String        `tfsdk:"icon"`
	Color                types.String        `tfsdk:"color"`
	Shared               types.Bool          `tfsdk:"shared"`
	TeamID               types.String        `tfsdk:"team_id"`
	OwnerID              types.String        `tfsdk:"owner_id"`
	FilterData           normalizedJSONValue `tfsdk:"filter_data"`
	ProjectFilterData    normalizedJSONValue `tfsdk:"project_filter_data"`
	InitiativeFilterData normalizedJSONValue `tfsdk:"initiative_filter_data"`
	FeedItemFilterData   normalizedJSONValue `tfsdk:"feed_item_filter_data"`
	ModelName            types.String        `tfsdk:"model_name"`
	SlugID               types.String        `tfsdk:"slug_id"`
	CreatedAt            types.String        `tfsdk:"created_at"`
	UpdatedAt            types.String        `tfsdk:"updated_at"`
}

func (r *customViewResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_custom_view"
}

func (r *customViewResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Linear custom view (for issues, projects, initiatives, or feed items). Use `jsonencode(...)` for filter attributes.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "UUID of the custom view.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Display name of the custom view.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Optional description of the custom view.",
				Optional:            true,
			},
			"icon": schema.StringAttribute{
				MarkdownDescription: "Optional icon name.",
				Optional:            true,
			},
			"color": schema.StringAttribute{
				MarkdownDescription: "Optional hex color (e.g. `#5e6ad2`).",
				Optional:            true,
				Validators:          []validator.String{hexColorValidator()},
			},
			"shared": schema.BoolAttribute{
				MarkdownDescription: "Whether the view is shared with the workspace or team (`true`) or personal (`false`).",
				Optional:            true,
				Computed:            true,
			},
			"team_id": schema.StringAttribute{
				MarkdownDescription: "Optional team UUID if scoped to a team.",
				Optional:            true,
			},
			"owner_id": schema.StringAttribute{
				MarkdownDescription: "UUID of the user who owns this view.",
				Optional:            true,
				Computed:            true,
			},
			"filter_data": schema.StringAttribute{
				CustomType:          normalizedJSONType{},
				MarkdownDescription: "Issue filter JSON object (`IssueFilter`). Use `jsonencode(...)`.",
				Optional:            true,
				Computed:            true,
			},
			"project_filter_data": schema.StringAttribute{
				CustomType:          normalizedJSONType{},
				MarkdownDescription: "Project filter JSON object (`ProjectFilter`) for project views. Use `jsonencode(...)`.",
				Optional:            true,
			},
			"initiative_filter_data": schema.StringAttribute{
				CustomType:          normalizedJSONType{},
				MarkdownDescription: "Initiative filter JSON object (`InitiativeFilter`) for initiative views. Use `jsonencode(...)`.",
				Optional:            true,
			},
			"feed_item_filter_data": schema.StringAttribute{
				CustomType:          normalizedJSONType{},
				MarkdownDescription: "Feed item filter JSON object (`FeedItemFilter`) for feed views. Use `jsonencode(...)`.",
				Optional:            true,
			},
			"model_name": schema.StringAttribute{
				MarkdownDescription: "Target entity type (`Issue`, `Project`, `Initiative`, or `FeedItem`).",
				Computed:            true,
			},
			"slug_id": schema.StringAttribute{
				MarkdownDescription: "Short URL slug of the custom view.",
				Computed:            true,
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

func (r *customViewResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = requireLinearClient(req.ProviderData, &resp.Diagnostics)
}

func setJSONFilterIfKnown(input map[string]any, fieldName string, attrPath path.Path, v normalizedJSONValue, diags *diag.Diagnostics) {
	if v.IsNull() || v.IsUnknown() {
		return
	}
	var parsed any
	if err := json.Unmarshal([]byte(v.ValueString()), &parsed); err != nil {
		diags.AddAttributeError(attrPath, "Invalid JSON filter", err.Error())
		return
	}
	input[fieldName] = parsed
}

func setJSONFilterUpdate(ctx context.Context, input map[string]any, fieldName string, attrPath path.Path, plan, state normalizedJSONValue, diags *diag.Diagnostics) {
	if plan.IsUnknown() {
		return
	}
	if plan.IsNull() {
		if !state.IsNull() {
			input[fieldName] = nil
		}
		return
	}
	if !state.IsNull() && !state.IsUnknown() {
		eq, d := plan.StringSemanticEquals(ctx, state)
		diags.Append(d...)
		if diags.HasError() || eq {
			return
		}
	}
	var parsed any
	if err := json.Unmarshal([]byte(plan.ValueString()), &parsed); err != nil {
		diags.AddAttributeError(attrPath, "Invalid JSON filter", err.Error())
		return
	}
	input[fieldName] = parsed
}

func (r *customViewResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan customViewResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := map[string]any{
		"name": plan.Name.ValueString(),
	}
	setStringIfKnown(input, "description", plan.Description)
	setStringIfKnown(input, "icon", plan.Icon)
	setStringIfKnown(input, "color", plan.Color)
	setBoolIfKnown(input, "shared", plan.Shared)
	setStringIfKnown(input, "teamId", plan.TeamID)
	setStringIfKnown(input, "ownerId", plan.OwnerID)
	setJSONFilterIfKnown(input, "filterData", path.Root("filter_data"), plan.FilterData, &resp.Diagnostics)
	setJSONFilterIfKnown(input, "projectFilterData", path.Root("project_filter_data"), plan.ProjectFilterData, &resp.Diagnostics)
	setJSONFilterIfKnown(input, "initiativeFilterData", path.Root("initiative_filter_data"), plan.InitiativeFilterData, &resp.Diagnostics)
	setJSONFilterIfKnown(input, "feedItemFilterData", path.Root("feed_item_filter_data"), plan.FeedItemFilterData, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.CreateCustomView(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Linear custom view", err.Error())
		return
	}
	mapCustomViewToModel(created, &plan, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *customViewResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state customViewResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	cv, err := r.client.GetCustomView(ctx, state.ID.ValueString())
	if err != nil {
		if errors.Is(err, linear.ErrNotFound) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading Linear custom view", err.Error())
		return
	}
	if cv.ArchivedAt != nil {
		resp.State.RemoveResource(ctx)
		return
	}
	mapCustomViewToModel(cv, &state, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *customViewResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan customViewResourceModel
	var state customViewResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := map[string]any{}
	setStringUpdate(input, "name", plan.Name, state.Name)
	setNullableStringUpdate(input, "description", plan.Description, state.Description)
	setNullableStringUpdate(input, "icon", plan.Icon, state.Icon)
	setNullableStringUpdate(input, "color", plan.Color, state.Color)
	setBoolUpdate(input, "shared", plan.Shared, state.Shared)
	setNullableStringUpdate(input, "teamId", plan.TeamID, state.TeamID)
	setStringUpdate(input, "ownerId", plan.OwnerID, state.OwnerID)
	setJSONFilterUpdate(ctx, input, "filterData", path.Root("filter_data"), plan.FilterData, state.FilterData, &resp.Diagnostics)
	setJSONFilterUpdate(ctx, input, "projectFilterData", path.Root("project_filter_data"), plan.ProjectFilterData, state.ProjectFilterData, &resp.Diagnostics)
	setJSONFilterUpdate(ctx, input, "initiativeFilterData", path.Root("initiative_filter_data"), plan.InitiativeFilterData, state.InitiativeFilterData, &resp.Diagnostics)
	setJSONFilterUpdate(ctx, input, "feedItemFilterData", path.Root("feed_item_filter_data"), plan.FeedItemFilterData, state.FeedItemFilterData, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	var cv *linear.CustomView
	var err error
	if len(input) > 0 {
		cv, err = r.client.UpdateCustomView(ctx, state.ID.ValueString(), input)
	} else {
		cv, err = r.client.GetCustomView(ctx, state.ID.ValueString())
	}
	if err != nil {
		resp.Diagnostics.AddError("Error updating Linear custom view", err.Error())
		return
	}
	mapCustomViewToModel(cv, &plan, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *customViewResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state customViewResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteCustomView(ctx, state.ID.ValueString()); err != nil && !errors.Is(err, linear.ErrNotFound) {
		resp.Diagnostics.AddError("Error deleting Linear custom view", err.Error())
	}
}

func (r *customViewResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if isUUID(req.ID) {
		resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
		return
	}

	views, err := r.client.ListCustomViews(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Error listing Linear custom views for import", err.Error())
		return
	}
	for _, v := range views {
		if v.ArchivedAt == nil && strings.EqualFold(v.Name, req.ID) {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), v.ID)...)
			return
		}
	}
	resp.Diagnostics.AddError(
		"Custom view not found",
		fmt.Sprintf("No active custom view named %q found.", req.ID),
	)
}

func mapCustomViewToModel(cv *linear.CustomView, m *customViewResourceModel, diags *diag.Diagnostics) {
	m.ID = types.StringValue(cv.ID)
	m.Name = types.StringValue(cv.Name)
	m.Description = stringOrNull(cv.Description)
	m.Icon = stringOrNull(cv.Icon)
	m.Color = stringOrNull(cv.Color)
	m.Shared = types.BoolValue(cv.Shared)
	m.TeamID = refIDOrNull(cv.Team)
	m.OwnerID = refIDOrNull(cv.Owner)
	m.ModelName = types.StringValue(cv.ModelName)
	m.SlugID = types.StringValue(cv.SlugID)
	m.CreatedAt = types.StringValue(cv.CreatedAt)
	m.UpdatedAt = types.StringValue(cv.UpdatedAt)

	fd, err := decodeTemplateData(cv.FilterData)
	if err != nil {
		diags.AddError("Error decoding customView.filterData", err.Error())
		return
	}
	m.FilterData = fd

	pfd, err := decodeOptionalJSON(cv.ProjectFilterData)
	if err != nil {
		diags.AddError("Error decoding customView.projectFilterData", err.Error())
		return
	}
	m.ProjectFilterData = pfd

	ifd, err := decodeOptionalJSON(cv.InitiativeFilterData)
	if err != nil {
		diags.AddError("Error decoding customView.initiativeFilterData", err.Error())
		return
	}
	m.InitiativeFilterData = ifd

	ffd, err := decodeOptionalJSON(cv.FeedItemFilterData)
	if err != nil {
		diags.AddError("Error decoding customView.feedItemFilterData", err.Error())
		return
	}
	m.FeedItemFilterData = ffd
}
