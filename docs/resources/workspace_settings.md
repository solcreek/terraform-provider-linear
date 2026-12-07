---
page_title: "linear_workspace_settings Resource - linear"
description: |-
  Manages global settings for the authenticated Linear workspace.
---

# linear_workspace_settings (Resource)

Singleton resource managing workspace-wide settings (Git branch format, linkbacks, Customers, AI summaries, working days, update reminders, Slack project channel prefix). Destroying this resource removes it from OpenTofu state without modifying or deleting the Linear workspace.

## Import

```sh
tofu import linear_workspace_settings.this default
```
