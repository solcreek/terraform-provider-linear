---
page_title: "linear_team_membership Resource - linear"
description: |-
  Manages user membership and owner role in a Linear team.
---

# linear_team_membership (Resource)

Manages a user's membership and `owner` role within a Linear team.

## Import

Import by `<team_key>:<user_email>` or membership UUID:

```sh
tofu import linear_team_membership.alice "PLAT:alice@example.com"
```
