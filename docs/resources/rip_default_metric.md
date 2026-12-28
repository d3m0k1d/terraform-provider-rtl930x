---
page_title: "rtl930x_rip_default_metric Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the firmware-verified global RIP default metric.
---

# Resource: rtl930x_rip_default_metric

Manages the global RIP `default-metric` value used for redistributed routes. The exact supported range is 1–16. Create refuses to take over an already configured metric; import adopts a metric only when the running-config value matches. Delete uses the firmware-tested `no default-metric` inverse and preserves the separately managed RIP process.

Declare [`rtl930x_rip_process`](rip_process.md) and make this resource depend on it. The default metric does not itself configure redistribution. Review routing effects before applying it.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_default_metric" "redistributed" {
  metric     = 7
  depends_on = [rtl930x_rip_process.global]
}
```

## Argument Reference

- `metric` (Required, Number) RIP default metric from 1 through 16. Changing it replaces the resource.

## Import

Import the exact configured metric using its decimal value:

```shell
terraform import rtl930x_rip_default_metric.redistributed 7
```
