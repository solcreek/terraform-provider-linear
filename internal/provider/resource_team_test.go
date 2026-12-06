package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccTeamResource_FullLifecycle(t *testing.T) {
	srv, provCfg := startFakeLinear(t)
	var subteamID string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: provCfg + `
resource "linear_team" "platform" {
  name                              = "Platform Engineering"
  key                               = "PLAT"
  description                       = "Core platform infrastructure"
  timezone                          = "Asia/Taipei"
  private                           = true
  cycles_enabled                    = true
  cycle_duration                    = 2
  cycle_cooldown_time               = 1
  cycle_start_day                   = 1
  triage_enabled                    = true
  require_priority_to_leave_triage  = true
  issue_estimation_type             = "fibonacci"
  issue_estimation_allow_zero       = true
  issue_estimation_extended         = false
  auto_archive_period               = 6
  auto_close_child_issues           = true
  auto_close_parent_issues          = false
  ai_discussion_summaries_enabled   = true
  ai_thread_summaries_enabled       = false

  security_settings = {
    label_management    = "owner"
    template_management = "owner"
    team_management     = "owner"
  }
}

resource "linear_team" "subteam" {
  name                      = "Platform Storage"
  key                       = "STOR"
  parent_id                 = linear_team.platform.id
  inherit_workflow_statuses = true
  inherit_issue_estimation  = true
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_team.platform", "name", "Platform Engineering"),
					resource.TestCheckResourceAttr("linear_team.platform", "key", "PLAT"),
					resource.TestCheckResourceAttr("linear_team.platform", "private", "true"),
					resource.TestCheckResourceAttr("linear_team.platform", "visibility", "private"),
					resource.TestCheckResourceAttr("linear_team.platform", "cycles_enabled", "true"),
					resource.TestCheckResourceAttr("linear_team.platform", "cycle_duration", "2"),
					resource.TestCheckResourceAttr("linear_team.platform", "triage_enabled", "true"),
					resource.TestCheckResourceAttr("linear_team.platform", "auto_close_child_issues", "true"),
					resource.TestCheckResourceAttr("linear_team.platform", "ai_thread_summaries_enabled", "false"),
					resource.TestCheckResourceAttr("linear_team.platform", "security_settings.label_management", "owner"),
					resource.TestCheckResourceAttr("linear_team.platform", "security_settings.template_management", "owner"),
					resource.TestCheckResourceAttrPair("linear_team.subteam", "parent_id", "linear_team.platform", "id"),
					resource.TestCheckResourceAttr("linear_team.subteam", "inherit_workflow_statuses", "true"),
					func(s *terraform.State) error {
						rs := s.RootModule().Resources["linear_team.subteam"]
						if rs == nil {
							return fmt.Errorf("subteam not found in state")
						}
						subteamID = rs.Primary.ID
						return nil
					},
				),
			},
			// Update attributes in place
			{
				Config: provCfg + `
resource "linear_team" "platform" {
  name                              = "Platform Core"
  key                               = "PLAT"
  description                       = "Updated platform team"
  timezone                          = "Asia/Taipei"
  private                           = false
  cycles_enabled                    = true
  cycle_duration                    = 3
  cycle_cooldown_time               = 1
  cycle_start_day                   = 1
  triage_enabled                    = true
  require_priority_to_leave_triage  = false
  issue_estimation_type             = "linear"
  issue_estimation_allow_zero       = true
  issue_estimation_extended         = false
  auto_archive_period               = 6
  auto_close_child_issues           = false
  auto_close_parent_issues          = true
  ai_discussion_summaries_enabled   = true
  ai_thread_summaries_enabled       = true

  security_settings = {
    label_management    = "member"
    template_management = "owner"
    team_management     = "owner"
  }
}

resource "linear_team" "subteam" {
  name                      = "Platform Storage"
  key                       = "STOR"
  parent_id                 = linear_team.platform.id
  inherit_workflow_statuses = true
  inherit_issue_estimation  = true
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("linear_team.platform", "name", "Platform Core"),
					resource.TestCheckResourceAttr("linear_team.platform", "private", "false"),
					resource.TestCheckResourceAttr("linear_team.platform", "visibility", "public"),
					resource.TestCheckResourceAttr("linear_team.platform", "cycle_duration", "3"),
					resource.TestCheckResourceAttr("linear_team.platform", "auto_close_parent_issues", "true"),
					resource.TestCheckResourceAttr("linear_team.platform", "security_settings.label_management", "member"),
				),
			},
			// Import by UUID
			{
				ResourceName:            "linear_team.platform",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"copy_settings_from_team_id"},
			},
			// Import by team key
			{
				ResourceName:            "linear_team.platform",
				ImportState:             true,
				ImportStateId:           "PLAT",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"copy_settings_from_team_id"},
			},
			// External archival removes resource cleanly on next plan (non-empty plan recreating subteam)
			{
				PreConfig: func() {
					srv.ArchiveTeamExternal(subteamID)
				},
				Config: provCfg + `
resource "linear_team" "platform" {
  name = "Platform Core"
  key  = "PLAT"
}
`,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectNonEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestAccTeamResource_ExternalArchiveDriftRecreate(t *testing.T) {
	srv, provCfg := startFakeLinear(t)
	var capturedID string

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: provCfg + `
resource "linear_team" "ephemeral" {
  name = "Ephemeral"
  key  = "EPH"
}
`,
				Check: func(s *terraform.State) error {
					rs := s.RootModule().Resources["linear_team.ephemeral"]
					if rs == nil {
						return fmt.Errorf("resource not found in state")
					}
					capturedID = rs.Primary.ID
					return nil
				},
			},
			{
				PreConfig: func() {
					srv.ArchiveTeamExternal(capturedID)
				},
				Config: provCfg + `
resource "linear_team" "ephemeral" {
  name = "Ephemeral"
  key  = "EPH"
}
`,
				Check: func(s *terraform.State) error {
					rs := s.RootModule().Resources["linear_team.ephemeral"]
					if rs == nil {
						return fmt.Errorf("resource not recreated")
					}
					if rs.Primary.ID == capturedID {
						return fmt.Errorf("expected new team ID after external archive, still got %s", capturedID)
					}
					return nil
				},
			},
		},
	})
}
