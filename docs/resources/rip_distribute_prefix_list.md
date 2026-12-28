---
page_title: "rtl930x_rip_distribute_prefix_list Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages one process-wide or exact lifecycle-tested `Vlan1` RIP distribute-list reference to an external prefix list.
---

# Resource: rtl930x_rip_distribute_prefix_list

Manages one exact process-level or `Vlan1` RIP prefix-list reference:

```text
distribute-list prefix PREFIX_LIST in
distribute-list prefix PREFIX_LIST out
distribute-list prefix PREFIX_LIST in Vlan1
distribute-list prefix PREFIX_LIST out Vlan1
```

The RIP process must already exist. The referenced prefix list is externally managed: this resource does not create it, inspect its entries, or verify its existence. The `in` and `out` directions can be managed as separate resources for the same name and scope. The interface scope is limited to the exact lifecycle-tested `Vlan1` form; other interfaces are not supported.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_distribute_prefix_list" "inbound" {
  prefix_list = "RIP_IN_FILTER"
  direction   = "in"

  depends_on = [rtl930x_rip_process.global]
}
```

## Argument Reference

- `prefix_list` (Required, String) Name of an externally managed prefix list. Its existence and contents are not checked.
- `direction` (Required, String) Filter direction: `in` or `out`.
- `interface` (Optional, String) Interface scope. Only `Vlan1` is supported when set; omit for process-level reference.

All three arguments require replacement when changed. Create refuses to take over an already configured exact reference.

## Import

Import with `PREFIX_LIST|in` or `PREFIX_LIST|out`; append `|Vlan1` for the tested interface scope:

```shell
terraform import rtl930x_rip_distribute_prefix_list.inbound RIP_IN_FILTER\|in
terraform import rtl930x_rip_distribute_prefix_list.vlan1_in RIP_IN_FILTER\|in\|Vlan1
```
