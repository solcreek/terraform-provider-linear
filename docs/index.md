---
page_title: "linear Provider"
description: |-
  OpenTofu-first provider for managing Linear workspace teams, workflow states, and labels as code.
---

# linear Provider

The **linear** provider (`solcreek/linear`) manages Linear workspace governance and structural configuration in OpenTofu:

- Teams (`linear_team`), including cycles, triage, estimation, sub-team inheritance, AI summaries, and Business/Enterprise `security_settings`
- Team memberships (`linear_team_membership`)
- Workflow states (`linear_workflow_state`), including adopting Linear's auto-seeded default states (`adopt_existing = true`)
- Git automation rules (`linear_git_automation_state`)
- Outbound webhooks (`linear_webhook`) and issue/project/document templates (`linear_template`)
- Workspace settings (`linear_workspace_settings`) and shared custom views (`linear_custom_view`)
- Project statuses (`linear_project_status`) and Customer statuses/tiers (`linear_customer_status`, `linear_customer_tier`)
- Workspace-wide and team-scoped labels & label groups (`linear_workspace_label`, `linear_team_label`)
- Read-only data sources (`linear_organization`, `linear_team`, `linear_teams`, `linear_workflow_states`, `linear_labels`, `linear_user`, `linear_users`)
- Full declarative `import {}` support with human-readable IDs (see [Importing an Existing Linear Workspace](guides/importing-existing-workspace.md))

## Example Usage

```hcl
terraform {
  required_providers {
    linear = {
      source  = "solcreek/linear"
      version = "~> 0.1.0"
    }
  }
}

provider "linear" {}
```

## Schema

### Optional

- `api_key` (String, Sensitive) Linear personal API key (`lin_api_...`) or OAuth token (`Bearer ...`). Can also be set via `LINEAR_API_KEY`.
- `endpoint` (String) Linear GraphQL API endpoint. Defaults to `https://api.linear.app/graphql` or `LINEAR_API_URL`.
- `max_concurrency` (Number) Maximum concurrent GraphQL requests (`1`–`20`). Defaults to `4`.
- `max_retries` (Number) Maximum retry attempts on HTTP 429 rate limits and transient 5xx responses (`0`–`20`). Defaults to `5`.
