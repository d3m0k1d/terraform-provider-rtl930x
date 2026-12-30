---
page_title: "rtl930x_radius_server_retransmit Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the exact lifecycle-verified global RADIUS retransmit setting.
---

# Resource: rtl930x_radius_server_retransmit

Manages the global RADIUS retransmit count only in the exact tested form `radius-server retransmit 2`. The guarded lifecycle verified running-config readback, the inverse `no radius-server retransmit`, cleanup, and absence. Although firmware help advertises other values, they are not lifecycle-verified and are not supported by this resource.

This resource does not configure RADIUS hosts, shared secrets, or 802.1X interface controls.

## Example Usage

```terraform
resource "rtl930x_radius_server_retransmit" "tested" {
  retransmit_count = 2
}
```

## Argument Reference

- `retransmit_count` (Required, Number) Must be `2`, the only lifecycle-verified value.

## Import

Import the exact setting with ID `2`:

```shell
terraform import rtl930x_radius_server_retransmit.tested 2
```
