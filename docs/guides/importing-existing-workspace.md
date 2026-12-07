---
page_title: "Importing an Existing Linear Workspace"
description: |-
  Step-by-step OpenTofu workflow to discover and import existing Linear teams, workflow states, and labels with zero diff.
---

# Importing an Existing Linear Workspace

Every resource in `solcreek/linear` supports OpenTofu's declarative `import {}` blocks as well as `tofu import` CLI commands, using human-readable identifiers instead of raw UUIDs whenever possible.

## Import ID Formats

| Resource | Human-Readable Import ID | UUID Also Supported |
| :--- | :--- | :--- |
| `linear_team` | `<team_key>` (e.g. `ENG`) | Yes |
| `linear_team_membership` | `<team_key>:<user_email>` (e.g. `ENG:alice@example.com`) | Yes |
| `linear_workflow_state` | `<team_key>:<state_name>` (e.g. `ENG:In Progress`) | Yes |
| `linear_git_automation_state` | `<team_key>:<event>` (e.g. `ENG:review`) | `<team_key>:<uuid>` |
| `linear_workspace_label` | `<label_name>` (e.g. `bug`) | Yes |
| `linear_team_label` | `<team_key>:<label_name>` (e.g. `ENG:api`) | Yes |
| `linear_webhook` | — | Yes |
| `linear_template` | — | Yes |
| `linear_project_status` | `<status_name>` (e.g. `In Progress`) | Yes |
| `linear_customer_status` | `<status_name>` (e.g. `Active`) | Yes |
| `linear_customer_tier` | `<tier_name>` (e.g. `Pro`) | Yes |
| `linear_custom_view` | `<view_name>` (e.g. `Daily New Issues`) | Yes |
| `linear_workspace_settings` | `default` or `<url_key>` (e.g. `kaik`) | Yes |

## Recommended Onboarding Workflow

### 1. Discover Existing Resources (Read-Only)

Use `data.linear_teams`, `data.linear_workflow_states`, and `data.linear_labels` in a scratch config to list what currently exists in your workspace:

```hcl
data "linear_teams" "all" {}

data "linear_labels" "workspace" {
  workspace_only = true
}
```

### 2. Declare `import {}` Blocks and Generate HCL

Create `imports.tf` listing the resources you want OpenTofu to manage:

```hcl
import {
  to = linear_team.eng
  id = "ENG"
}

import {
  to = linear_workflow_state.eng_in_progress
  id = "ENG:In Progress"
}

import {
  to = linear_workspace_label.bug
  id = "bug"
}

import {
  to = linear_team_label.eng_api
  id = "ENG:api"
}
```

Run OpenTofu's config generator:

```sh
tofu plan -generate-config-out=generated.tf
```

Review `generated.tf` and verify that the subsequent `tofu plan` reports **0 changes** (`No changes` / `N to import, 0 to add, 0 to change, 0 to destroy`), then run `tofu apply` to commit the resources into OpenTofu state.

### 3. Tip for Default Workflow States (`adopt_existing = true`)

When managing a newly created `linear_team` together with Linear's built-in states (`Backlog`, `Todo`, `In Progress`, `Done`, `Canceled`, `Triage`), set `adopt_existing = true` on those `linear_workflow_state` resources. OpenTofu will adopt and customize the seeded states on apply, and release them cleanly without archiving if destroyed later.
