---
page_title: "rtl930x_ospf_network Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages an IPv4 network-to-area statement in an OSPF process.
---

# Resource: rtl930x_ospf_network

Manages one IPv4 network statement and its area assignment inside an OSPF process. It does not configure router ID, timers, redistribution, authentication, or OSPF interface settings. Removing the last statement does not remove the OSPF process container.

## Example Usage

```terraform
resource "rtl930x_ospf_network" "users" {
  process_id = 1
  network    = "192.0.2.0/24"
  area       = "0"
}
```

## Argument Reference

- `process_id` (Required, Number) OSPF process ID from 1 through 65535.
- `network` (Required, String) Canonical IPv4 network prefix.
- `area` (Required, String) OSPF area as a decimal 32-bit ID or canonical dotted IPv4 value, for example `0` or `0.0.0.1`.

Changing any argument replaces the resource. Create refuses to overwrite an existing statement; refresh reports area drift rather than silently changing it.

## Import

Import using `PROCESS_ID|NETWORK|AREA`:

```shell
terraform import rtl930x_ospf_network.users '1|192.0.2.0/24|0'
```

The provider uses the firmware CLI `router ospf PROCESS_ID` followed by `network NETWORK area AREA`; deletion uses `no network NETWORK`. This network statement does not guarantee OSPF neighbors or route exchange; configure and validate the rest of the OSPF design separately.
