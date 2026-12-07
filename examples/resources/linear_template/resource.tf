resource "linear_template" "customer_report" {
  name        = "Customer Report"
  type        = "issue"
  description = "Intake template for customer-reported bugs"
  template_data = jsonencode({
    title       = "[Customer] "
    priority    = 2
    description = "## Impact\n\n## Steps to Reproduce\n"
  })
}
