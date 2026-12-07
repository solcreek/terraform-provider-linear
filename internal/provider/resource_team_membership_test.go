package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccTeamMembershipResource_FullLifecycle(t *testing.T) {
	_, provCfg := startFakeLinear(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: provCfg + `
data "linear_user" "bob" {
  email = "bob@solcreek.dev"
}

resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_team_membership" "bob" {
  team_id = linear_team.eng.id
  user_id = data.linear_user.bob.id
  owner   = false
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_team_membership.bob", "owner", "false"),
					resource.TestCheckResourceAttrPair("linear_team_membership.bob", "user_id", "data.linear_user.bob", "id"),
				),
			},
			{
				Config: provCfg + `
data "linear_user" "bob" {
  email = "bob@solcreek.dev"
}

resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_team_membership" "bob" {
  team_id    = linear_team.eng.id
  user_id    = data.linear_user.bob.id
  owner      = true
  sort_order = 12.5
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_team_membership.bob", "owner", "true"),
					resource.TestCheckResourceAttr("linear_team_membership.bob", "sort_order", "12.5"),
				),
			},
			// Import by UUID
			{
				ResourceName:      "linear_team_membership.bob",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Import by <team_key>:<email>
			{
				ResourceName:      "linear_team_membership.bob",
				ImportState:       true,
				ImportStateId:     "ENG:bob@solcreek.dev",
				ImportStateVerify: true,
			},
		},
	})
}
