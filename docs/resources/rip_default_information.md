---
page_title: "rtl930x_rip_default_information Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages RIP default-route origination.
---

# Resource: rtl930x_rip_default_information

Manages the exact process-level `default-information originate` statement. This can advertise a default route once RIP is active; review the routing impact before applying. Create refuses to take over an existing statement.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_default_information" "global" {
  depends_on = [rtl930x_rip_process.global]
}
```

## Argument Reference

This resource has no arguments.

## Import

Import using the ID `originate`:

```shell
terraform import rtl930x_rip_default_information.global originate
```
