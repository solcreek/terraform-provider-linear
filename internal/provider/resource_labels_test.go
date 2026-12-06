package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccLabelsResources_WorkspaceAndTeam(t *testing.T) {
	_, provCfg := startFakeLinear(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Validation error when group_type set on non-group label
			{
				Config: provCfg + `
resource "linear_workspace_label" "invalid" {
  name       = "Invalid"
  is_group   = false
  group_type = "multiSelect"
}
`,
				ExpectError: regexp.MustCompile(`group_type can only be set when is_group is true`),
			},
			// Create workspace label group + child label + team label group + child label
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_workspace_label" "area_group" {
  name       = "Area"
  color      = "#bec2c8"
  is_group   = true
  group_type = "multiSelect"
}

resource "linear_workspace_label" "area_infra" {
  name        = "infra"
  color       = "#26b5ce"
  description = "Infrastructure tasks"
  parent_id   = linear_workspace_label.area_group.id
}

resource "linear_team_label" "component_group" {
  team_id    = linear_team.eng.id
  name       = "Component"
  color      = "#5e6ad2"
  is_group   = true
  group_type = "singleSelect"
}

resource "linear_team_label" "component_api" {
  team_id   = linear_team.eng.id
  name      = "api"
  color     = "#eb5757"
  parent_id = linear_team_label.component_group.id
  retired   = false
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_workspace_label.area_group", "is_group", "true"),
					resource.TestCheckResourceAttr("linear_workspace_label.area_group", "group_type", "multiSelect"),
					resource.TestCheckResourceAttrPair("linear_workspace_label.area_infra", "parent_id", "linear_workspace_label.area_group", "id"),
					resource.TestCheckResourceAttr("linear_team_label.component_group", "is_group", "true"),
					resource.TestCheckResourceAttrPair("linear_team_label.component_api", "parent_id", "linear_team_label.component_group", "id"),
					resource.TestCheckResourceAttr("linear_team_label.component_api", "retired", "false"),
				),
			},
			// Toggle retired = true and update description/color
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_workspace_label" "area_group" {
  name       = "Area"
  color      = "#bec2c8"
  is_group   = true
  group_type = "multiSelect"
}

resource "linear_workspace_label" "area_infra" {
  name        = "infra"
  color       = "#27ae60"
  description = "Updated infra label"
  parent_id   = linear_workspace_label.area_group.id
  retired     = true
}

resource "linear_team_label" "component_group" {
  team_id    = linear_team.eng.id
  name       = "Component"
  color      = "#5e6ad2"
  is_group   = true
  group_type = "singleSelect"
}

resource "linear_team_label" "component_api" {
  team_id   = linear_team.eng.id
  name      = "api"
  color     = "#eb5757"
  parent_id = linear_team_label.component_group.id
  retired   = true
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_workspace_label.area_infra", "color", "#27ae60"),
					resource.TestCheckResourceAttr("linear_workspace_label.area_infra", "retired", "true"),
					resource.TestCheckResourceAttr("linear_team_label.component_api", "retired", "true"),
				),
			},
			// Restore retired = false
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_workspace_label" "area_group" {
  name       = "Area"
  color      = "#bec2c8"
  is_group   = true
  group_type = "multiSelect"
}

resource "linear_workspace_label" "area_infra" {
  name        = "infra"
  color       = "#27ae60"
  description = "Updated infra label"
  parent_id   = linear_workspace_label.area_group.id
  retired     = false
}

resource "linear_team_label" "component_group" {
  team_id    = linear_team.eng.id
  name       = "Component"
  color      = "#5e6ad2"
  is_group   = true
  group_type = "singleSelect"
}

resource "linear_team_label" "component_api" {
  team_id   = linear_team.eng.id
  name      = "api"
  color     = "#eb5757"
  parent_id = linear_team_label.component_group.id
  retired   = false
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_workspace_label.area_infra", "retired", "false"),
					resource.TestCheckResourceAttr("linear_team_label.component_api", "retired", "false"),
				),
			},
			// Import workspace label by name
			{
				ResourceName:      "linear_workspace_label.area_infra",
				ImportState:       true,
				ImportStateId:     "infra",
				ImportStateVerify: true,
			},
			// Import team label by <team_key>:<name>
			{
				ResourceName:      "linear_team_label.component_api",
				ImportState:       true,
				ImportStateId:     "ENG:api",
				ImportStateVerify: true,
			},
		},
	})
}
