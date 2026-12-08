---
page_title: "linear_workflow_state Resource - linear"
description: |-
  Manages a Linear workflow state for a team, with support for adopting default seeded states.
---

# linear_workflow_state (Resource)

Manages a workflow state belonging to a Linear team.

Because Linear automatically creates default states (`Backlog`, `Todo`, `In Progress`, `Done`, `Canceled`, `Duplicate`, and `Triage` when triage is enabled) upon team creation, set `adopt_existing = true` to take over and customize an existing state instead of failing with a duplicate-name, `triage`, or `duplicate` creation error. States of type `triage` and `duplicate` cannot be created directly via the API and are intended for `adopt_existing = true` or `import`.

When managing imported built-in states (such as `Duplicate` or `Triage`), setting `adopt_existing = true` ensures they are released cleanly from OpenTofu state on destroy without attempting to archive the team's built-in state.

## Example Usage

```hcl
resource "linear_workflow_state" "qa_review" {
  team_id = linear_team.platform.id
  name    = "QA Review"
  type    = "started"
  color   = "#bb6bd9"
}

resource "linear_workflow_state" "triage" {
  team_id        = linear_team.platform.id
  name           = "Triage"
  type           = "triage"
  color          = "#eb5757"
  adopt_existing = true
}

resource "linear_workflow_state" "duplicate" {
  team_id        = linear_team.platform.id
  name           = "Duplicate"
  type           = "duplicate"
  color          = "#95a2b3"
  adopt_existing = true
}
```

## Import

Workflow states can be imported by `<team_key>:<state_name>` or UUID:

```sh
tofu import linear_workflow_state.qa_review "PLAT:QA Review"
```
