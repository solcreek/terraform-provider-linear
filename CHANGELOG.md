# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Resources: `linear_team_membership`, `linear_git_automation_state`, `linear_webhook`, `linear_template` (with semantic JSON `template_data` comparison), `linear_project_status`, `linear_customer_status`, `linear_customer_tier`, `linear_custom_view`, and `linear_workspace_settings`.
- Data sources: `linear_user` (lookup by `id` or `email`) and `linear_users`.
- Import support for all new resources (`<team_key>:<email>`, `<team_key>:<event>`, view/status/tier names, `"default"` / `<url_key>`, and UUIDs).

## [0.1.0] - 2026-12-06

### Added
- OpenTofu-first Protocol v6 provider (`registry.opentofu.org/solcreek/linear`) with dependency-free Linear GraphQL client, rate-limit backoff retries, and static schema validation against `graphql/schema.graphql`.
- Resources: `linear_team` (cycles, triage, estimation, sub-team inheritance, AI summaries, `private`, Business/Enterprise `security_settings`), `linear_workflow_state` (including `adopt_existing = true` and exact decimal `position`), `linear_workspace_label`, and `linear_team_label`.
- Data sources: `linear_organization`, `linear_team`, `linear_teams`, `linear_workflow_states`, and `linear_labels`.
- Declarative `import {}` support with human-readable import IDs (`<team_key>`, `<team_key>:<state_name>`, `<label_name>`, `<team_key>:<label_name>`).
- In-memory fake Linear GraphQL server (`internal/fake`) and OpenTofu v1.12.6 acceptance test suite.
