package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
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

func TestAccTemplateResource_RecurringIssue(t *testing.T) {
	srv, provCfg := startFakeLinear(t)
	var tplID string

	initialCfg := provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_template" "recurring" {
  name    = "Monthly Payout Verification"
  type    = "recurringIssue"
  team_id = linear_team.eng.id
  template_data = jsonencode({
    title    = "Verify global payouts"
    priority = 2
    teamId   = linear_team.eng.id
    schedule = {
      interval = 1
      type     = "months"
      startAt  = "2025-07-07"
    }
  })
}
`

	updatedCfg := provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_template" "recurring" {
  name    = "Monthly Payout Verification"
  type    = "recurringIssue"
  team_id = linear_team.eng.id
  template_data = jsonencode({
    title    = "Verify global payouts (updated)"
    priority = 1
    teamId   = linear_team.eng.id
    schedule = {
      interval = 1
      type     = "months"
      startAt  = "2025-07-07"
    }
  })
}
`

	staleCursorCfg := provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_template" "recurring" {
  name    = "Monthly Payout Verification"
  type    = "recurringIssue"
  team_id = linear_team.eng.id
  template_data = jsonencode({
    title    = "Verify global payouts (stale cursor)"
    priority = 1
    teamId   = linear_team.eng.id
    schedule = {
      interval       = 1
      type           = "months"
      startAt        = "2025-07-07"
      lastRecurredAt = "2025-07-07"
    }
  })
}
`

	nullCursorCfg := provCfg + `
resource "linear_team" "eng" {
  name = "Engineering"
  key  = "ENG"
}

resource "linear_template" "recurring" {
  name    = "Monthly Payout Verification"
  type    = "recurringIssue"
  team_id = linear_team.eng.id
  template_data = jsonencode({
    title    = "Verify global payouts (null cursor)"
    priority = 1
    teamId   = linear_team.eng.id
    schedule = {
      interval       = 1
      type           = "months"
      startAt        = "2025-07-07"
      lastRecurredAt = null
    }
  })
}
`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: initialCfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_template.recurring", "type", "recurringIssue"),
					func(s *terraform.State) error {
						rs, ok := s.RootModule().Resources["linear_template.recurring"]
						if !ok {
							return fmt.Errorf("linear_template.recurring not found in state")
						}
						tplID = rs.Primary.ID
						return nil
					},
				),
			},
			// Simulate Linear advancing schedule.lastRecurredAt; plan must remain zero-diff
			{
				PreConfig: func() {
					if err := srv.SetTemplateLastRecurredAtExternal(tplID, "2026-12-07"); err != nil {
						t.Fatal(err)
					}
				},
				Config:   initialCfg,
				PlanOnly: true,
			},
			// Updating template_data without specifying lastRecurredAt must preserve server watermark
			{
				Config: updatedCfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_template.recurring", "type", "recurringIssue"),
					func(_ *terraform.State) error {
						td, err := srv.GetTemplateDataMap(tplID)
						if err != nil {
							return err
						}
						if td["title"] != "Verify global payouts (updated)" {
							return fmt.Errorf("expected updated title, got %v", td["title"])
						}
						sched, ok := td["schedule"].(map[string]any)
						if !ok {
							return fmt.Errorf("expected schedule map in templateData, got %T", td["schedule"])
						}
						if sched["lastRecurredAt"] != "2026-12-07" {
							return fmt.Errorf("expected preserved lastRecurredAt %q, got %v", "2026-12-07", sched["lastRecurredAt"])
						}
						return nil
					},
				),
			},
			// Import ignores schedule.lastRecurredAt cleanly
			{
				ResourceName:      "linear_template.recurring",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Updating template_data with an explicit stale lastRecurredAt must still preserve server watermark
			{
				Config: staleCursorCfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_template.recurring", "type", "recurringIssue"),
					func(_ *terraform.State) error {
						td, err := srv.GetTemplateDataMap(tplID)
						if err != nil {
							return err
						}
						if td["title"] != "Verify global payouts (stale cursor)" {
							return fmt.Errorf("expected updated title, got %v", td["title"])
						}
						sched, ok := td["schedule"].(map[string]any)
						if !ok {
							return fmt.Errorf("expected schedule map in templateData, got %T", td["schedule"])
						}
						if sched["lastRecurredAt"] != "2026-12-07" {
							return fmt.Errorf("expected preserved lastRecurredAt %q, got %v", "2026-12-07", sched["lastRecurredAt"])
						}
						return nil
					},
				),
			},
			// Updating template_data with an explicit null lastRecurredAt must still preserve advanced server watermark
			{
				PreConfig: func() {
					if err := srv.SetTemplateLastRecurredAtExternal(tplID, "2027-01-07"); err != nil {
						t.Fatal(err)
					}
				},
				Config: nullCursorCfg,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_template.recurring", "type", "recurringIssue"),
					func(_ *terraform.State) error {
						td, err := srv.GetTemplateDataMap(tplID)
						if err != nil {
							return err
						}
						if td["title"] != "Verify global payouts (null cursor)" {
							return fmt.Errorf("expected updated title, got %v", td["title"])
						}
						sched, ok := td["schedule"].(map[string]any)
						if !ok {
							return fmt.Errorf("expected schedule map in templateData, got %T", td["schedule"])
						}
						if sched["lastRecurredAt"] != "2027-01-07" {
							return fmt.Errorf("expected preserved lastRecurredAt %q, got %v", "2027-01-07", sched["lastRecurredAt"])
						}
						return nil
					},
				),
			},
		},
	})
}
