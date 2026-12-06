---
page_title: "linear_team_label Resource - linear"
description: |-
  Manages a Linear team-scoped issue label or label group.
---

# linear_team_label (Resource)

Manages an issue label or label group scoped to a single Linear team.

## Example Usage

```hcl
resource "linear_team_label" "component_api" {
  team_id = linear_team.platform.id
  name    = "api"
  color   = "#eb5757"
}
```

## Import

Team labels can be imported by `<team_key>:<label_name>` or UUID:

```sh
tofu import linear_team_label.component_api "PLAT:api"
```
