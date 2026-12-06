---
page_title: "linear_team Resource - linear"
description: |-
  Manages a Linear team, including cycles, triage, estimation, sub-team inheritance, AI summaries, and security settings.
---

# linear_team (Resource)

Manages a Linear team. Supports Business/Enterprise features such as private teams (`private = true`), sub-teams (`parent_id`), and `security_settings`.

## Example Usage

```hcl
resource "linear_team" "platform" {
  name                             = "Platform Engineering"
  key                              = "PLAT"
  private                          = true
  cycles_enabled                   = true
  cycle_duration                   = 2
  triage_enabled                   = true
  require_priority_to_leave_triage = true
  issue_estimation_type            = "fibonacci"

  security_settings = {
    label_management    = "owner"
    template_management = "owner"
    team_management     = "owner"
  }
}
```

## Import

Teams can be imported by key or UUID:

```sh
tofu import linear_team.platform PLAT
```
