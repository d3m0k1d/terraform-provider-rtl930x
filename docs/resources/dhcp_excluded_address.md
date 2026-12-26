---
page_title: "rtl930x_dhcp_excluded_address Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Excludes one IPv4 address or range from DHCP allocation.
---

# Resource: rtl930x_dhcp_excluded_address

Manages one excluded IPv4 address or inclusive IPv4 address range. Exclusions can affect DHCP clients if a server is active; this resource does not activate the server.

## Example Usage

```terraform
resource "rtl930x_dhcp_excluded_address" "gateway" {
  start_address = "192.0.2.1"
}

resource "rtl930x_dhcp_excluded_address" "static_range" {
  start_address = "192.0.2.10"
  end_address   = "192.0.2.20"
}
```

## Argument Reference

- `start_address` (Required, String) Canonical IPv4 address at the start of the exclusion.
- `end_address` (Optional, String) Canonical IPv4 address at the inclusive end. Omit to exclude only `start_address`. If set, it must be greater than or equal to the start.

Changing either endpoint forces replacement. Creation rejects an exclusion overlapping an existing configured exclusion; import the exact existing entry instead.

## Import

For a single address, use the IPv4 address. For a range, use `start-end`:

```shell
terraform import rtl930x_dhcp_excluded_address.gateway 192.0.2.1
terraform import rtl930x_dhcp_excluded_address.static_range 192.0.2.10-192.0.2.20
```
