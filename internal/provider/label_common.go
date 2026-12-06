package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/solcreek/terraform-provider-linear/internal/linear"
)

type labelModel struct {
	ID                types.String
	TeamID            types.String
	Name              types.String
	Color             types.String
	Description       types.String
	IsGroup           types.Bool
	GroupType         types.String
	ParentID          types.String
	ReplaceTeamLabels types.Bool
	Retired           types.Bool
	CreatedAt         types.String
	UpdatedAt         types.String
}

func commonLabelAttributes(isWorkspace bool) map[string]schema.Attribute {
	attrs := map[string]schema.Attribute{
		"id": schema.StringAttribute{
			MarkdownDescription: "UUID of the label.",
			Computed:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"name": schema.StringAttribute{
			MarkdownDescription: "Name of the label.",
			Required:            true,
		},
		"color": schema.StringAttribute{
			MarkdownDescription: "Hex color of the label (e.g., `#5e6ad2`). If omitted, Linear assigns a default color.",
			Optional:            true,
			Computed:            true,
			Validators:          []validator.String{hexColorValidator()},
		},
		"description": schema.StringAttribute{
			MarkdownDescription: "Description of the label.",
			Optional:            true,
		},
		"is_group": schema.BoolAttribute{
			MarkdownDescription: "Whether this label is a label group container (`true`) rather than a directly assignable label (`false`).",
			Optional:            true,
			Computed:            true,
		},
		"group_type": schema.StringAttribute{
			MarkdownDescription: "Selection mode when `is_group = true`: `singleSelect` or `multiSelect`.",
			Optional:            true,
			Computed:            true,
			Validators: []validator.String{
				stringvalidator.OneOf("singleSelect", "multiSelect"),
			},
		},
		"parent_id": schema.StringAttribute{
			MarkdownDescription: "UUID of the parent label group when nesting this label under a group.",
			Optional:            true,
		},
		"retired": schema.BoolAttribute{
			MarkdownDescription: "Whether this label is retired (hidden from active pickers without deleting historical usage).",
			Optional:            true,
			Computed:            true,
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
	}

	if isWorkspace {
		attrs["replace_team_labels"] = schema.BoolAttribute{
			MarkdownDescription: "If `true`, replaces existing team-scoped labels of the same name with this workspace label.",
			Optional:            true,
		}
	} else {
		attrs["team_id"] = schema.StringAttribute{
			MarkdownDescription: "UUID of the team that owns this label.",
			Required:            true,
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		}
	}
	return attrs
}

func validateLabelGroupConfig(isGroup types.Bool, groupType types.String, diags *diag.Diagnostics) {
	if !isGroup.IsNull() && !isGroup.IsUnknown() && !isGroup.ValueBool() {
		if !groupType.IsNull() && !groupType.IsUnknown() {
			diags.AddAttributeError(
				path.Root("group_type"),
				"Invalid group_type configuration",
				"group_type can only be set when is_group is true.",
			)
		}
	}
}

func createLabelCommon(ctx context.Context, client *linear.Client, m *labelModel, isWorkspace bool, diags *diag.Diagnostics) (*linear.IssueLabel, bool) {
	input := map[string]any{
		"name": m.Name.ValueString(),
	}
	if !isWorkspace {
		input["teamId"] = m.TeamID.ValueString()
	}
	setStringIfKnown(input, "color", m.Color)
	setStringIfKnown(input, "description", m.Description)
	setBoolIfKnown(input, "isGroup", m.IsGroup)
	setStringIfKnown(input, "groupType", m.GroupType)
	setStringIfKnown(input, "parentId", m.ParentID)

	var replaceTeamLabels *bool
	if isWorkspace && !m.ReplaceTeamLabels.IsNull() && !m.ReplaceTeamLabels.IsUnknown() {
		v := m.ReplaceTeamLabels.ValueBool()
		replaceTeamLabels = &v
	}

	created, err := client.CreateIssueLabel(ctx, input, replaceTeamLabels)
	if err != nil {
		diags.AddError("Error creating Linear label", err.Error())
		return nil, false
	}

	if !m.Retired.IsNull() && !m.Retired.IsUnknown() && m.Retired.ValueBool() {
		retired, err := client.RetireIssueLabel(ctx, created.ID)
		if err != nil {
			diags.AddError("Error retiring newly created Linear label", err.Error())
			return nil, false
		}
		created = retired
	}

	return created, true
}

func readLabelCommon(ctx context.Context, client *linear.Client, id string, expectWorkspace bool, diags *diag.Diagnostics) (lbl *linear.IssueLabel, removed bool, ok bool) {
	got, err := client.GetIssueLabel(ctx, id)
	if err != nil {
		if errors.Is(err, linear.ErrNotFound) {
			return nil, true, true
		}
		diags.AddError("Error reading Linear label", err.Error())
		return nil, false, false
	}
	if got.ArchivedAt != nil {
		return nil, true, true
	}
	if expectWorkspace && got.Team != nil {
		diags.AddError(
			"Label scope mismatch",
			fmt.Sprintf("Label %s belongs to team %s, expected a workspace-level label.", got.ID, got.Team.ID),
		)
		return nil, false, false
	}
	if !expectWorkspace && got.Team == nil {
		diags.AddError(
			"Label scope mismatch",
			fmt.Sprintf("Label %s is a workspace-level label, expected a team-scoped label.", got.ID),
		)
		return nil, false, false
	}
	return got, false, true
}

func updateLabelCommon(ctx context.Context, client *linear.Client, plan, state *labelModel, isWorkspace bool, diags *diag.Diagnostics) (*linear.IssueLabel, bool) {
	input := map[string]any{}
	setStringUpdate(input, "name", plan.Name, state.Name)
	setStringUpdate(input, "color", plan.Color, state.Color)
	setNullableStringUpdate(input, "description", plan.Description, state.Description)
	setBoolUpdate(input, "isGroup", plan.IsGroup, state.IsGroup)
	if !plan.GroupType.IsUnknown() && !plan.GroupType.Equal(state.GroupType) {
		if plan.GroupType.IsNull() {
			if !plan.IsGroup.IsNull() && plan.IsGroup.ValueBool() {
				input["groupType"] = nil
			}
		} else {
			input["groupType"] = plan.GroupType.ValueString()
		}
	}
	setNullableStringUpdate(input, "parentId", plan.ParentID, state.ParentID)

	var replaceTeamLabels *bool
	if isWorkspace && !plan.ReplaceTeamLabels.IsNull() && !plan.ReplaceTeamLabels.IsUnknown() {
		v := plan.ReplaceTeamLabels.ValueBool()
		replaceTeamLabels = &v
	}

	var current *linear.IssueLabel
	var err error
	if len(input) > 0 {
		current, err = client.UpdateIssueLabel(ctx, state.ID.ValueString(), input, replaceTeamLabels)
		if err != nil {
			diags.AddError("Error updating Linear label", err.Error())
			return nil, false
		}
	}

	if !plan.Retired.IsUnknown() && !plan.Retired.IsNull() && !plan.Retired.Equal(state.Retired) {
		if plan.Retired.ValueBool() {
			current, err = client.RetireIssueLabel(ctx, state.ID.ValueString())
		} else {
			current, err = client.RestoreIssueLabel(ctx, state.ID.ValueString())
		}
		if err != nil {
			diags.AddError("Error updating Linear label retired state", err.Error())
			return nil, false
		}
	}

	if current == nil {
		current, err = client.GetIssueLabel(ctx, state.ID.ValueString())
		if err != nil {
			diags.AddError("Error reading Linear label after update", err.Error())
			return nil, false
		}
	}
	return current, true
}

func deleteLabelCommon(ctx context.Context, client *linear.Client, id string, diags *diag.Diagnostics) {
	if err := client.DeleteIssueLabel(ctx, id); err != nil {
		if errors.Is(err, linear.ErrNotFound) {
			return
		}
		diags.AddError("Error deleting Linear label", err.Error())
	}
}

func findWorkspaceLabelByName(ctx context.Context, client *linear.Client, name string) (*linear.IssueLabel, error) {
	labels, err := client.ListIssueLabels(ctx, map[string]any{
		"team": map[string]any{"null": true},
	})
	if err != nil {
		return nil, err
	}
	for i := range labels {
		if labels[i].ArchivedAt == nil && strings.EqualFold(labels[i].Name, name) {
			return &labels[i], nil
		}
	}
	return nil, fmt.Errorf("no active workspace label named %q found", name)
}

func findTeamLabelByKeyAndName(ctx context.Context, client *linear.Client, teamKey, name string) (*linear.IssueLabel, error) {
	team, err := client.GetTeamByKey(ctx, teamKey)
	if err != nil {
		return nil, err
	}
	labels, err := client.ListIssueLabels(ctx, map[string]any{
		"team": map[string]any{"id": map[string]any{"eq": team.ID}},
	})
	if err != nil {
		return nil, err
	}
	for i := range labels {
		if labels[i].ArchivedAt == nil && strings.EqualFold(labels[i].Name, name) {
			return &labels[i], nil
		}
	}
	return nil, fmt.Errorf("no active label named %q found in team %q", name, teamKey)
}
