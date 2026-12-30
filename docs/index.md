---
page_title: "RTL930x Provider"
subcategory: ""
description: |-
  Configure the Terraform provider for an RTL930x-compatible switch.
---

# RTL930x Provider

The RTL930x provider manages VLAN and selected IPv4/DHCP settings on a switch through its SSH CLI.

```terraform
terraform {
  required_providers {
    rtl930x = {
      source  = "d3m0k1d/rtl930x"
      version = "~> 0.2.1"
    }
  }
}

provider "rtl930x" {
  hostname = var.switch_hostname
  username = var.switch_username
  password = var.switch_password
  port     = 22 # optional; this is the default
}

variable "switch_hostname" { type = string }
variable "switch_username" { type = string }
variable "switch_password" {
  type      = string
  sensitive = true
}
```

## Provider Configuration

- `hostname` (Required, String) Switch hostname or IP address.
- `username` (Required, String) SSH username.
- `password` (Required, String, Sensitive) SSH password. Terraform redacts it in normal output.
- `port` (Optional, Number) SSH port, from 1 through 65535. Defaults to `22`; use a non-default port for local SSH fixtures or custom switch setups.

Do not store switch credentials in source control; use a sensitive Terraform variable or an environment-backed secret.

## Resources

- [`rtl930x_vlan`](resources/vlan.md)
- [`rtl930x_vlan_ipv4`](resources/vlan_ipv4.md)
- [`rtl930x_dhcp_pool`](resources/dhcp_pool.md)
- [`rtl930x_dhcp_server`](resources/dhcp_server.md)
- [`rtl930x_static_route`](resources/static_route.md)
- [`rtl930x_ethernet_port_mode`](resources/ethernet_port_mode.md)
- [`rtl930x_ethernet_port_access_vlan`](resources/ethernet_port_access_vlan.md)
- [`rtl930x_ethernet_port_trunk_allowed_vlan`](resources/ethernet_port_trunk_allowed_vlan.md)
- [`rtl930x_ethernet_port_trunk_allowed_vlan_range`](resources/ethernet_port_trunk_allowed_vlan_range.md)
- [`rtl930x_ethernet_port_admin_state`](resources/ethernet_port_admin_state.md)
- [`rtl930x_ethernet_port_description`](resources/ethernet_port_description.md)
- [`rtl930x_ospf_network`](resources/ospf_network.md)
- [`rtl930x_rip_process`](resources/rip_process.md)
- [`rtl930x_rip_network`](resources/rip_network.md)
- [`rtl930x_rip_network_interface`](resources/rip_network_interface.md)
- [`rtl930x_rip_route`](resources/rip_route.md)
- [`rtl930x_rip_default_metric`](resources/rip_default_metric.md)
- [`rtl930x_rip_timers`](resources/rip_timers.md)
- [`rtl930x_rip_receive_buffer_size`](resources/rip_receive_buffer_size.md)
- [`rtl930x_rip_maximum_prefix`](resources/rip_maximum_prefix.md)
- [`rtl930x_rip_distance`](resources/rip_distance.md)
- [`rtl930x_rip_default_information`](resources/rip_default_information.md)
- [`rtl930x_rip_version`](resources/rip_version.md)
- [`rtl930x_rip_neighbor`](resources/rip_neighbor.md)
- [`rtl930x_rip_passive_interface`](resources/rip_passive_interface.md)
- [`rtl930x_rip_interface_version`](resources/rip_interface_version.md)
- [`rtl930x_rip_interface_option`](resources/rip_interface_option.md)
- [`rtl930x_rip_distribute_list`](resources/rip_distribute_list.md)
- [`rtl930x_rip_distribute_prefix_list`](resources/rip_distribute_prefix_list.md)
- [`rtl930x_rip_prefix_list_entry`](resources/rip_prefix_list_entry.md)
- [`rtl930x_rip_offset_list`](resources/rip_offset_list.md)
- [`rtl930x_rip_key_chain_key`](resources/rip_key_chain_key.md)
- [`rtl930x_rip_redistribute_connected`](resources/rip_redistribute_connected.md)
- [`rtl930x_rip_redistribute_static`](resources/rip_redistribute_static.md)
- [`rtl930x_rip_redistribution`](resources/rip_redistribution.md)
- [`rtl930x_radius_authentication_host`](resources/radius_authentication_host.md)
- [`rtl930x_radius_server_timeout`](resources/radius_server_timeout.md)
- [`rtl930x_radius_server_retransmit`](resources/radius_server_retransmit.md)
- [`rtl930x_radius_server_dead_time`](resources/radius_server_dead_time.md)
- [`rtl930x_acl_ipv4_any_rule`](resources/acl_ipv4_any_rule.md)
- [`rtl930x_acl_ipv4_prefix_rule`](resources/acl_ipv4_prefix_rule.md)
- [`rtl930x_acl_ipv4_any_destination25_rule`](resources/acl_ipv4_any_destination25_rule.md)
- [`rtl930x_acl_ipv4_tcp_destination_port_rule`](resources/acl_ipv4_tcp_destination_port_rule.md)
- [`rtl930x_acl_inbound_binding`](resources/acl_inbound_binding.md)
- [`rtl930x_dhcp_excluded_address`](resources/dhcp_excluded_address.md)
- [`rtl930x_dhcp_relay_option82`](resources/dhcp_relay_option82.md)

