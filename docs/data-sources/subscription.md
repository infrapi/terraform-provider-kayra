---
title: kayra_subscription
weight: 10
page_title: "kayra_subscription Data Source - kayra"
subcategory: ""
description: |-
  A namespace's subscription to an API.
---

# kayra_subscription (Data Source)

A namespace's subscription to an API.

## Schema

### Required

- `api` (String) The API's group, compute.infrapi.io; never its short name.
- `namespace` (String) The namespace subscribing.

### Read-Only

- `active` (Boolean) Set once, by its first successful sync; until then the namespace's requests to the API are refused.
- `current_sync_id` (String) The API's sync_id it was last reconciled to.
- `expected_sync_id` (String) The API's current sync_id.
- `metadata` (Attributes) When Kayra wrote an object, server-owned. (see [below for nested schema](#nestedatt--metadata))
- `state` (String) Its last sync's outcome: init until the first one. One of: init, success, error.
- `synced` (Boolean) Whether it is active and at the API's sync_id.

<a id="nestedatt--metadata"></a>
### Nested Schema for `metadata`

### Read-Only

- `created_at` (String) When it was created.
- `updated_at` (String) When it was last written.

