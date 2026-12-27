---
page_title: "rtl930x_ethernet_port_access_vlan Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the access VLAN of one physical RTL930x Ethernet port.
---

# rtl930x_ethernet_port_access_vlan (Resource)

Manages the access VLAN of one physical Ethernet port. VLAN 1 is the switch default. Destroying the resource removes the explicit access VLAN and restores that default.

Only use a port whose configuration is managed by this resource. Import an existing non-default setting rather than overwriting it.

## Example Usage

```terraform
resource "rtl930x_ethernet_port_access_vlan" "port5" {
  port = 5
  vlan = 2
}
```

## Schema

### Required

- `port` (Number) Physical Ethernet port number.
- `vlan` (Number) Access VLAN ID, from 1 through 4094.

## Import

Import using `PORT|VLAN`, for example:

```shell
terraform import rtl930x_ethernet_port_access_vlan.port5 5\|2
```
