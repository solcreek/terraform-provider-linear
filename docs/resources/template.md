---
page_title: "linear_template Resource - linear"
description: |-
  Manages a Linear issue, project, document, release-note, or recurring-issue template.
---

# linear_template (Resource)

Manages a Linear workspace or team template (`issue`, `project`, `document`, `releaseNote`, or `recurringIssue`). Use `jsonencode(...)` for `template_data` — JSON key ordering differences are ignored via semantic equality.

For `recurringIssue` templates, Linear manages `schedule.lastRecurredAt` automatically as a runtime cursor whenever the recurring issue fires; the provider ignores `schedule.lastRecurredAt` for drift detection and preserves Linear's live value when updating `template_data`. Note that `releaseNote` templates require a release pipeline binding in Linear (`pipelineId` on creation).

## Import

```sh
tofu import linear_template.customer_report 00000000-0000-4000-8000-000000000011
```
