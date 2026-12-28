---
page_title: "rtl930x_rip_receive_buffer_size Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the tested RIP UDP receive buffer size.
---

# Resource: rtl930x_rip_receive_buffer_size

Manages the exact process-level RIP command `recv-buffer-size BYTES`. The tested firmware accepts values from 8192 through 2147483647 bytes. The RIP process must already exist.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_receive_buffer_size" "global" {
  bytes = 8192

  depends_on = [rtl930x_rip_process.global]
}
```

## Argument Reference

- `bytes` (Required, Integer) UDP receive buffer size, from 8192 through 2147483647.

Changing `bytes` requires replacement. Create refuses to take over an existing setting.

## Import

Import using the decimal byte value:

```shell
terraform import rtl930x_rip_receive_buffer_size.global 8192
```
