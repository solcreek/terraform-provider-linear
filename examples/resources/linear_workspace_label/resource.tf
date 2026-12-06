resource "linear_workspace_label" "area" {
  name       = "Area"
  color      = "#bec2c8"
  is_group   = true
  group_type = "multiSelect"
}

resource "linear_workspace_label" "area_infra" {
  name        = "infrastructure"
  color       = "#26b5ce"
  description = "Infrastructure and platform engineering"
  parent_id   = linear_workspace_label.area.id
}
