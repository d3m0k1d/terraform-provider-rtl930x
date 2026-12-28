---
page_title: "rtl930x_rip_passive_interface Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the firmware-tested RIP passive-interface statement for Vlan1.
---

# Resource: rtl930x_rip_passive_interface

Manages the exact RIP `passive-interface vlan 1` setting. The switch renders it as `passive-interface Vlan1`; the verified inverse is `no passive-interface vlan 1`. The RIP process must be managed separately and this resource should depend on it.

Only `Vlan1` has an exact tested lifecycle. Other VLANs, tunnels, loopbacks, and interface-name forms are not managed. A passive interface does not send RIP updates on that interface; review the operational impact before applying it.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_passive_interface" "vlan1" {
  interface  = "Vlan1"
  depends_on = [rtl930x_rip_process.global]
}
```

## Argument Reference

- `interface` (Required, String) The exact tested interface name `Vlan1`.

Changing the argument replaces the resource.

## Import

Import using `Vlan1`:

```shell
terraform import rtl930x_rip_passive_interface.vlan1 Vlan1
```
