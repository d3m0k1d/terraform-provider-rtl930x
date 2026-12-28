---
page_title: "rtl930x_acl_ipv4_any_destination25_rule Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages one unbound permit rule from a canonical IPv4 /25 source to any destination.
---

# Resource: rtl930x_acl_ipv4_any_destination25_rule

Manages a named extended ACL containing exactly one unbound `permit ip` rule from a canonical IPv4 `/25` source to any destination. The resource does not bind the ACL to an interface and refuses to take over an existing ACL. Refresh and deletion fail safely if the ACL is bound, has additional rules, or differs from the configured rule.

Only the firmware-tested `/25` source-to-any-destination permit form is supported. Other masks, destination expressions, actions, protocols, sequence numbers, and bindings are not managed.

## Example Usage

```terraform
resource "rtl930x_acl_ipv4_any_destination25_rule" "example" {
  name          = "TF_PREFIX25"
  source_prefix = "192.0.2.0/25"
}
```

## Argument Reference

- `name` (Required, String) Extended ACL name (1–64 ASCII letters, digits, underscores, periods, or hyphens).
- `source_prefix` (Required, String) Canonical, network-aligned IPv4 `/25` source prefix.

Changing either argument replaces the resource.

## Import

Import using `NAME|SOURCE_PREFIX`, for example:

```shell
terraform import rtl930x_acl_ipv4_any_destination25_rule.example 'TF_PREFIX25|192.0.2.0/25'
```
