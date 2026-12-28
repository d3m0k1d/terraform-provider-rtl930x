---
page_title: "rtl930x_rip_network Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages one firmware-verified canonical IPv4 prefix statement in the global RIP process.
---

# Resource: rtl930x_rip_network

Manages one exact `network <IPv4-prefix>` statement inside an existing global RIP process. The provider verifies the command's running-config readback and removes the statement with its exact `no network <IPv4-prefix>` inverse. Create refuses to take over an existing matching statement. This resource remains prefix-only; the separately lifecycle-tested `Vlan1` interface form is managed by [`rtl930x_rip_network_interface`](rip_network_interface.md). Other interface-name forms are not managed.

Declare [`rtl930x_rip_process`](rip_process.md) separately and use `depends_on`. The process resource refuses deletion while any RIP settings remain. Prefix statements can affect which connected networks participate in RIP; review broad prefixes such as `0.0.0.0/0` carefully before applying.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_network" "test_net" {
  prefix     = "192.0.2.0/24"
  depends_on = [rtl930x_rip_process.global]
}
```

## Argument Reference

- `prefix` (Required, String) Canonical, network-aligned IPv4 prefix. Changing it replaces the resource.

## Import

Import using the canonical IPv4 prefix as the ID:

```shell
terraform import rtl930x_rip_network.test_net '192.0.2.0/24'
```
