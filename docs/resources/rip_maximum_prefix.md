---
page_title: "rtl930x_rip_maximum_prefix Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the tested RIP maximum-prefix limit and warning percentage.
---

# Resource: rtl930x_rip_maximum_prefix

Manages the tested `maximum-prefix MAXIMUM` form (firmware-default warning threshold) or `maximum-prefix MAXIMUM WARNING_PERCENT` form in an existing RIP process. Create refuses to take over an existing setting; delete uses `no maximum-prefix` after exact readback.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_maximum_prefix" "global" {
  maximum        = 1000
  # Omit to use the firmware default warning threshold.
  warning_percent = 80

  depends_on = [rtl930x_rip_process.global]
}
```

## Argument Reference

- `maximum` (Required) — maximum number of RIP routes; 1–65535.
- `warning_percent` (Optional) — warning threshold percentage; 1–100. Omit to use the firmware default.

## Import

Import using `MAXIMUM` for the firmware-default warning threshold, or `MAXIMUM|WARNING_PERCENT` for an explicit threshold; for example `1000` or `1000|80`.

```shell
terraform import rtl930x_rip_maximum_prefix.global 1000
```
