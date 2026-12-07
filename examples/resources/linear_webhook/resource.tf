resource "linear_webhook" "github_sync" {
  url            = "https://example.com/webhooks/linear"
  label          = "GitHub Sync"
  enabled        = true
  team_id        = linear_team.platform.id
  resource_types = ["Issue", "Comment", "IssueLabel"]
}
