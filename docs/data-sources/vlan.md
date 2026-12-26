---
page_title: "rtl930x_vlan Data Source - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Looks up a VLAN by ID.
---

# Data Source: rtl930x_vlan

Looks up an existing VLAN by ID.

## Example Usage

```terraform
data "rtl930x_vlan" "users" {
  id = 50
}

output "users_vlan_name" {
  value = data.rtl930x_vlan.users.name
}
```

## Argument Reference

- `id` (Required, Number) VLAN ID to look up, from 1 through 4094.

## Attribute Reference

- `name` (String) Current VLAN name read from the switch.
