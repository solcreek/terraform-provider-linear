---
page_title: "linear_project_status Resource - linear"
description: |-
  Manages a Linear project status.
---

# linear_project_status (Resource)

Manages a workspace or team project status (`backlog`, `planned`, `started`, `paused`, `completed`, `canceled`).

## Import

Import by status name or UUID:

```sh
tofu import linear_project_status.in_progress "In Progress"
```
