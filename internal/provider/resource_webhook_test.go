package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccWebhookResource_FullLifecycle(t *testing.T) {
	_, provCfg := startFakeLinear(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Reject conflicting team_id + all_public_teams = true
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_webhook" "bad" {
  url              = "https://example.com/hook"
  team_id          = linear_team.eng.id
  all_public_teams = true
  resource_types   = ["Issue"]
}
`,
				ExpectError: regexp.MustCompile(`all_public_teams cannot be true when team_id is specified`),
			},
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_webhook" "team_sync" {
  url            = "https://example.com/linear/team"
  label          = "GitHub Sync"
  enabled        = true
  team_id        = linear_team.eng.id
  resource_types = ["Issue", "Comment", "IssueLabel"]
}

resource "linear_webhook" "workspace_n8n" {
  url              = "https://example.com/linear/n8n"
  label            = "n8n"
  enabled          = false
  all_public_teams = true
  resource_types   = ["Issue", "Comment", "ProjectUpdate", "Document"]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_webhook.team_sync", "label", "GitHub Sync"),
					resource.TestCheckResourceAttr("linear_webhook.team_sync", "enabled", "true"),
					resource.TestCheckResourceAttr("linear_webhook.team_sync", "resource_types.#", "3"),
					resource.TestCheckResourceAttrSet("linear_webhook.team_sync", "secret"),
					resource.TestCheckResourceAttr("linear_webhook.workspace_n8n", "all_public_teams", "true"),
					resource.TestCheckResourceAttr("linear_webhook.workspace_n8n", "enabled", "false"),
				),
			},
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_webhook" "team_sync" {
  url            = "https://example.com/linear/team-v2"
  label          = "GitHub Sync v2"
  enabled        = false
  team_id        = linear_team.eng.id
  resource_types = ["Issue", "Project"]
}

resource "linear_webhook" "workspace_n8n" {
  url              = "https://example.com/linear/n8n"
  label            = "n8n"
  enabled          = true
  all_public_teams = true
  resource_types   = ["Issue", "Comment", "ProjectUpdate", "Document"]
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_webhook.team_sync", "url", "https://example.com/linear/team-v2"),
					resource.TestCheckResourceAttr("linear_webhook.team_sync", "enabled", "false"),
					resource.TestCheckResourceAttr("linear_webhook.team_sync", "resource_types.#", "2"),
					resource.TestCheckResourceAttr("linear_webhook.workspace_n8n", "enabled", "true"),
				),
			},
			{
				ResourceName:      "linear_webhook.team_sync",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "linear_webhook.workspace_n8n",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
