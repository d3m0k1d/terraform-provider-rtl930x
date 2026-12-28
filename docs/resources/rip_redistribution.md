---
page_title: "rtl930x_rip_redistribution Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Redistributes one firmware-tested source into the global RIP process.
---

# Resource: rtl930x_rip_redistribution

Manages one exact RIP redistribution statement for BGP, kernel, IS-IS, or an OSPF process. It requires an existing [`rtl930x_rip_process`](rip_process.md); use `depends_on` so this setting is removed before the process.

Redistribution can advertise selected routes when RIP is enabled on interfaces. Review the routing impact before applying. This resource supports metric values from 0 through 16; route-map options are not managed. Guarded help accepts a `route-map` name after a redistribution source, but the corresponding `no redistribute ... route-map ?` help is unrecognized, and global `route-map ... permit ...` creation help is also unrecognized. Since an exact route-map inverse and route-map lifecycle are unavailable, no route-map form is configured or supported. Metric-bearing forms are removed with a source-level inverse, so this resource must be the sole owner of its selected source.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}

resource "rtl930x_rip_redistribution" "ospf" {
  source     = "ospf"
  process_id = 65000
  metric     = 7
  depends_on = [rtl930x_rip_process.global]
}
```

For `bgp`, `kernel`, or `isis`, set `source` and omit `process_id`.

## Argument Reference

- `source` (Required, String) Exact tested source: `bgp`, `kernel`, `isis`, or `ospf`.
- `process_id` (Optional, Integer) OSPF process ID from 1 through 65535. Required only when `source` is `ospf`.
- `metric` (Optional, Integer) Redistribution metric from 0 through 16.

Changing either argument replaces the resource.

## Import

Import bare BGP, kernel, or IS-IS using the source name; import their metric form using `SOURCE|metric|VALUE`. Import bare OSPF using `ospf|PROCESS_ID`, or metric-bearing OSPF using `ospf|PROCESS_ID|metric|VALUE`:

```shell
terraform import rtl930x_rip_redistribution.bgp bgp
terraform import rtl930x_rip_redistribution.kernel kernel
terraform import rtl930x_rip_redistribution.isis isis
terraform import rtl930x_rip_redistribution.ospf 'ospf|65000'
terraform import rtl930x_rip_redistribution.bgp_metric 'bgp|metric|7'
terraform import rtl930x_rip_redistribution.ospf_metric 'ospf|65000|metric|7'
```
