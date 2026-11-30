---
title: kayra_token
weight: 10
page_title: "kayra_token Data Source - kayra"
subcategory: ""
description: |-
  A user's personal access token.
---

# kayra_token (Data Source)

A user's personal access token.

## Schema

### Required

- `id` (String) Its id.

### Read-Only

- `created_at` (String) When it was created.
- `expires_at` (String) When it expires.
- `expires_in` (String) Its lifetime, a duration: 720h; Kayra's default when empty.
- `last_used_at` (String) When it was last used.
- `name` (String) What it is for, laptop: 64 characters at most.
- `scope` (Attributes) What a personal access token may do, whatever its user's roles; each entry may be "*". (see [below for nested schema](#nestedatt--scope))
- `token` (String, Sensitive) Its secret, at its creation only.
- `user` (String) Its user.

<a id="nestedatt--scope"></a>
### Nested Schema for `scope`

### Read-Only

- `apis` (List of String) API groups, compute.infrapi.io.
- `verbs` (List of String) get, list, create, update, patch, delete.

