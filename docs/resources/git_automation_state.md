---
page_title: "linear_git_automation_state Resource - linear"
description: |-
  Manages a Linear Git automation rule mapping PR/branch events to workflow states.
---

# linear_git_automation_state (Resource)

Maps a Git PR/branch event (`draft`, `start`, `review`, `mergeable`, `merge`) to a Linear team workflow state.

## Import

Import by `<team_key>:<event>` or `<team_key>:<rule_uuid>`:

```sh
tofu import linear_git_automation_state.review "PLAT:review"
```
