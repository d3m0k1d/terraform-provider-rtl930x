---
page_title: "RTL930x Provider"
subcategory: ""
description: |-
  Configure the Terraform provider for an RTL930x-compatible switch.
---

# RTL930x Provider

The RTL930x provider manages VLAN and selected IPv4/DHCP settings on a switch through its SSH CLI.

```terraform
terraform {
  required_providers {
    rtl930x = {
      source  = "d3m0k1d/rtl930x"
      version = "~> 0.0"
    }
  }
}

provider "rtl930x" {
  hostname = var.switch_hostname
  username = var.switch_username
  password = var.switch_password
  port     = 22 # optional; this is the default
}

variable "switch_hostname" { type = string }
variable "switch_username" { type = string }
variable "switch_password" {
  type      = string
  sensitive = true
}
```

## Provider Configuration

- `hostname` (Required, String) Switch hostname or IP address.
- `username` (Required, String) SSH username.
- `password` (Required, String, Sensitive) SSH password. Terraform redacts it in normal output.
- `port` (Optional, Number) SSH port, from 1 through 65535. Defaults to `22`; use a non-default port for local SSH fixtures or custom switch setups.

Do not store switch credentials in source control; use a sensitive Terraform variable or an environment-backed secret.

## Resources

- [`rtl930x_vlan`](resources/vlan.md)
- [`rtl930x_vlan_ipv4`](resources/vlan_ipv4.md)
- [`rtl930x_dhcp_pool`](resources/dhcp_pool.md)
- [`rtl930x_dhcp_server`](resources/dhcp_server.md)
- [`rtl930x_dhcp_excluded_address`](resources/dhcp_excluded_address.md)
- [`rtl930x_dhcp_relay_option82`](resources/dhcp_relay_option82.md)

## Data Sources

- [`rtl930x_vlan`](data-sources/vlan.md)
- [`rtl930x_dhcp_relay_information`](data-sources/dhcp_relay_information.md)

## Important Limitations

The provider can manage the global DHCP service line, but relay destinations and broader relay configuration are not managed. Do not infer relay activation from managing a pool or Option 82. The global DHCP server resource lifecycle was verified against a local SSH fixture; the user separately confirmed that the disable command works on their firmware, though the assistant did not execute it on the physical switch. The management address is especially sensitive: changing its VLAN interface address can interrupt SSH access. Validate plans and use an independent recovery path before applying network changes.

The provider has been tested against one switch firmware. The implementation serializes SSH operations by hostname and port within a single provider process; it cannot coordinate separate Terraform processes or external CLI sessions.
