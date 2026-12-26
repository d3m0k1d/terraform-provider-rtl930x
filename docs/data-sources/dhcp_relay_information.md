---
page_title: "rtl930x_dhcp_relay_information Data Source - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Reads DHCP relay Option 82 status.
---

# Data Source: rtl930x_dhcp_relay_information

Reads the DHCP server-side and relay-side Option 82 status. This data source does not change switch configuration and does not indicate whether the DHCP server or relay service itself is enabled.

## Example Usage

```terraform
data "rtl930x_dhcp_relay_information" "current" {}

output "relay_option82_enabled" {
  value = data.rtl930x_dhcp_relay_information.current.relay_option_enabled
}
```

## Attribute Reference

- `server_option_enabled` (Boolean) Whether the server relay Option 82 flag is enabled.
- `relay_option_enabled` (Boolean) Whether the relay-side Option 82 flag is enabled.
