---
page_title: "rtl930x_rip_network_interface Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the exact, lifecycle-verified Vlan1 network statement in the global RIP process.
---

# Resource: rtl930x_rip_network_interface

Manages only the exact interface network statement `network Vlan1` inside an existing global RIP process. On the tested firmware, the accepted input `network vlan 1` is read back canonically as `network Vlan1`; deletion uses the exact inverse `no network Vlan1`. The guarded lifecycle verified creation, readback, inverse, cleanup, and absence. Other interface names and aliases are not supported.

This statement can change which connected networks participate in RIP and may affect route advertisements. Review the routing impact before applying. Create refuses to take over an existing statement.

Declare [`rtl930x_rip_process`](rip_process.md) separately and use `depends_on`.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_network_interface" "vlan1" {
  interface   = "Vlan1"
  depends_on  = [rtl930x_rip_process.global]
}
```

## Argument Reference

- `interface` (Required, String) The exact tested interface name `Vlan1`. Changing it replaces the resource.

## Import

Import using `Vlan1` as the ID:

```shell
terraform import rtl930x_rip_network_interface.vlan1 Vlan1
```
