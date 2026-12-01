---
title: kayra_role
weight: 10
page_title: "kayra_role Data Source - kayra"
subcategory: ""
description: |-
  A named set of rules.
---

# kayra_role (Data Source)

A named set of rules.

## Schema

### Required

- `name` (String) Its name.
- `namespace` (String) The namespace it lives in.

### Read-Only

- `description` (String) What it is.
- `metadata` (Attributes) Where an RBAC object applies, and when Kayra wrote it. (see [below for nested schema](#nestedatt--metadata))
- `rules` (Attributes List) What it grants. (see [below for nested schema](#nestedatt--rules))

<a id="nestedatt--metadata"></a>
### Nested Schema for `metadata`

### Read-Only

- `created_at` (String) When it was created.
- `namespace` (String) Its namespace. A namespace object's is the path's when empty. A cluster object is global when empty, scoped to the namespace otherwise, or to every namespace when "*".
- `platform` (String) Its platform.
- `region` (String) Its region.
- `updated_at` (String) When it was last written.

<a id="nestedatt--rules"></a>
### Nested Schema for `rules`

### Read-Only

- `apis` (List of String) API groups, compute.infrapi.io.
- `resources` (List of String) Resources, vms, or actions, vms/reboot.
- `verbs` (List of String) get, list, create, update, patch, delete; escalate and bind on roles and bindings.

