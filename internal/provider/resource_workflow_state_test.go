package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccWorkflowStateResource_CreateAdoptImport(t *testing.T) {
	_, provCfg := startFakeLinear(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Reject direct triage creation without adopt_existing = true
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name           = "Engineering"
  key            = "ENG"
  triage_enabled = true
}

resource "linear_workflow_state" "bad_triage" {
  team_id = linear_team.eng.id
  name    = "Triage"
  type    = "triage"
  color   = "#f2994a"
}
`,
				ExpectError: regexp.MustCompile(`Cannot create workflow state of type triage`),
			},
			// Reject direct duplicate creation without adopt_existing = true
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_workflow_state" "bad_duplicate" {
  team_id = linear_team.eng.id
  name    = "Duplicate"
  type    = "duplicate"
  color   = "#95a2b3"
}
`,
				ExpectError: regexp.MustCompile(`Cannot create workflow state of type duplicate`),
			},
			// Create custom state + adopt default In Progress, Triage & Duplicate states
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name           = "Engineering"
  key            = "ENG"
  triage_enabled = true
}

resource "linear_workflow_state" "qa_review" {
  team_id     = linear_team.eng.id
  name        = "QA Review"
  type        = "started"
  color       = "#bb6bd9"
  description = "Ready for QA verification"
  position    = 50
}

resource "linear_workflow_state" "in_progress" {
  team_id        = linear_team.eng.id
  name           = "In Progress"
  type           = "started"
  color          = "#f2c94c"
  description    = "Adopted default started state"
  adopt_existing = true
}

resource "linear_workflow_state" "triage" {
  team_id        = linear_team.eng.id
  name           = "Triage"
  type           = "triage"
  color          = "#eb5757"
  description    = "Adopted default triage state"
  adopt_existing = true
}

resource "linear_workflow_state" "duplicate" {
  team_id        = linear_team.eng.id
  name           = "Duplicate"
  type           = "duplicate"
  color          = "#6b7280"
  description    = "Adopted default duplicate state"
  adopt_existing = true
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_workflow_state.qa_review", "name", "QA Review"),
					resource.TestCheckResourceAttr("linear_workflow_state.qa_review", "type", "started"),
					resource.TestCheckResourceAttr("linear_workflow_state.qa_review", "color", "#bb6bd9"),
					resource.TestCheckResourceAttr("linear_workflow_state.qa_review", "description", "Ready for QA verification"),
					resource.TestCheckResourceAttr("linear_workflow_state.in_progress", "adopt_existing", "true"),
					resource.TestCheckResourceAttr("linear_workflow_state.in_progress", "description", "Adopted default started state"),
					resource.TestCheckResourceAttr("linear_workflow_state.triage", "type", "triage"),
					resource.TestCheckResourceAttr("linear_workflow_state.triage", "color", "#eb5757"),
					resource.TestCheckResourceAttr("linear_workflow_state.duplicate", "type", "duplicate"),
					resource.TestCheckResourceAttr("linear_workflow_state.duplicate", "color", "#6b7280"),
					resource.TestCheckResourceAttr("linear_workflow_state.duplicate", "description", "Adopted default duplicate state"),
				),
			},
			// Update custom state
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name           = "Engineering"
  key            = "ENG"
  triage_enabled = true
}

resource "linear_workflow_state" "qa_review" {
  team_id     = linear_team.eng.id
  name        = "Verification"
  type        = "started"
  color       = "#27ae60"
  description = "Updated description"
  position    = 75
}

resource "linear_workflow_state" "in_progress" {
  team_id        = linear_team.eng.id
  name           = "In Progress"
  type           = "started"
  color          = "#f2c94c"
  description    = "Adopted default started state"
  adopt_existing = true
}

resource "linear_workflow_state" "triage" {
  team_id        = linear_team.eng.id
  name           = "Triage"
  type           = "triage"
  color          = "#eb5757"
  description    = "Adopted default triage state"
  adopt_existing = true
}

resource "linear_workflow_state" "duplicate" {
  team_id        = linear_team.eng.id
  name           = "Duplicate"
  type           = "duplicate"
  color          = "#6b7280"
  description    = "Adopted default duplicate state"
  adopt_existing = true
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_workflow_state.qa_review", "name", "Verification"),
					resource.TestCheckResourceAttr("linear_workflow_state.qa_review", "color", "#27ae60"),
				),
			},
			// Import by UUID
			{
				ResourceName:      "linear_workflow_state.qa_review",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Import by <team_key>:<state_name>
			{
				ResourceName:      "linear_workflow_state.qa_review",
				ImportState:       true,
				ImportStateId:     "ENG:Verification",
				ImportStateVerify: true,
			},
			// Import built-in Duplicate state by <team_key>:Duplicate
			{
				ResourceName:            "linear_workflow_state.duplicate",
				ImportState:             true,
				ImportStateId:           "ENG:Duplicate",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"adopt_existing"},
			},
			// Regression: fractional position (e.g. Linear midpoint 1922.44) has zero-diff plan and clean import
			{
				Config: provCfg + `
resource "linear_team" "eng" {
  name           = "Engineering"
  key            = "ENG"
  triage_enabled = true
}

resource "linear_workflow_state" "qa_review" {
  team_id     = linear_team.eng.id
  name        = "Verification"
  type        = "started"
  color       = "#27ae60"
  description = "Updated description"
  position    = 1922.44
}

resource "linear_workflow_state" "in_progress" {
  team_id        = linear_team.eng.id
  name           = "In Progress"
  type           = "started"
  color          = "#f2c94c"
  description    = "Adopted default started state"
  adopt_existing = true
}

resource "linear_workflow_state" "triage" {
  team_id        = linear_team.eng.id
  name           = "Triage"
  type           = "triage"
  color          = "#eb5757"
  description    = "Adopted default triage state"
  adopt_existing = true
}

resource "linear_workflow_state" "duplicate" {
  team_id        = linear_team.eng.id
  name           = "Duplicate"
  type           = "duplicate"
  color          = "#6b7280"
  description    = "Adopted default duplicate state"
  adopt_existing = true
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_workflow_state.qa_review", "position", "1922.44"),
				),
			},
			{
				ResourceName:      "linear_workflow_state.qa_review",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
