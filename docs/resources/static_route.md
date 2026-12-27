---
page_title: "rtl930x_static_route Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages an IPv4 static route on an RTL930x-compatible switch.
---

# Resource: rtl930x_static_route

Manages one IPv4 route using the firmware-tested `ip route <prefix> <next-hop|null0>` command. Route distance, dynamic routing, and the global `ip routing` setting are not managed by this resource.

```terraform
resource "rtl930x_static_route" "example" {
  destination = "192.0.2.0/24"
  next_hop    = "198.51.100.1"
}
```

## Argument Reference

- `destination` (Required, String) Canonical, network-aligned IPv4 prefix.
- `next_hop` (Required, String) Canonical IPv4 next-hop address or the literal `null0` for a discard route.

Changing either argument replaces the route. The route and its inverse were checked against one device firmware; review routing impact before applying.

## Import

Import using `DESTINATION|NEXT_HOP`, for example:

```shell
terraform import rtl930x_static_route.example '192.0.2.0/24|198.51.100.1'
```

This firmware returned an unrecognized-command response for `ip routing ?`; this provider does not expose a global routing toggle. Route installation behavior may depend on firmware defaults and should be validated on the target switch.
