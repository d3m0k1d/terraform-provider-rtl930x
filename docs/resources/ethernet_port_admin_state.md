---
page_title: "rtl930x_ethernet_port_admin_state Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages whether one physical RTL930x Ethernet port is administratively enabled.
---

# rtl930x_ethernet_port_admin_state (Resource)

Manages whether one physical Ethernet port is administratively enabled. This controls the CLI `shutdown` state, not the physical link state. Destroying a resource restores the enabled default with `no shutdown`.

## Example Usage

```terraform
resource "rtl930x_ethernet_port_admin_state" "port5" {
  port    = 5
  enabled = false
}
```

## Schema

### Required

- `port` (Number) Physical Ethernet port number.
- `enabled` (Boolean) Whether the port is administratively enabled.

## Import

Import using `PORT|up` or `PORT|down`, for example:

```shell
terraform import rtl930x_ethernet_port_admin_state.port5 '5|down'
```
