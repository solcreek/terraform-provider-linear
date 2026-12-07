resource "linear_custom_view" "daily_new_issues" {
  name        = "Daily New Issues"
  description = "Issues filed in the past 24 hours"
  shared      = true
  filter_data = jsonencode({
    and = [
      { createdAt = { gte = "-P1D" } }
    ]
  })
}
