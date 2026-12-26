---
page_title: "rtl930x_dhcp_relay_option82 Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the DHCP relay-side Option 82 flag.
---

# Resource: rtl930x_dhcp_relay_option82

Manages only the relay-side DHCP Option 82 information flag. This resource does not enable the DHCP server or relay service and does not configure a relay destination.

## Example Usage

```terraform
resource "rtl930x_dhcp_relay_option82" "relay" {
  enabled = true
}
```

## Argument Reference

- `enabled` (Required, Boolean) Whether to insert relay information option 82 on the DHCP relay side.

## Import

Import the existing enabled setting with the literal ID `option-82`:

```shell
terraform import rtl930x_dhcp_relay_option82.relay option-82
```

Destroying this resource disables the relay-side flag. Review the impact on relayed clients before changing or destroying this device-wide setting.
