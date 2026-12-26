---
page_title: "rtl930x_vlan_ipv4 Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the primary IPv4 address on a VLAN interface.
---

# Resource: rtl930x_vlan_ipv4

Manages the primary IPv4 address on an existing VLAN interface. It does not create or delete the VLAN itself.

## Example Usage

```terraform
resource "rtl930x_vlan" "users" {
  id   = 50
  name = "USERS"
}

resource "rtl930x_vlan_ipv4" "users" {
  vlan_id = rtl930x_vlan.users.id
  cidr    = "192.0.2.1/24"
}
```

## Argument Reference

- `vlan_id` (Required, Number) Existing VLAN ID from 1 through 4094. Changing this value forces replacement.
- `cidr` (Required, String) Canonical IPv4 address and prefix length, such as `192.0.2.1/24`.

## Import

Import by VLAN ID; refresh reads the configured address:

```shell
terraform import rtl930x_vlan_ipv4.users 50
```

Creation refuses to overwrite an address already configured on the interface. Deletion removes the primary IPv4 address but leaves the VLAN interface and other interface settings intact.

> **Warning:** Changing or removing the management VLAN address can disconnect SSH and interrupt Terraform. Use this resource for a management interface only when an independent recovery path is available.
