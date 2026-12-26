---
page_title: "rtl930x_dhcp_server Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the global DHCP server service activation.
---

# Resource: rtl930x_dhcp_server

Manages the global DHCP service configuration represented by the running-config line `service dhcp`. It does not configure address pools, exclusions, DHCP relay destinations, or Option 82.

## Example Usage

```terraform
resource "rtl930x_dhcp_server" "service" {
  enabled = true
}
```

## Argument Reference

- `enabled` (Required, Boolean) Whether the global DHCP service is enabled.

## Import

Import an already-enabled global service using the literal ID `service-dhcp`:

```shell
terraform import rtl930x_dhcp_server.service service-dhcp
```

Destroying this resource disables the global DHCP service. The enable line `service dhcp` was confirmed from running-config after the user enabled the feature in the web UI. The user also independently confirmed that `no service dhcp` works on their firmware. Terraform CLI lifecycle testing was performed against a local SSH fixture; the assistant did not execute either command on the physical switch. Check pools, exclusions, and client impact before applying a DHCP server change.
