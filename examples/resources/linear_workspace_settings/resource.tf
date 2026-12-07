resource "linear_workspace_settings" "this" {
  git_branch_format             = "feature/{issueIdentifier}-{issueTitle}"
  git_linkback_messages_enabled = true
  customers_enabled             = true
  working_days                  = [1, 2, 3, 4, 5]
  project_update_reminders_day  = "Friday"
  project_update_reminders_hour = 14
}
