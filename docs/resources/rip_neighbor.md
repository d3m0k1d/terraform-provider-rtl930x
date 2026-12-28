---
page_title: "rtl930x_rip_neighbor Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages one exact IPv4 neighbor statement in the global RIP process.
---

# Resource: rtl930x_rip_neighbor

Manages one `neighbor <IPv4 address>` statement in an existing RIP process. The exact command, running-config readback, and `no neighbor <IPv4 address>` inverse were verified on the tested firmware. Configuring a neighbor can cause RIP updates to be sent to that peer; check reachability and routing impact before applying.

Declare [`rtl930x_rip_process`](rip_process.md) and make this resource depend on it. The resource does not configure a local interface or enable RIP on any port.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_neighbor" "peer" {
  address    = "192.0.2.1"
  depends_on = [rtl930x_rip_process.global]
}
```

## Argument Reference

- `address` (Required, String) Canonical IPv4 address of the neighbor. Changing it replaces the resource.

## Import

Import using the neighbor IPv4 address:

```shell
terraform import rtl930x_rip_neighbor.peer '192.0.2.1'
```
