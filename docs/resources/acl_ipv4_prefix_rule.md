---
page_title: "rtl930x_acl_ipv4_prefix_rule Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages one unbound permit rule between canonical IPv4 /24 prefixes.
---

# Resource: rtl930x_acl_ipv4_prefix_rule

Manages a named extended ACL containing exactly one unbound `permit ip` rule between two canonical IPv4 `/24` prefixes. The firmware accepts the standard dotted subnet mask `255.255.255.0`; noncontiguous wildcard masks are not supported. This resource does not bind the ACL to an interface.

The resource refuses to take over an existing ACL. On refresh or deletion it refuses to proceed if the ACL has an extra/different rule or is bound. Deleting the resource removes the exact rule and then the ACL. Only `/24` permit rules are supported; other prefix lengths, deny, sequence numbers, and outbound bindings are not managed.

## Example Usage

```terraform
resource "rtl930x_acl_ipv4_prefix_rule" "example" {
  name               = "TF_PREFIX"
  source_prefix      = "192.0.2.0/24"
  destination_prefix = "198.51.100.0/24"
}
```

## Argument Reference

- `name` (Required, String) Extended ACL name (1–64 ASCII letters, digits, underscores, periods, or hyphens).
- `source_prefix` (Required, String) Canonical, network-aligned IPv4 `/24` source prefix.
- `destination_prefix` (Required, String) Canonical, network-aligned IPv4 `/24` destination prefix.

Changing any argument replaces the resource.

## Import

Import using `NAME|SOURCE_PREFIX|DESTINATION_PREFIX`, for example:

```shell
terraform import rtl930x_acl_ipv4_prefix_rule.example 'TF_PREFIX|192.0.2.0/24|198.51.100.0/24'
```
