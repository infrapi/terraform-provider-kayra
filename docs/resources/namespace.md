---
title: kayra_namespace
weight: 10
page_title: "kayra_namespace Resource - kayra"
subcategory: ""
description: |-
  A namespace.
---

# kayra_namespace (Resource)

A namespace.

## Example Usage

```terraform
resource "kayra_namespace" "acme" {
  name = "acme"
}
```

## Schema

### Required

- `name` (String) Its name, a DNS label.

### Read-Only

- `active` (Boolean) Set by the reconciler once the namespace is provisioned.
- `id` (String) Its id, its import id: its keys joined by /.
- `metadata` (Attributes) When Kayra wrote an object, server-owned. (see [below for nested schema](#nestedatt--metadata))

<a id="nestedatt--metadata"></a>
### Nested Schema for `metadata`

### Read-Only

- `created_at` (String) When it was created.
- `updated_at` (String) When it was last written.

## Import

Import is supported using the following syntax:

```shell
# a namespace by its name
tofu import kayra_namespace.acme acme
```
