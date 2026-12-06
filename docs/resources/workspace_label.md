---
page_title: "linear_workspace_label Resource - linear"
description: |-
  Manages a Linear workspace-wide issue label or label group.
---

# linear_workspace_label (Resource)

Manages a workspace-level label or label group available across all teams in Linear.

## Example Usage

```hcl
resource "linear_workspace_label" "area" {
  name       = "Area"
  color      = "#bec2c8"
  is_group   = true
  group_type = "multiSelect"
}

resource "linear_workspace_label" "area_infra" {
  name      = "infrastructure"
  color     = "#26b5ce"
  parent_id = linear_workspace_label.area.id
}
```

## Import

Workspace labels can be imported by name or UUID:

```sh
tofu import linear_workspace_label.area_infra infrastructure
```
