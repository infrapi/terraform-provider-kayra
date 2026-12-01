---
title: kayra_group
weight: 10
page_title: "kayra_group Resource - kayra"
subcategory: ""
description: |-
  Who: external groups, users, the namespace's service accounts and registered APIs. Any one list is enough to be a member; an entry of groups or users may be "*".
---

# kayra_group (Resource)

Who: external groups, users, the namespace's service accounts and registered APIs. Any one list is enough to be a member; an entry of groups or users may be "*".

## Example Usage

```terraform
resource "kayra_group" "operators" {
  namespace       = kayra_namespace.acme.name
  name            = "operators"
  description     = "Who runs acme's virtual machines."
  groups          = ["acme-operators"]
  users           = ["jdoe@example.com"]
  serviceaccounts = [kayra_service_account.deployer.name]
}
```

## Schema

### Required

- `name` (String) Its name.
- `namespace` (String) The namespace it lives in.

### Optional

- `apis` (List of String) Registered APIs, by group, calling with their own identity; exact names.
- `description` (String) What it is.
- `groups` (List of String) Groups, as Kayra resolves a caller's, sandbox-sre-sysadmin; never a DN.
- `metadata` (Attributes) Where an RBAC object applies, and when Kayra wrote it. (see [below for nested schema](#nestedatt--metadata))
- `serviceaccounts` (List of String) Service accounts of the group's own namespace, by name; a namespace group's only.
- `users` (List of String) Users, by their id.

### Read-Only

- `id` (String) Its id, its import id: its keys joined by /.

<a id="nestedatt--metadata"></a>
### Nested Schema for `metadata`

### Optional

- `namespace` (String) Its namespace. A namespace object's is the path's when empty. A cluster object is global when empty, scoped to the namespace otherwise, or to every namespace when "*".
- `platform` (String) Its platform.
- `region` (String) Its region.

### Read-Only

- `created_at` (String) When it was created.
- `updated_at` (String) When it was last written.

## Import

Import is supported using the following syntax:

```shell
# a namespace's group by its namespace and name
tofu import kayra_group.operators acme/operators
```