## Data Sources

- [`rtl930x_vlan`](data-sources/vlan.md)
- [`rtl930x_dhcp_relay_information`](data-sources/dhcp_relay_information.md)

## Important Limitations

The provider can manage static IPv4 routes (`ip route`) and OSPF network-to-area statements, but the tested firmware did not recognize `ip routing`; the provider cannot enable global routing. RIP support covers the global process, canonical IPv4 prefix network statements, explicit IPv4 neighbor statements, passive `Vlan1`, `Vlan1` send/receive version forms confirmed by live tests, default metric (1–16), tested three-value basic timers, tested maximum-prefix with firmware-default or explicit warning percentage, tested process-wide and source-prefix distance forms (1–255; ACL-qualified form unsupported), exact `default-information originate`, global explicit version 1, process-level distribute-list references to externally managed ACLs and prefix lists (`in`/`out`) plus tested Vlan1-scoped ACL and prefix-list references, process-level offset-list metric offsets from 0 through 16 and Vlan1-scoped ACL offset-list forms tested for both directions at 0, 7, and 16, and one exact prefix-list entry per dedicated name (permit/deny for `192.0.2.0/24`, or permit `ge` 25/32 and `le` 24/28/32; firmware sequence 5; other forms unsupported). Referenced ACLs and prefix lists are not created, inspected, or validated by the reference resources. Redistribution covers connected, static, BGP, kernel, IS-IS, and OSPF routes (OSPF process ID 1–65535). All six supported redistribution sources also support verified metrics from 0–16; the firmware uses source-level inverses for these forms, so each resource must be the sole owner of its source. Route-map options are not managed. Version 2 is the firmware default and is not explicitly rendered globally; it cannot be managed independently. Tested Vlan1 interface options are limited to disabled packet sending/receiving, disabled split horizon, Cisco-compatible authentication, MD5/text authentication-mode selectors without key/string management, and `/23`, `/24`, `/25`, `/26`, or `/30` aggregate prefixes. An empty key identifier can be managed in a dedicated key chain, but key strings/secrets and complete authentication lifecycle remain unsupported. Other interfaces, positive packet-enable state, authentication strings/secrets, other aggregate lengths, and route-map redistribution options are not managed. Redistribution settings can affect routes advertised by RIP once enabled on an interface; review the routing impact before applying. OSPF router-level settings beyond network-to-area statements are not managed. Physical-port support covers mode, access VLAN, one numeric trunk allowed VLAN or one inclusive numeric range, administrative state, and description; trunk native VLAN and other allowed-list forms are not managed. ACL support includes one unbound wildcard IPv4 permit/deny rule, one unbound IPv4 `/24` prefix-to-prefix permit rule, one unbound permit from an IPv4 `/25` source to any destination, one unbound TCP `/24`-source rule with one numeric destination port, and inbound binding of an existing named ACL; other ACL expressions, sequence numbers, ranges of destination ports, and outbound bindings are not managed. DHCP relay destinations and broader relay configuration are also not managed. The management address is especially sensitive: changing its VLAN interface address can interrupt SSH access. Validate plans and use an independent recovery path before applying network changes.

The provider has been tested against one switch firmware. The implementation serializes SSH operations by hostname and port within a single provider process; it cannot coordinate separate Terraform processes or external CLI sessions.

The RIP `route <prefix>` resource manages only the lifecycle-tested debugging-purpose static route advertisement. It can advertise the configured prefix to peers and should be used only when that effect is intentional. Other route options remain unsupported without verified lifecycle evidence. Route-map clauses remain unsupported: CLI help recognizes the route-map argument on redistribution but rejects its inverse, and route-map entry creation help is unrecognized. Key-string syntax was explicitly rejected by guarded CLI help. An empty-chain Vlan1 binding can be read back and removed exactly, but this does not establish usable authentication; complete key-chain authentication remains unsupported.
