resource "linear_team_label" "component" {
  team_id    = linear_team.platform.id
  name       = "Component"
  color      = "#5e6ad2"
  is_group   = true
  group_type = "singleSelect"
}

resource "linear_team_label" "component_api" {
  team_id   = linear_team.platform.id
  name      = "api"
  color     = "#eb5757"
  parent_id = linear_team_label.component.id
}
