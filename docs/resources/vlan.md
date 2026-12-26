---
page_title: "rtl930x_vlan Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages a VLAN on an RTL930x-compatible switch.
---

# Resource: rtl930x_vlan

Manages a VLAN ID and name.

## Example Usage

```terraform
resource "rtl930x_vlan" "users" {
  id   = 50
  name = "USERS"
}
```

## Argument Reference

- `id` (Required, Number) VLAN ID from 1 through 4094. Changing this value forces replacement. VLAN 1 is reserved and cannot be deleted by this provider.
- `name` (Required, String) VLAN name. The provider accepts ASCII letters, digits, underscores, and hyphens, up to 64 characters.

## Import

Import by VLAN ID:

```shell
terraform import rtl930x_vlan.users 50
```

Refresh reads the current name by ID. Updates and deletion compare the current name with Terraform state and refuse to proceed when the VLAN was changed externally. Deleting a VLAN with an associated VLAN interface can fail on the switch; the provider verifies deletion and reports an error instead of silently dropping the resource from state.
