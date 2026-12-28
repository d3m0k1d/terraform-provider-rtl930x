---
page_title: "rtl930x_rip_interface_version Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages a tested RIP send or receive version setting on Vlan1.
---

# Resource: rtl930x_rip_interface_version

Manages one explicit RIP send or receive version setting on the existing `Vlan1` interface. Send supports `1`, `1-compatible`, and `2`; receive supports `1` and `2`. The send and receive directions are separate Terraform instances. These settings are interface configuration and do not require a separate RIP process resource, though RIP must be enabled and configured appropriately for the setting to affect routing.

Only `Vlan1` and the listed direction/version combinations have exact lifecycle/readback/inverse evidence. Other interfaces, packet toggles, authentication, and aggregate-address settings are managed separately.

## Example Usage

```terraform
resource "rtl930x_rip_interface_version" "send_v1" {
  interface = "Vlan1"
  direction = "send"
  version   = "1-compatible"
}

resource "rtl930x_rip_interface_version" "receive_v2" {
  interface = "Vlan1"
  direction = "receive"
  version   = "2"
}
```

Review the routing effect before applying either setting. Changes to any argument replace the resource.

## Argument Reference

- `interface` (Required, String) The exact tested interface name `Vlan1`.
- `direction` (Required, String) `send` or `receive`.
- `version` (Required, String) Send accepts `1`, `1-compatible`, or `2`; receive accepts `1` or `2`.

## Import

Import using `INTERFACE|DIRECTION|VERSION`, for example:

```shell
terraform import rtl930x_rip_interface_version.send_v1 'Vlan1|send|1-compatible'
```
