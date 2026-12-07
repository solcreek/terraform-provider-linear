package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDataSources_All(t *testing.T) {
	_, provCfg := startFakeLinear(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: provCfg + `
data "linear_organization" "current" {}

resource "linear_team" "eng" {
  name           = "Engineering"
  key            = "ENG"
  triage_enabled = true
}

resource "linear_workspace_label" "ws_bug" {
  name  = "bug"
  color = "#eb5757"
}

resource "linear_team_label" "team_backend" {
  team_id = linear_team.eng.id
  name    = "backend"
  color   = "#5e6ad2"
}

data "linear_team" "by_key" {
  key        = linear_team.eng.key
  depends_on = [linear_team.eng]
}

data "linear_workflow_states" "started" {
  team_id = linear_team.eng.id
  type    = "started"
}

data "linear_labels" "team" {
  team_id    = linear_team.eng.id
  depends_on = [linear_team_label.team_backend]
}

data "linear_labels" "workspace" {
  workspace_only = true
  depends_on     = [linear_workspace_label.ws_bug]
}

data "linear_teams" "all" {
  depends_on = [linear_team.eng]
}

data "linear_user" "alice" {
  email = "alice@solcreek.dev"
}

data "linear_users" "members_only" {
  include_guests = false
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.linear_organization.current", "url_key", "solcreek"),
					resource.TestCheckResourceAttr("data.linear_organization.current", "saml_enabled", "true"),
					resource.TestCheckResourceAttrPair("data.linear_team.by_key", "id", "linear_team.eng", "id"),
					resource.TestCheckResourceAttr("data.linear_teams.all", "teams.#", "2"),
					resource.TestCheckResourceAttr("data.linear_user.alice", "name", "Alice Admin"),
					resource.TestCheckResourceAttr("data.linear_user.alice", "admin", "true"),
					resource.TestCheckResourceAttr("data.linear_users.members_only", "users.#", "2"),
					resource.TestCheckResourceAttr("data.linear_workflow_states.started", "states.#", "1"),
					resource.TestCheckResourceAttr("data.linear_workflow_states.started", "states.0.name", "In Progress"),
					resource.TestCheckResourceAttr("data.linear_labels.team", "labels.#", "1"),
					resource.TestCheckResourceAttr("data.linear_labels.team", "labels.0.name", "backend"),
					resource.TestCheckResourceAttr("data.linear_labels.workspace", "labels.#", "1"),
					resource.TestCheckResourceAttr("data.linear_labels.workspace", "labels.0.name", "bug"),
				),
			},
		},
	})
}
