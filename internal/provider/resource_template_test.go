package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccTemplateResource_FullLifecycle(t *testing.T) {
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

resource "linear_template" "bug_report" {
  name        = "Customer Report"
  type        = "issue"
  description = "Standard bug intake template"
  color       = "#eb5757"
  template_data = jsonencode({
    title       = "[Bug] "
    priority    = 2
    description = "## Steps to Reproduce\n1. "
  })
}

resource "linear_template" "team_pitch" {
  name    = "Project Pitch"
  type    = "document"
  team_id = linear_team.eng.id
  template_data = jsonencode({
    title   = "Pitch: "
    content = "# Problem\n\n# Solution\n"
  })
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_template.bug_report", "name", "Customer Report"),
					resource.TestCheckResourceAttr("linear_template.bug_report", "type", "issue"),
					resource.TestCheckResourceAttrPair("linear_template.team_pitch", "team_id", "linear_team.eng", "id"),
				),
			},
			// Update with differently ordered JSON keys still semantically compares cleanly
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_template" "bug_report" {
  name        = "Customer Bug Report"
  type        = "issue"
  description = "Updated description"
  color       = "#5e6ad2"
  sort_order  = 3.5
  template_data = jsonencode({
    priority    = 1
    title       = "[Bug] "
    description = "## Steps to Reproduce\n1. "
  })
}

resource "linear_template" "team_pitch" {
  name    = "Project Pitch"
  type    = "document"
  team_id = linear_team.eng.id
  template_data = jsonencode({
    content = "# Problem\n\n# Solution\n"
    title   = "Pitch: "
  })
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_template.bug_report", "name", "Customer Bug Report"),
					resource.TestCheckResourceAttr("linear_template.bug_report", "sort_order", "3.5"),
				),
			},
			{
				ResourceName:      "linear_template.bug_report",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "linear_template.team_pitch",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
