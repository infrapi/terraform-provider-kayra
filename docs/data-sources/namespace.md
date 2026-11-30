---
title: kayra_namespace
weight: 10
page_title: "kayra_namespace Data Source - kayra"
subcategory: ""
description: |-
  A namespace.
---

# kayra_namespace (Data Source)

A namespace.

## Example Usage

```terraform
data "kayra_namespace" "core" {
  name = "core"
}
```

## Schema

### Required

- `name` (String) Its name, a DNS label.

### Read-Only

- `active` (Boolean) Set by the reconciler once the namespace is provisioned.
- `metadata` (Attributes) When Kayra wrote an object, server-owned. (see [below for nested schema](#nestedatt--metadata))

<a id="nestedatt--metadata"></a>
### Nested Schema for `metadata`

### Read-Only

- `created_at` (String) When it was created.
- `updated_at` (String) When it was last written.

