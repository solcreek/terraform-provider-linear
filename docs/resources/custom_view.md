---
page_title: "linear_custom_view Resource - linear"
description: |-
  Manages a Linear custom view for issues, projects, initiatives, or feed items.
---

# linear_custom_view (Resource)

Manages a Linear custom view. Use `jsonencode(...)` for `filter_data`, `project_filter_data`, `initiative_filter_data`, or `feed_item_filter_data`.

## Import

Import by view name or UUID:

```sh
tofu import linear_custom_view.daily_new_issues "Daily New Issues"
```
