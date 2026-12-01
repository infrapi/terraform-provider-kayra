---
title: kayra_group
weight: 10
page_title: "kayra_group Data Source - kayra"
subcategory: ""
description: |-
  Who: external groups, users, the namespace's service accounts and registered APIs. Any one list is enough to be a member; an entry of groups or users may be "*".
---

# kayra_group (Data Source)

Who: external groups, users, the namespace's service accounts and registered APIs. Any one list is enough to be a member; an entry of groups or users may be "*".

## Schema

### Required

- `name` (String) Its name.
- `namespace` (String) The namespace it lives in.

### Read-Only

- `apis` (List of String) Registered APIs, by group, calling with their own identity; exact names.
- `description` (String) What it is.
- `groups` (List of String) Groups, as Kayra resolves a caller's, sandbox-sre-sysadmin; never a DN.
- `metadata` (Attributes) Where an RBAC object applies, and when Kayra wrote it. (see [below for nested schema](#nestedatt--metadata))
- `serviceaccounts` (List of String) Service accounts of the group's own namespace, by name; a namespace group's only.
- `users` (List of String) Users, by their id.

<a id="nestedatt--metadata"></a>
### Nested Schema for `metadata`

### Read-Only

- `created_at` (String) When it was created.
- `namespace` (String) Its namespace. A namespace object's is the path's when empty. A cluster object is global when empty, scoped to the namespace otherwise, or to every namespace when "*".
- `platform` (String) Its platform.
- `region` (String) Its region.
- `updated_at` (String) When it was last written.

