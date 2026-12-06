resource "linear_workflow_state" "qa_review" {
  team_id     = linear_team.platform.id
  name        = "QA Review"
  type        = "started"
  color       = "#bb6bd9"
  description = "Ready for QA verification"
  position    = 50
}

# Adopt a default workflow state seeded by Linear when the team was created:
resource "linear_workflow_state" "triage" {
  team_id        = linear_team.platform.id
  name           = "Triage"
  type           = "triage"
  color          = "#eb5757"
  description    = "Incoming unverified requests"
  adopt_existing = true
}
