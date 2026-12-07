package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccProjectStatusResource_FullLifecycle(t *testing.T) {
	_, provCfg := startFakeLinear(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: provCfg + `
resource "linear_project_status" "discovery" {
  name        = "Discovery"
  type        = "planned"
  color       = "#5E6AD2"
  description = "Initial research and scoping"
  indefinite  = false
  position    = 1.5
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_project_status.discovery", "name", "Discovery"),
					resource.TestCheckResourceAttr("linear_project_status.discovery", "type", "planned"),
					resource.TestCheckResourceAttr("linear_project_status.discovery", "position", "1.5"),
				),
			},
			{
				Config: provCfg + `
resource "linear_project_status" "discovery" {
  name        = "Discovery & Scoping"
  type        = "planned"
  color       = "#26b5ce"
  description = "Updated description"
  indefinite  = true
  position    = 2.25
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_project_status.discovery", "name", "Discovery & Scoping"),
					resource.TestCheckResourceAttr("linear_project_status.discovery", "indefinite", "true"),
					resource.TestCheckResourceAttr("linear_project_status.discovery", "position", "2.25"),
				),
			},
			{
				ResourceName:      "linear_project_status.discovery",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "linear_project_status.discovery",
				ImportState:       true,
				ImportStateId:     "Discovery & Scoping",
				ImportStateVerify: true,
			},
		},
	})
}
