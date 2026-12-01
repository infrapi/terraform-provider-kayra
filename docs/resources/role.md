---
title: kayra_role
weight: 10
page_title: "kayra_role Resource - kayra"
subcategory: ""
description: |-
  A named set of rules.
---

# kayra_role (Resource)

A named set of rules.

## Example Usage

```terraform
resource "kayra_role" "vm_operator" {
  namespace = kayra_namespace.acme.name
  name      = "vm-operator"
  rules = [{
    apis      = ["compute.infrapi.io"]
    resources = ["vms", "vms/reboot"]
    verbs     = ["get", "list", "create", "update"]
  }]
}
```

## Schema

### Required

- `name` (String) Its name.
- `namespace` (String) The namespace it lives in.

### Optional

- `description` (String) What it is.
- `metadata` (Attributes) Where an RBAC object applies, and when Kayra wrote it. (see [below for nested schema](#nestedatt--metadata))
- `rules` (Attributes List) What it grants. (see [below for nested schema](#nestedatt--rules))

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

<a id="nestedatt--rules"></a>
### Nested Schema for `rules`

### Optional

- `apis` (List of String) API groups, compute.infrapi.io.
- `resources` (List of String) Resources, vms, or actions, vms/reboot.
- `verbs` (List of String) get, list, create, update, patch, delete; escalate and bind on roles and bindings.

## Import

Import is supported using the following syntax:

```shell
tofu import kayra_role.vm_operator acme/vm-operator
```
