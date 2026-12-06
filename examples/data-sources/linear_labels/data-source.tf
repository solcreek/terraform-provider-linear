data "linear_labels" "workspace" {
  workspace_only = true
}

data "linear_labels" "eng" {
  team_id = data.linear_team.eng.id
}
