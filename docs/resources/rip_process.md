---
page_title: "rtl930x_rip_process Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the global RIP process lifecycle.
---

# Resource: rtl930x_rip_process

Manages the global `router rip` process. Create refuses to take over an existing process; import can adopt the process. Refresh tracks whether the process exists. Delete refuses to remove the process while it contains RIP network statements or other settings.

Interface-level support is limited to the exact lifecycle-tested forms on `Vlan1`: send/receive versions, packet controls, split-horizon disable, Cisco-compatible authentication, MD5/text authentication mode, a sensitive authentication string, key-chain name binding (tested with an empty key ID; not proof of working key authentication), aggregate-address prefixes `/23`, `/24`, `/25`, `/26`, or `/30`, and ACL/prefix-list distribute references and offset-list references. Offset-list interface forms were verified for `in`/`out` at metrics 0, 7, and 16. Firmware rejects key-string configuration, so full key-chain/key-string authentication remains unsupported. Other interfaces and untested prefix-list forms are unsupported.

[`rtl930x_rip_route`](rip_route.md) manages the exact lifecycle-tested `route <prefix>` form. Firmware labels it debugging-purpose static route advertisement; it may advertise the configured prefix to peers, so manage it only when intentional.

Use [`rtl930x_rip_network`](rip_network.md) for exact IPv4 prefix network statements and [`rtl930x_rip_network_interface`](rip_network_interface.md) for the exact lifecycle-tested `network Vlan1` statement, [`rtl930x_rip_neighbor`](rip_neighbor.md) for an IPv4 peer, [`rtl930x_rip_passive_interface`](rip_passive_interface.md) for the tested `Vlan1` passive setting, [`rtl930x_rip_distribute_list`](rip_distribute_list.md) for process-level or tested `Vlan1` references to externally managed ACLs, [`rtl930x_rip_distribute_prefix_list`](rip_distribute_prefix_list.md) for process-level or tested `Vlan1` references to externally managed prefix lists, [`rtl930x_rip_offset_list`](rip_offset_list.md) for process-level or tested `Vlan1` ACL offset statements, and [`rtl930x_rip_prefix_list_entry`](rip_prefix_list_entry.md) for exact tested permit/deny entries in a dedicated prefix list (firmware sequence 5 plus tested permit sequences 10 and 20; includes permit `ge 25`, `ge 26`, `ge 27`, `ge 28`, `ge 29`, `ge 30`, `ge 31`, and `le 25`, `le 26`, `le 27`, deny `ge 25` and `le 28`, and permit `ge 25 le 28` only). The list-reference resources do not manage or verify referenced ACL/prefix-list contents or existence; other interface scopes are not managed. Connected, static, BGP, kernel, IS-IS, and OSPF redistribution resources support verified metrics from 0 through 16; firmware uses source-level inverses for metric-bearing forms, so each resource must be the sole owner of its source. Route-map options are not managed. [`rtl930x_rip_timers`](rip_timers.md) manages the tested three-value `timers basic` form, [`rtl930x_rip_receive_buffer_size`](rip_receive_buffer_size.md) manages the tested UDP receive buffer range (8192–2147483647 bytes), [`rtl930x_rip_maximum_prefix`](rip_maximum_prefix.md) manages tested explicit-warning and firmware-default `maximum-prefix` forms, and [`rtl930x_rip_distance`](rip_distance.md) manages tested process-wide and source-prefix distance forms. [`rtl930x_rip_default_information`](rip_default_information.md) manages exact `default-information originate`, which may advertise a default route when RIP is active. Other resources manage global default metric and explicit version 1, tested `Vlan1` send/receive versions, and selected Vlan1 packet, split-horizon, Cisco-compatible authentication, MD5/text mode selectors, and aggregate-address settings. [`rtl930x_rip_key_chain_key`](rip_key_chain_key.md) manages only an empty key identifier in a dedicated key chain; it does not set a secret and does not enable authentication. Declare dependencies so process-scoped resources are destroyed before the process. Other passive-interface names, complete key-chain authentication/key material, unverified aggregate masks, ACL-qualified distance forms, and route-map options are not managed. Authentication selectors do not set key material; the sensitive authentication string resource is limited to the exact Vlan1 form. It does not configure or change physical ports.

## Example Usage

```terraform
resource "rtl930x_rip_process" "global" {}
```

## Argument Reference

This resource has no arguments.

## Import

Import the global RIP process using the ID `rip`:

```shell
terraform import rtl930x_rip_process.global rip
```
