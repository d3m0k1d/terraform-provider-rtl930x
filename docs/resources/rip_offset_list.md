---
page_title: "rtl930x_rip_offset_list Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages one process-wide or Vlan1-scoped RIP metric offset for an externally managed ACL.
---

# Resource: rtl930x_rip_offset_list

Manages one exact RIP offset-list statement, either process-wide or scoped to the lifecycle-tested `Vlan1`. The RIP process must already exist. The referenced ACL is external: this resource does not create it, inspect its rules, or verify that it exists. Other interface scopes are not managed.

Both directions may be configured as separate resources for the same ACL. Process-level metric values from 0 through 16 and Vlan1-scoped values 0, 7, and 16 have exact live readback and inverse evidence.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_offset_list" "inbound" {
  access_list = "RIP_FILTER"
  direction   = "in"
  metric      = 7

  depends_on = [rtl930x_rip_process.global]
}
```

## Argument Reference

- `access_list` (Required, String) Name of an externally managed ACL.
- `direction` (Required, String) `in` or `out`.
- `metric` (Required, Number) Offset value from 0 through 16.
- `interface` (Optional, String) Exact tested interface scope `Vlan1`; omit for a process-level reference.

## Import

Import using `ACCESS_LIST|DIRECTION|METRIC`, appending `|Vlan1` for the tested interface-scoped form:

```shell
terraform import rtl930x_rip_offset_list.inbound RIP_FILTER\|in\|7
```

Other interface scopes, prefix-list references, and ACL management are not included.
