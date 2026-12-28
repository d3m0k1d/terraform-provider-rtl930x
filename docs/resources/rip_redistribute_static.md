---
page_title: "rtl930x_rip_redistribute_static Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages redistribution of static routes into the RIP process.
---

# Resource: rtl930x_rip_redistribute_static

Manages static-route redistribution into RIP, either as `redistribute static` or with a tested metric from 0 through 16. Create requires a separate `rtl930x_rip_process` resource and refuses to take over an existing setting. Destroy removes the source statement; a metric-bearing form uses the source-level inverse `no redistribute static`.

This setting can advertise static routes when RIP is enabled on interfaces. Review the routing impact before applying. Metric-bearing static redistribution must be the sole Terraform owner of the static source because the firmware's inverse removes the source statement as a whole. Route maps and metrics on other sources are not managed.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_redistribute_static" "static" {
  metric     = 7
  depends_on = [rtl930x_rip_process.global]
}
```

## Argument Reference

* `metric` (Optional, Integer) — redistribution metric from `0` through `16`. Omit it for bare `redistribute static`.

## Import

Import bare redistribution using `static`, or metric-bearing redistribution using `static|metric|VALUE`:

```shell
terraform import rtl930x_rip_redistribute_static.static static
terraform import rtl930x_rip_redistribute_static.metric 'static|metric|7'
```
