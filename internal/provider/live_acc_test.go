package provider

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccLiveBusinessWorkspace runs against a real Linear Business/Enterprise workspace when
// LINEAR_LIVE_ACC=1 and LINEAR_API_KEY are set. Every created test resource is destroyed on cleanup.
func TestAccLiveBusinessWorkspace(t *testing.T) {
	if os.Getenv("LINEAR_LIVE_ACC") != "1" {
		t.Skip("Set LINEAR_LIVE_ACC=1 and LINEAR_API_KEY to run live Linear workspace acceptance tests")
	}
	if os.Getenv("LINEAR_API_KEY") == "" {
		t.Fatal("LINEAR_API_KEY must be set when LINEAR_LIVE_ACC=1")
	}

	suffix := time.Now().UTC().Format("150405")
	teamKey := fmt.Sprintf("TF%s", suffix[len(suffix)-4:])

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
provider "linear" {}

data "linear_organization" "current" {}

resource "linear_team" "acc" {
  name                              = "TF Acc %[1]s"
  key                               = %[2]q
  private                           = true
  cycles_enabled                    = true
  triage_enabled                    = true
  auto_close_child_issues           = true
  ai_discussion_summaries_enabled   = true
  security_settings = {
    label_management = "owner"
  }
}

resource "linear_workflow_state" "acc_qa" {
  team_id = linear_team.acc.id
  name    = "TF QA %[1]s"
  type    = "started"
  color   = "#bb6bd9"
}

resource "linear_team_label" "acc_label" {
  team_id = linear_team.acc.id
  name    = "tf-acc-%[1]s"
  color   = "#5e6ad2"
}
`, suffix, teamKey),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.linear_organization.current", "id"),
					resource.TestCheckResourceAttr("linear_team.acc", "private", "true"),
					resource.TestCheckResourceAttr("linear_team.acc", "security_settings.label_management", "owner"),
					resource.TestCheckResourceAttr("linear_workflow_state.acc_qa", "type", "started"),
					resource.TestCheckResourceAttr("linear_team_label.acc_label", "name", fmt.Sprintf("tf-acc-%s", suffix)),
				),
			},
		},
	})
}
