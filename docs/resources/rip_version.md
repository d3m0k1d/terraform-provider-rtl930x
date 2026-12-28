---
page_title: "rtl930x_rip_version Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the firmware-verified explicit RIP version 1 setting.
---

# Resource: rtl930x_rip_version

Manages the explicit RIP `version 1` setting. The tested firmware omits `version 2` from running-config, so version 2 cannot be distinguished from the default and is not managed by this resource. Create refuses an existing explicit version; import adopts only version 1. Delete uses the verified `no version` inverse and preserves the RIP process.

Declare [`rtl930x_rip_process`](rip_process.md) and make this resource depend on it.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_version" "explicit" {
  version    = 1
  depends_on = [rtl930x_rip_process.global]
}
```

## Argument Reference

- `version` (Required, Number) Only explicit version `1` is supported. Changing it replaces the resource.

## Import

Import an explicit version 1 setting using ID `1`:

```shell
terraform import rtl930x_rip_version.explicit 1
```
