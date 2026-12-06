resource "linear_team" "platform" {
  name                             = "Platform Engineering"
  key                              = "PLAT"
  description                      = "Core infrastructure and developer platform"
  timezone                         = "Asia/Taipei"
  private                          = true
  cycles_enabled                   = true
  cycle_duration                   = 2
  cycle_cooldown_time              = 0
  cycle_start_day                  = 1
  triage_enabled                   = true
  require_priority_to_leave_triage = true
  issue_estimation_type            = "fibonacci"
  issue_estimation_allow_zero      = true
  auto_archive_period              = 6
  auto_close_child_issues          = true
  ai_discussion_summaries_enabled  = true

  security_settings = {
    label_management    = "owner"
    template_management = "owner"
    team_management     = "owner"
  }
}

resource "linear_team" "storage" {
  name                      = "Platform Storage"
  key                       = "STOR"
  parent_id                 = linear_team.platform.id
  inherit_workflow_statuses = true
  inherit_issue_estimation  = true
}
