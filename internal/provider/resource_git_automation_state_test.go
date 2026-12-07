package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccGitAutomationStateResource_FullLifecycle(t *testing.T) {
	_, provCfg := startFakeLinear(t)
	var ruleID string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_workflow_state" "review" {
  team_id = linear_team.eng.id
  name    = "In Review"
  type    = "started"
  color   = "#0f783c"
}

resource "linear_git_automation_state" "pr_review" {
  team_id  = linear_team.eng.id
  event    = "review"
  state_id = linear_workflow_state.review.id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_git_automation_state.pr_review", "event", "review"),
					resource.TestCheckResourceAttrPair("linear_git_automation_state.pr_review", "state_id", "linear_workflow_state.review", "id"),
					func(s *terraform.State) error {
						rs := s.RootModule().Resources["linear_git_automation_state.pr_review"]
						if rs == nil {
							return fmt.Errorf("resource not found")
						}
						ruleID = rs.Primary.ID
						return nil
					},
				),
			},
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_workflow_state" "review" {
  team_id = linear_team.eng.id
  name    = "In Review"
  type    = "started"
  color   = "#0f783c"
}

resource "linear_workflow_state" "qa" {
  team_id = linear_team.eng.id
  name    = "QA"
  type    = "started"
  color   = "#cccccc"
}

resource "linear_git_automation_state" "pr_review" {
  team_id  = linear_team.eng.id
  event    = "mergeable"
  state_id = linear_workflow_state.qa.id
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_git_automation_state.pr_review", "event", "mergeable"),
					resource.TestCheckResourceAttrPair("linear_git_automation_state.pr_review", "state_id", "linear_workflow_state.qa", "id"),
				),
			},
			// Import by <team_key>:<event>
			{
				ResourceName:      "linear_git_automation_state.pr_review",
				ImportState:       true,
				ImportStateId:     "ENG:mergeable",
				ImportStateVerify: true,
			},
			// Import by <team_key>:<uuid>
			{
				ResourceName: "linear_git_automation_state.pr_review",
				ImportState:  true,
				ImportStateIdFunc: func(_ *terraform.State) (string, error) {
					return "ENG:" + ruleID, nil
				},
				ImportStateVerify: true,
			},
		},
	})
}
