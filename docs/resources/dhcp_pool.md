---
page_title: "rtl930x_dhcp_pool Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages a basic IPv4 DHCP address pool.
---

# Resource: rtl930x_dhcp_pool

Manages one IPv4 network, default router, and DNS server in a named DHCP pool. This resource does not enable or disable the global DHCP server.

## Example Usage

```terraform
resource "rtl930x_dhcp_pool" "users" {
  name           = "USERS"
  network        = "192.0.2.0/24"
  default_router = "192.0.2.1"
  dns_server     = "192.0.2.53"
}
```

## Argument Reference

- `name` (Required, String) Pool name: 1–32 ASCII letters, digits, underscores, or hyphens. Changing it forces replacement.
- `network` (Required, String) Canonical IPv4 network in CIDR notation. The prefix must be `/8` through `/30`, and the address must be the network address.
- `default_router` (Required, String) IPv4 address advertised as the pool's default router.
- `dns_server` (Required, String) IPv4 address advertised as the pool's DNS server.

## Import

Import by pool name:

```shell
terraform import rtl930x_dhcp_pool.users USERS
```

Refresh supports pools with exactly the settings above and the firmware's infinite lease-time default. Pools with additional or unsupported settings are rejected rather than overwritten or deleted. DHCP pool changes may affect clients if the DHCP server is already active. The provider does not currently manage the global DHCP server activation state, lease time, or pool-specific exclusions.
