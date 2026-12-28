---
page_title: "rtl930x_acl_ipv4_tcp_destination_port_rule Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages one unbound permit TCP rule from a canonical IPv4 /24 source to one destination port.
---

# Resource: rtl930x_acl_ipv4_tcp_destination_port_rule

Manages a named extended ACL containing exactly one unbound `permit tcp` rule from a canonical IPv4 `/24` source prefix to any destination on one numeric destination port. Firmware help reports a single-port range from `0` through `65535`; live lifecycle checks confirmed ports `0`, `80`, `443`, and `65535`, including exact readback, inverse, and ACL cleanup. The resource does not support destination-port ranges, other masks or destination expressions, additional ACL entries, or interface bindings.

Create refuses to take over an existing ACL. Import can adopt an existing ACL only when it contains exactly the configured rule and is unbound; the import ID itself is `NAME|SOURCE_PREFIX|DESTINATION_PORT`. Refresh removes missing ACLs from state and reports drift if an ACL is bound, has additional rules, or differs from the imported or configured rule. Deletion refuses to remove a bound or changed ACL.

## Example Usage

```terraform
resource "rtl930x_acl_ipv4_tcp_destination_port_rule" "https" {
  name             = "TF_TCP_HTTPS"
  source_prefix    = "192.0.2.0/24"
  destination_port = 443
}
```

## Argument Reference

- `name` (Required, String) Extended ACL name (1–64 ASCII letters, digits, underscores, periods, or hyphens).
- `source_prefix` (Required, String) Canonical, network-aligned IPv4 `/24` source prefix.
- `destination_port` (Required, Number) One TCP destination port from `0` through `65535`; ranges are not supported.

Changing any argument replaces the resource.

## Import

Import using `NAME|SOURCE_PREFIX|DESTINATION_PORT`, for example:

```shell
terraform import rtl930x_acl_ipv4_tcp_destination_port_rule.https 'TF_TCP_HTTPS|192.0.2.0/24|443'
```
