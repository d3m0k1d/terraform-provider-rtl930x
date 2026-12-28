---
page_title: "rtl930x_rip_timers Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the tested RIP basic timer triplet.
---

# Resource: rtl930x_rip_timers

Manages one exact `timers basic UPDATE TIMEOUT GARBAGE` statement in an existing RIP process. Each timer must be at least 5 seconds; the resource does not enforce ordering between the values. The firmware help reports an upper bound of 2147483647 seconds for each value. Create refuses to take over an existing timer setting, and delete uses `no timers basic` after exact readback.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_timers" "global" {
  update  = 31
  timeout = 181
  garbage = 121

  depends_on = [rtl930x_rip_process.global]
}
```

## Argument Reference

- `update` (Required) — update interval in seconds; 5–2147483647.
- `timeout` (Required) — route timeout interval in seconds; 5–2147483647.
- `garbage` (Required) — garbage collection interval in seconds; 5–2147483647.

## Import

Import using `UPDATE|TIMEOUT|GARBAGE`, for example `31|181|121`.

```shell
terraform import rtl930x_rip_timers.global 31\|181\|121
```
