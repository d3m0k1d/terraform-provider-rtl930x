---
page_title: "rtl930x_rip_distance Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the tested process-wide RIP administrative distance.
---

# Resource: rtl930x_rip_distance

Manages one exact `distance VALUE` or `distance VALUE SOURCE_PREFIX` form in an existing RIP process. Values are 1–255; source prefixes must be canonical IPv4 prefixes. ACL-qualified forms are not managed: guarded help accepts an ACL name after a source prefix, but inverse candidates `no distance SOURCE_PREFIX ACL_NAME ?`, `no distance VALUE SOURCE_PREFIX ?`, and `no distance VALUE SOURCE_PREFIX ACL_NAME ?` are rejected as unrecognized commands. The available `no distance SOURCE_PREFIX` form does not identify the ACL qualifier. No ACL-qualified lifecycle write was attempted because exact cleanup and ownership cannot be proven. Create refuses to take over an existing distance statement, and delete uses the matching `no distance` inverse after exact readback.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_distance" "global" {
  value         = 100
  source_prefix = "192.0.2.0/24"
  depends_on    = [rtl930x_rip_process.global]
}
```

## Argument Reference

- `value` (Required) — RIP administrative distance; 1–255.
- `source_prefix` (Optional) — canonical IPv4 source prefix for a source-specific distance. Omit for process-wide distance. ACL-qualified forms are unsupported.

## Import

Import using `VALUE` for process-wide distance or `VALUE|SOURCE_PREFIX` for source-specific distance, for example `100` or `100|192.0.2.0/24`.

```shell
terraform import rtl930x_rip_distance.global 100
```
