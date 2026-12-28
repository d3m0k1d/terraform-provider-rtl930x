---
page_title: "rtl930x_rip_redistribute_connected Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages redistribution of connected routes into the RIP process.
---

# Resource: rtl930x_rip_redistribute_connected

Manages connected-route redistribution into RIP, either as `redistribute connected` or with a tested metric from 0 through 16. Create requires a separate `rtl930x_rip_process` resource and refuses to take over an existing setting. Destroy removes only the connected redistribution statement; on this firmware, removing a metric-bearing form uses the source-level inverse `no redistribute connected`.

This setting can advertise connected routes when RIP is enabled on interfaces. Review the routing impact before applying. Metric-bearing connected redistribution must be the sole Terraform owner of the connected source because the firmware's inverse removes the source statement as a whole. Route maps and metrics for other sources are not managed.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_redistribute_connected" "connected" {
  metric     = 7
  depends_on = [rtl930x_rip_process.global]
}
```

## Argument Reference

* `metric` (Optional, Integer) — redistribution metric, from `0` through `16`. Omit it for bare `redistribute connected`.

## Import

Import bare redistribution using `connected`, or metric-bearing redistribution using `connected|metric|VALUE`:

```shell
terraform import rtl930x_rip_redistribute_connected.connected connected
terraform import rtl930x_rip_redistribute_connected.metric 'connected|metric|7'
```
