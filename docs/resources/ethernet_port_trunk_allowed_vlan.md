---
page_title: "rtl930x_ethernet_port_trunk_allowed_vlan Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Restricts one trunk port to exactly one numeric allowed VLAN.
---

# rtl930x_ethernet_port_trunk_allowed_vlan (Resource)

Restricts one Ethernet trunk port to exactly one numeric allowed VLAN. The port must already be in trunk mode. Deleting the resource removes the explicit allow-list and restores the switch default (all VLANs); it does not change trunk mode.

Only a singleton numeric VLAN is supported. Ranges, comma-separated lists, and the CLI `add`, `remove`, `all`, `except`, and `none` forms are not managed by this resource.

## Example Usage

```terraform
resource "rtl930x_ethernet_port_mode" "port5" {
  port = 5
  mode = "trunk"
}

resource "rtl930x_ethernet_port_trunk_allowed_vlan" "port5" {
  port = 5
  vlan = 2

  depends_on = [rtl930x_ethernet_port_mode.port5]
}
```

## Schema

### Required

- `port` (Number) Physical Ethernet port number.
- `vlan` (Number) The one allowed VLAN ID, from 1 through 4094.

## Import

Import using `PORT|VLAN`, for example:

```shell
terraform import rtl930x_ethernet_port_trunk_allowed_vlan.port5 '5|2'
```
