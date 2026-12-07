package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccWorkspaceSettingsResource_FullLifecycle(t *testing.T) {
	_, provCfg := startFakeLinear(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: provCfg + `
resource "linear_workspace_settings" "this" {
  name                                  = "Solcreek Workspace"
  git_branch_format                     = "feat/{issueIdentifier}-{issueTitle}"
  git_linkback_messages_enabled         = true
  git_public_linkback_messages_enabled  = false
  customers_enabled                     = true
  ai_discussion_summaries_enabled       = true
  ai_thread_summaries_enabled           = true
  working_days                          = [1, 2, 3, 4, 5]
  project_update_reminders_day          = "Friday"
  project_update_reminders_hour         = 14
  slack_project_channel_prefix          = "prj-"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_workspace_settings.this", "name", "Solcreek Workspace"),
					resource.TestCheckResourceAttr("linear_workspace_settings.this", "url_key", "solcreek"),
					resource.TestCheckResourceAttr("linear_workspace_settings.this", "git_branch_format", "feat/{issueIdentifier}-{issueTitle}"),
					resource.TestCheckResourceAttr("linear_workspace_settings.this", "working_days.#", "5"),
					resource.TestCheckResourceAttr("linear_workspace_settings.this", "project_update_reminders_day", "Friday"),
					resource.TestCheckResourceAttr("linear_workspace_settings.this", "slack_project_channel_prefix", "prj-"),
				),
			},
			{
				Config: provCfg + `
resource "linear_workspace_settings" "this" {
  name                                  = "Solcreek Workspace"
  git_branch_format                     = "feature/{issueIdentifier}-{issueTitle}"
  git_linkback_messages_enabled         = true
  git_public_linkback_messages_enabled  = true
  customers_enabled                     = true
  ai_discussion_summaries_enabled       = false
  ai_thread_summaries_enabled           = true
  working_days                          = [1, 2, 3, 4]
  project_update_reminders_day          = "Monday"
  project_update_reminders_hour         = 10
  slack_project_channel_prefix          = "p-"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_workspace_settings.this", "git_public_linkback_messages_enabled", "true"),
					resource.TestCheckResourceAttr("linear_workspace_settings.this", "ai_discussion_summaries_enabled", "false"),
					resource.TestCheckResourceAttr("linear_workspace_settings.this", "working_days.#", "4"),
					resource.TestCheckResourceAttr("linear_workspace_settings.this", "project_update_reminders_day", "Monday"),
					resource.TestCheckResourceAttr("linear_workspace_settings.this", "project_update_reminders_hour", "10"),
				),
			},
			{
				ResourceName:      "linear_workspace_settings.this",
				ImportState:       true,
				ImportStateId:     "default",
				ImportStateVerify: true,
			},
			{
				ResourceName:      "linear_workspace_settings.this",
				ImportState:       true,
				ImportStateId:     "solcreek",
				ImportStateVerify: true,
			},
		},
	})
}
