data "linear_workflow_states" "started" {
  team_id = data.linear_team.eng.id
  type    = "started"
}
