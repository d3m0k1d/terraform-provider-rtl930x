---
page_title: "rtl930x_ethernet_port_trunk_allowed_vlan_range Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Restricts one trunk port to one inclusive numeric allowed VLAN range.
---

# rtl930x_ethernet_port_trunk_allowed_vlan_range (Resource)

Restricts one Ethernet trunk port to one inclusive numeric VLAN range such as `2-4`. The port must already be in trunk mode. Deleting the resource removes the explicit allow-list and restores the switch default (all VLANs); it does not change trunk mode.

Only one numeric inclusive range is supported. Comma-separated lists and the CLI `add`, `remove`, `all`, `except`, and `none` forms are not managed by this resource.

## Example Usage

```terraform
resource "rtl930x_ethernet_port_mode" "port5" {
  port = 5
  mode = "trunk"
}

resource "rtl930x_ethernet_port_trunk_allowed_vlan_range" "port5" {
  port  = 5
  range = "2-4"

  depends_on = [rtl930x_ethernet_port_mode.port5]
}
```

## Schema

### Required

- `port` (Number) Physical Ethernet port number.
- `range` (String) Inclusive `START-END` VLAN IDs, where `1 <= START < END <= 4094`.

## Import

Import using `PORT|START-END`, for example:

```shell
terraform import rtl930x_ethernet_port_trunk_allowed_vlan_range.port5 '5|2-4'
```
