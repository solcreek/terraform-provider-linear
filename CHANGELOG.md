# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.1] - 2026-12-13

### Fixed
- `linear_workflow_state`: accept built-in `"duplicate"` workflow state type for `adopt_existing = true` and `import`, while rejecting direct creation without `adopt_existing` like `"triage"` ([#1](https://github.com/solcreek/terraform-provider-linear/issues/1)).
- `linear_template`: accept `"recurringIssue"` template type, ignore Linear's server-managed `schedule.lastRecurredAt` cursor during drift detection and import, and preserve the live cursor across `template_data` updates ([#2](https://github.com/solcreek/terraform-provider-linear/issues/2)).

## [0.2.0] - 2026-12-06

### Added
- **Team & Access Governance**: `linear_team_membership` resource and `linear_user` / `linear_users` data sources (lookup by `id` or `email`, optional `include_disabled` / `include_guests` filters).
- **Automation & Integrations**: `linear_git_automation_state` (`draft`, `start`, `review`, `mergeable`, `merge`) and `linear_webhook` (team-scoped or `all_public_teams`, with HMAC secret support).
- **Templates & Views**: `linear_template` (`issue`, `project`, `document`, `releaseNote`) and `linear_custom_view` (`filter_data`, `project_filter_data`, `initiative_filter_data`, `feed_item_filter_data`), both with semantic JSON equality so key ordering differences do not cause OpenTofu drift.
- **Project & Customer Taxonomies**: `linear_project_status`, `linear_customer_status`, and `linear_customer_tier` with exact decimal `position` support.
- **Workspace Governance**: `linear_workspace_settings` singleton resource managing Git branch format, linkbacks, Customers, Roadmaps, Feed, AI summaries, working days, update reminders, and Slack project channel defaults.
- **Import & Schema Coverage**: Declarative `import {}` support across all 9 new resources (`<team_key>:<email>`, `<team_key>:<event>`, view/status/tier names, `"default"` / `<url_key>`, and UUIDs), 61 GraphQL documents validated against `graphql/schema.graphql`, fake Linear server handlers, and OpenTofu acceptance tests.

## [0.1.0] - 2026-12-06

### Added
- OpenTofu-first Protocol v6 provider (`registry.opentofu.org/solcreek/linear`) with dependency-free Linear GraphQL client, rate-limit backoff retries, and static schema validation against `graphql/schema.graphql`.
- Resources: `linear_team` (cycles, triage, estimation, sub-team inheritance, AI summaries, `private`, Business/Enterprise `security_settings`), `linear_workflow_state` (including `adopt_existing = true` and exact decimal `position`), `linear_workspace_label`, and `linear_team_label`.
- Data sources: `linear_organization`, `linear_team`, `linear_teams`, `linear_workflow_states`, and `linear_labels`.
- Declarative `import {}` support with human-readable import IDs (`<team_key>`, `<team_key>:<state_name>`, `<label_name>`, `<team_key>:<label_name>`).
- In-memory fake Linear GraphQL server (`internal/fake`) and OpenTofu v1.12.6 acceptance test suite.

[unreleased]: https://github.com/solcreek/terraform-provider-linear/compare/v0.2.1...HEAD
[0.2.1]: https://github.com/solcreek/terraform-provider-linear/compare/v0.2.0...v0.2.1
[0.2.0]: https://github.com/solcreek/terraform-provider-linear/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/solcreek/terraform-provider-linear/releases/tag/v0.1.0
