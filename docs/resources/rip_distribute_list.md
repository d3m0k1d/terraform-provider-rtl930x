---
page_title: "rtl930x_rip_distribute_list Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages one process-level or Vlan1-scoped RIP distribute-list reference to an external ACL.
---

# Resource: rtl930x_rip_distribute_list

Manages one exact process-level or `Vlan1`-scoped RIP ACL filter statement:

```text
distribute-list ACCESS_LIST in
distribute-list ACCESS_LIST out
distribute-list ACCESS_LIST in Vlan1
distribute-list ACCESS_LIST out Vlan1
```

The provider only manages the RIP process reference. It does not create, modify, import, or delete the named ACL, and this resource does not verify that the ACL exists or inspect its rules. Manage ACL contents separately and coordinate dependencies as needed. The same ACL name can have both directions configured within a scope; each direction is a separate resource. Interface scope is limited to the exact lifecycle-tested `Vlan1` form. Other interfaces and prefix-list references are not supported.

The RIP process must exist before this resource is created. Add `depends_on` when Terraform cannot infer the process dependency. Create refuses to take over an existing statement. The tested firmware inverse is the exact statement prefixed with `no `.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_distribute_list" "outbound" {
  access_list = "RIP_OUT_FILTER"
  direction   = "out"

  depends_on = [rtl930x_rip_process.global]
}

resource "rtl930x_rip_distribute_list" "vlan1_inbound" {
  access_list = "RIP_IN_FILTER"
  direction   = "in"
  interface   = "Vlan1"

  depends_on = [rtl930x_rip_process.global]
}
```

`RIP_OUT_FILTER` must be managed separately. The live test verified the RIP reference syntax/readback/inverse without creating or changing an ACL, so review the external ACL before applying this resource.

## Argument Reference

- `access_list` (Required, String) ACL name matching `[A-Za-z0-9_.-]{1,64}`. The reserved name `prefix` is not accepted.
- `direction` (Required, String) `in` or `out`.
- `interface` (Optional, String) Omit for a process-level reference; the only supported value is `Vlan1`.

The firmware canonicalizes the accepted `vlan 1` CLI spelling to `Vlan1` in running-config. Both directions were lifecycle-tested with exact readback and matching `no distribute-list ... Vlan1` inverse. The ACL itself is external and is not modified.

## Import

Import process-level references using `ACCESS_LIST|DIRECTION`, or the tested interface-scoped reference using `ACCESS_LIST|DIRECTION|Vlan1`:

```shell
terraform import rtl930x_rip_distribute_list.outbound RIP_OUT_FILTER|out
terraform import rtl930x_rip_distribute_list.vlan1_inbound RIP_IN_FILTER|in|Vlan1
```
