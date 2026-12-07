resource "linear_git_automation_state" "review" {
  team_id  = linear_team.platform.id
  event    = "review"
  state_id = linear_workflow_state.qa_review.id
}
