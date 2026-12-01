---
title: kayra_service_account
weight: 10
page_title: "kayra_service_account Data Source - kayra"
subcategory: ""
description: |-
  A namespace's machine identity, system:serviceaccount:<namespace>:<name>. It holds no secret: its tokens are asked for, short-lived.
---

# kayra_service_account (Data Source)

A namespace's machine identity, system:serviceaccount:<namespace>:<name>. It holds no secret: its tokens are asked for, short-lived.

## Schema

### Required

- `name` (String) Its name, a DNS label.
- `namespace` (String) The namespace it lives in.

### Read-Only

- `description` (String) What it is.
- `federated_credentials` (Attributes List) Platforms' identity tokens trusted as it, a CI job's say. (see [below for nested schema](#nestedatt--federated_credentials))
- `jwks` (Attributes) Public keys, as a JSON Web Key Set. (see [below for nested schema](#nestedatt--jwks))
- `metadata` (Attributes) Where an RBAC object applies, and when Kayra wrote it. (see [below for nested schema](#nestedatt--metadata))
- `uid` (String) Set at creation; its tokens carry it, so a deleted one's are refused.

<a id="nestedatt--federated_credentials"></a>
### Nested Schema for `federated_credentials`

### Read-Only

- `audience` (String) What its aud must hold, Kayra's URL when empty.
- `claims` (Map of String) Other claims it must carry, each exactly, a boolean as "true".
- `issuer` (String) The token's iss, one of Kayra's federation.issuers: https://gitlab.example.com.
- `name` (String) What tells it apart, gitlab-main.
- `subject` (String) Its sub, exactly.

<a id="nestedatt--jwks"></a>
### Nested Schema for `jwks`

### Read-Only

- `keys` (Attributes List) The keys. (see [below for nested schema](#nestedatt--jwks--keys))

<a id="nestedatt--jwks--keys"></a>
### Nested Schema for `jwks.keys`

### Read-Only

- `alg` (String) Its algorithm, RS256.
- `crv` (String) An EC key's curve: P-256, P-384, P-521.
- `e` (String) An RSA key's exponent.
- `kid` (String) Its id.
- `kty` (String) Its type: RSA or EC.
- `n` (String) An RSA key's modulus.
- `use` (String) What it is for, sig.
- `x` (String) An EC key's x.
- `y` (String) An EC key's y.

<a id="nestedatt--metadata"></a>
### Nested Schema for `metadata`

### Read-Only

- `created_at` (String) When it was created.
- `namespace` (String) Its namespace. A namespace object's is the path's when empty. A cluster object is global when empty, scoped to the namespace otherwise, or to every namespace when "*".
- `platform` (String) Its platform.
- `region` (String) Its region.
- `updated_at` (String) When it was last written.

