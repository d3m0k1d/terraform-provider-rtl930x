---
page_title: "rtl930x_rip_route Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages one tested debugging-purpose route advertisement in a RIP process.
---

# Resource: rtl930x_rip_route

Manages one exact `route <prefix>` statement inside an existing RIP process. Firmware describes this command as a debugging-purpose static route advertisement. It can advertise the configured prefix to RIP peers; use it only when that effect is intentional. Lifecycle support is limited to the exact canonical IPv4 prefix form verified by readback and inverse on the tested firmware.

Declare `rtl930x_rip_process` separately and use `depends_on` so the RIP process is created first and removed last.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_route" "debug_advertisement" {
  prefix = "192.0.2.0/24"

  depends_on = [rtl930x_rip_process.global]
}
```

## Argument Reference

- `prefix` (Required, String) Canonical IPv4 prefix to advertise, for example `192.0.2.0/24`. Host prefixes such as `192.0.2.1/32` are valid; noncanonical prefixes and IPv6 are rejected.

## Import

Import by canonical IPv4 prefix:

```shell
terraform import rtl930x_rip_route.debug_advertisement 192.0.2.0/24
```
