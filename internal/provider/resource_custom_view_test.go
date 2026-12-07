package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccCustomViewResource_FullLifecycle(t *testing.T) {
	_, provCfg := startFakeLinear(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_custom_view" "daily_new" {
  name        = "Daily New Issues"
  description = "Issues created in the last 24h"
  color       = "#5e6ad2"
  shared      = true
  team_id     = linear_team.eng.id
  filter_data = jsonencode({
    and = [
      { createdAt = { gte = "-P1D" } }
    ]
  })
}

resource "linear_custom_view" "active_projects" {
  name   = "Active Projects"
  shared = true
  project_filter_data = jsonencode({
    status = {
      type = { in = ["started"] }
    }
  })
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_custom_view.daily_new", "name", "Daily New Issues"),
					resource.TestCheckResourceAttr("linear_custom_view.daily_new", "model_name", "Issue"),
					resource.TestCheckResourceAttr("linear_custom_view.daily_new", "shared", "true"),
					resource.TestCheckResourceAttr("linear_custom_view.active_projects", "model_name", "Project"),
					resource.TestCheckResourceAttr("linear_custom_view.active_projects", "filter_data", "{}"),
				),
			},
			// Update view attributes and filter JSON
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_custom_view" "daily_new" {
  name        = "Recent Issues"
  description = "Issues created in the last 7d"
  color       = "#26b5ce"
  shared      = false
  team_id     = linear_team.eng.id
  filter_data = jsonencode({
    and = [
      { createdAt = { gte = "-P7D" } }
    ]
  })
}

resource "linear_custom_view" "active_projects" {
  name        = "Active Projects"
  shared      = true
  filter_data = jsonencode({})
  project_filter_data = jsonencode({
    status = {
      type = { in = ["planned", "started"] }
    }
  })
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_custom_view.daily_new", "name", "Recent Issues"),
					resource.TestCheckResourceAttr("linear_custom_view.daily_new", "shared", "false"),
					resource.TestCheckResourceAttr("linear_custom_view.daily_new", "color", "#26b5ce"),
				),
			},
			{
				ResourceName:      "linear_custom_view.daily_new",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "linear_custom_view.active_projects",
				ImportState:       true,
				ImportStateId:     "Active Projects",
				ImportStateVerify: true,
			},
		},
	})
}
