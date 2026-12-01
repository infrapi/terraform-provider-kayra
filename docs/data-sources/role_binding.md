---
title: kayra_role_binding
weight: 10
page_title: "kayra_role_binding Data Source - kayra"
subcategory: ""
description: |-
  A role granted to groups, of the same metadata.
---

# kayra_role_binding (Data Source)

A role granted to groups, of the same metadata.

## Schema

### Required

- `name` (String) Its name.
- `namespace` (String) The namespace it lives in.

### Read-Only

- `description` (String) What it is.
- `groups` (List of String) The groups, by name.
- `metadata` (Attributes) Where an RBAC object applies, and when Kayra wrote it. (see [below for nested schema](#nestedatt--metadata))
- `role` (String) The role, by name.

<a id="nestedatt--metadata"></a>
### Nested Schema for `metadata`

### Read-Only

- `created_at` (String) When it was created.
- `namespace` (String) Its namespace. A namespace object's is the path's when empty. A cluster object is global when empty, scoped to the namespace otherwise, or to every namespace when "*".
- `platform` (String) Its platform.
- `region` (String) Its region.
- `updated_at` (String) When it was last written.

