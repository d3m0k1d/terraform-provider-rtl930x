---
page_title: "rtl930x_radius_server_dead_time Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the exact lifecycle-verified global RADIUS dead-time setting.
---

# Resource: rtl930x_radius_server_dead_time

Manages only the exact lifecycle-verified global setting `radius-server dead-time 1`, with inverse `no radius-server dead-time`. Only one minute has exact readback and cleanup evidence; other values advertised by firmware help are not supported.

This resource does not configure RADIUS hosts, shared secrets, or 802.1X interface controls.

## Example Usage

```terraform
resource "rtl930x_radius_server_dead_time" "tested" {
  minutes = 1
}
```

## Argument Reference

- `minutes` (Required, Number) Must be `1`, the only lifecycle-verified value.

## Import

Import the exact setting with ID `1`:

```shell
terraform import rtl930x_radius_server_dead_time.tested 1
```
