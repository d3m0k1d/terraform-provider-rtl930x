---
page_title: "rtl930x_ethernet_port_mode Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the access, hybrid, or trunk mode of one Ethernet port.
---

# Resource: rtl930x_ethernet_port_mode

Manages the configured switchport mode of one physical Ethernet port. It does not manage VLAN membership, native VLAN, administrative state, or interface description.

## Example Usage

```terraform
resource "rtl930x_ethernet_port_mode" "uplink" {
  port = 5
  mode = "trunk"
}
```

## Argument Reference

- `port` (Required, Number) Physical port number, from 1 through 65535.
- `mode` (Required, String) One of `access`, `hybrid`, or `trunk`.

Both arguments require replacement when changed. Creation refuses to overwrite an existing explicit mode. Read reports external mode drift, and destroy removes the setting only when the current mode matches Terraform state.

## Import

Import using `PORT|MODE`:

```shell
terraform import rtl930x_ethernet_port_mode.uplink '5|trunk'
```

The provider uses `interface ethernet 1/0/PORT` and `switchport mode MODE`; destroy uses `no switchport mode`. The lifecycle was tested on physical port 5 and restored to its prior configuration. No other physical port is part of that test.
