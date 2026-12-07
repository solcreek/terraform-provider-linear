<a href="https://terraform.io">
    <img src=".github/tf.svg" alt="Terraform logo" title="Terraform" align="left" height="50" />
</a>
<a href="https://opentofu.org">
    <picture>
        <source media="(prefers-color-scheme: dark)" srcset=".github/opentofu-dark.svg" />
        <img src=".github/opentofu-light.svg" alt="OpenTofu logo" title="OpenTofu" align="left" height="50" />
    </picture>
</a>


# Terraform / OpenTofu Provider for Linear

[![GitHub tag (latest SemVer)](https://img.shields.io/github/v/tag/solcreek/terraform-provider-linear?label=release&style=for-the-badge)](https://github.com/solcreek/terraform-provider-linear/releases/latest) [![OpenTofu Registry](https://img.shields.io/badge/OpenTofu_Registry-solcreek%2Flinear-FFDA18?logo=opentofu&logoColor=black&style=for-the-badge)](https://search.opentofu.org/provider/solcreek/linear/latest) [![License](https://img.shields.io/github/license/solcreek/terraform-provider-linear.svg?style=for-the-badge)](LICENSE) [![Tests](https://img.shields.io/github/actions/workflow/status/solcreek/terraform-provider-linear/ci.yml?branch=main&style=for-the-badge)](https://github.com/solcreek/terraform-provider-linear/actions)

OpenTofu-first Infrastructure as Code (IaC) provider for [Linear](https://linear.app) workspace governance (`registry.opentofu.org/solcreek/linear`), designed as the control-plane companion to [`@solcreek/linear-cli`](https://github.com/solcreek/linear-cli).

## Scope & Philosophy

- **OpenTofu / IaC manages the Control Plane**: Teams, sub-teams, security settings, workflow states, and workspace/team label taxonomies.
- **`linearctl` (`linear-cli`) manages the Data Plane**: Issues, comments, cycles, triage intake, and agent workflows.

## Supported Resources & Data Sources

### Resources
- `linear_team` — Full team lifecycle including cycles, triage, estimation, AI summaries, sub-team inheritance (`parent_id`), and Business/Enterprise `security_settings` + `private`.
- `linear_team_membership` — Team member assignments and `owner` roles.
- `linear_workflow_state` — Team workflow states with `adopt_existing = true` support to take over Linear's auto-seeded default states (including `triage`).
- `linear_git_automation_state` — Git PR/branch event (`draft`, `start`, `review`, `mergeable`, `merge`) to workflow state rules.
- `linear_webhook` — Outbound HTTP webhooks (team-scoped or `all_public_teams`).
- `linear_template` — Workspace and team templates (`issue`, `project`, `document`, `releaseNote`) with semantic JSON comparison.
- `linear_project_status` — Custom project lifecycle statuses.
- `linear_customer_status` & `linear_customer_tier` — Customer lifecycle statuses and tiers.
- `linear_custom_view` — Shared/personal saved views (`filter_data`, `project_filter_data`, `initiative_filter_data`, `feed_item_filter_data`) with semantic JSON comparison.
- `linear_workspace_settings` — Global workspace settings (Git branch format, linkbacks, working days, update reminders, AI toggles, Customers, Slack channel defaults).
- `linear_workspace_label` — Workspace-wide labels and label groups (`is_group`, `group_type`, `parent_id`, `retired`, `replace_team_labels`).
- `linear_team_label` — Team-scoped labels and label groups (`team_id`, `is_group`, `group_type`, `parent_id`, `retired`).

### Data Sources
- `linear_organization`
- `linear_team` (lookup by `id` or `key`)
- `linear_teams` (list all active teams in the workspace)
- `linear_workflow_states` (filter by `team_id`, `type`, `name`)
- `linear_labels` (filter by `team_id` or `workspace_only`)
- `linear_user` (lookup by `id` or `email`)
- `linear_users` (list workspace users)

See [docs/guides/importing-existing-workspace.md](docs/guides/importing-existing-workspace.md) for the `import {}` + `tofu plan -generate-config-out` onboarding workflow.

## Quick Start (OpenTofu)

```hcl
terraform {
  required_providers {
    linear = {
      source  = "solcreek/linear"
      version = "~> 0.2.0"
    }
  }
}

provider "linear" {}

resource "linear_team" "platform" {
  name           = "Platform"
  key            = "PLAT"
  private        = true
  cycles_enabled = true
  triage_enabled = true

  security_settings = {
    label_management = "owner"
  }
}
```

Authenticate using the same `LINEAR_API_KEY` environment variable used by `linearctl`:

```sh
export LINEAR_API_KEY="lin_api_..."
tofu init
tofu plan
tofu apply
```

## Local Development (`dev_overrides`)

```sh
make install-local
```

Add the printed `provider_installation { dev_overrides { ... } }` block to `~/.tofurc`, then run `tofu plan` / `tofu apply` directly without `tofu init`.

## Testing

```sh
# Unit, rate-limit retry, fake server, and GraphQL schema validation tests
make test

# Full OpenTofu acceptance tests against the in-memory fake Linear GraphQL server
make testacc-tofu

# Opt-in live verification against a real Linear Business/Enterprise workspace
LINEAR_API_KEY="lin_api_..." make testacc-live
```

## Publishing to the OpenTofu Registry

1. Generate a GPG signing key and store `GPG_PRIVATE_KEY` + `PASSPHRASE` in GitHub Actions secrets.
2. Push a semver tag (`git tag v0.1.0 && git push origin v0.1.0`) — `.github/workflows/release.yml` runs GoReleaser v2 to publish zips, `SHA256SUMS`, `SHA256SUMS.sig`, and `terraform-registry-manifest.json`.
3. Submit `solcreek/terraform-provider-linear` and the GPG public key to [`opentofu/registry`](https://github.com/opentofu/registry) (ensure org membership is public).

## Roadmap

- **Future / Optional**: `linear_git_automation_target_branch`, `linear_triage_responsibility`, `linear_initiative`, `linear_project` (with explicit UI-drift safeguards)
