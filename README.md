# terraform-provider-rtl930x

Terraform provider for Realtek RTL930x-based switches with a Cisco-like CLI over SSH.

## Status

The provider is under active development. VLAN and selected DHCP settings have been tested against one switch firmware. Global DHCP server activation is supported using the `service dhcp` running-config line; it has been tested only against a local SSH fixture, not applied by this provider to a real switch.

## Requirements

- Terraform 1.6 or newer
- RTL930x-compatible switch with SSH access
- Go 1.26 or newer when building from source

## Configuration

```hcl
terraform {
  required_providers {
    rtl930x = {
      source  = "d3m0k1d/rtl930x"
      version = "~> 0.0"
    }
  }
}

provider "rtl930x" {
  hostname = "192.168.31.3"
  username = "admin"
  password = var.switch_password
  # port = 22 # optional; default
}
```

Do not commit switch passwords. Use a sensitive Terraform variable or an environment-backed variable.

## VLAN resource

```hcl
resource "rtl930x_vlan" "users" {
  id   = 50
  name = "USERS"
}
```

The resource runs the equivalent CLI commands:

```text
config
vlan 50
name USERS
exit
```

The VLAN ID must be between 1 and 4094. Changing it replaces the resource. Refresh identifies the VLAN by ID and reads its current name. Updates and deletes refuse to proceed if the name changes between refresh and execution. Existing VLANs can be imported with `terraform import rtl930x_vlan.users 50`. VLAN 1 cannot be deleted by the provider. Names are currently restricted to ASCII letters, digits, underscores and hyphens, up to 64 characters.

## VLAN IPv4 address

```hcl
resource "rtl930x_vlan_ipv4" "users" {
  vlan_id = rtl930x_vlan.users.id
  cidr    = "192.0.2.1/24"
}
```

This resource manages the primary IPv4 address, not the VLAN interface itself. It requires an existing VLAN and refuses to overwrite an existing address on creation; import it with `terraform import rtl930x_vlan_ipv4.users 50`. Destroy removes the address but leaves the interface and other interface settings intact. On the tested switch an existing VLAN interface prevents VLAN deletion even when it has no address; the provider reports an error rather than losing the VLAN from state. Remove the interface separately after checking its configuration, then retry deletion.

**Changing or removing the management interface address can interrupt SSH access.** Only manage it when you have an independent recovery path.

## IPv4 static route

```hcl
resource "rtl930x_static_route" "example" {
  destination = "192.0.2.0/24"
  next_hop    = "198.51.100.1"
}
```

The route resource manages an IPv4 destination prefix and IPv4 next hop, or `null0` for a discard route. Changes replace the route; import uses `DESTINATION|NEXT_HOP`. This firmware accepts `ip route` and its `no ip route` inverse. The switch returned an unrecognized-command response for `ip routing ?`, so global routing enablement is not managed. Route creation/deletion was tested with an isolated TEST-NET prefix and cleaned up afterward. See [the resource reference](docs/resources/static_route.md).

## OSPF network-to-area statement

```hcl
resource "rtl930x_ospf_network" "users" {
  process_id = 1
  network    = "192.0.2.0/24"
  area       = "0"
}
```

This manages one `network ... area ...` statement in an OSPF process. Area accepts a decimal 32-bit ID or dotted IPv4 form. Removing the statement does not remove its process. It does not configure router ID, neighbors, timers, redistribution, authentication, or interface-level OSPF settings. Import format is `PROCESS_ID|NETWORK|AREA`; see [the resource reference](docs/resources/ospf_network.md).

## Extended ACL wildcard IPv4 rule

```hcl
resource "rtl930x_acl_ipv4_any_rule" "example" {
  name   = "TF_EXAMPLE"
  action = "deny"
}
```

This manages a named extended ACL containing exactly `permit ip any any` or `deny ip any any`. It does not bind the ACL to an interface and refuses to take over an existing ACL or delete one that has extra rules or an interface binding. An any-to-any rule applies to all IPv4 traffic if bound elsewhere; use care. Import format is `NAME|ACTION`. General ACL matching, sequence numbers and interface binding are not supported; see [the resource reference](docs/resources/acl_ipv4_any_rule.md).

## Inbound ACL binding

```hcl
resource "rtl930x_acl_inbound_binding" "port5" {
  port = 5
  name = "EDGE_FILTER"
}
```

This binds an existing named ACL inbound on one Ethernet port; it does not create ACL rules. Only inbound (`in`) bindings are supported. Import format is `PORT|ACL_NAME`. Review the ACL before binding because it can affect traffic on that port. See [the resource reference](docs/resources/acl_inbound_binding.md).

## Ethernet port mode

```hcl
resource "rtl930x_ethernet_port_mode" "uplink" {
  port = 5
  mode = "trunk"
}
```

This resource manages only the port's access, hybrid, or trunk mode. It does not configure trunk native VLAN. Import format is `PORT|MODE`; destroy removes only the configured mode and refuses to remove a drifted mode. The switch lifecycle was tested on port 5 and cleaned back to its prior configuration. See [the resource reference](docs/resources/ethernet_port_mode.md).

## Ethernet port access VLAN

```hcl
resource "rtl930x_ethernet_port_access_vlan" "port5" {
  port = 5
  vlan = 2
}
```

This manages one port's access VLAN (1–4094); destroying it restores the switch default, VLAN 1. Import format is `PORT|VLAN`. The command and inverse were live-tested on port 5, which was down and had no existing interface configuration; the setting was removed and the baseline verified. See [the resource reference](docs/resources/ethernet_port_access_vlan.md).

## Ethernet trunk allowed VLAN

```hcl
resource "rtl930x_ethernet_port_trunk_allowed_vlan" "port5" {
  port = 5
  vlan = 2
}
```

This resource restricts a port already in trunk mode to exactly one numeric VLAN ID. Destroy restores the switch default allowed list (all VLANs) without changing the trunk mode. Import format is `PORT|VLAN`. The singleton VLAN 2 form and exact inverse were tested on disconnected port 5. Ranges, comma-separated lists, and the CLI `add`, `remove`, `all`, `except`, and `none` forms are not managed. See [the resource reference](docs/resources/ethernet_port_trunk_allowed_vlan.md).

## Ethernet port administrative state

```hcl
resource "rtl930x_ethernet_port_admin_state" "port5" {
  port    = 5
  enabled = true
}
```

This controls the port's administrative `shutdown` state, not link state. Destroy restores the enabled default with `no shutdown`. Import format is `PORT|up` or `PORT|down`; the shutdown lifecycle was tested and reverted on port 5. See [the resource reference](docs/resources/ethernet_port_admin_state.md).

## Ethernet port description

```hcl
resource "rtl930x_ethernet_port_description" "port5" {
  port        = 5
  description = "edge uplink"
}
```

This manages a 1–200 character port description; destroy removes it with `no description`. Import format is `PORT|DESCRIPTION`. The lifecycle was tested and reverted on port 5. See [the resource reference](docs/resources/ethernet_port_description.md).

## DHCP pool

```hcl
resource "rtl930x_dhcp_pool" "users" {
  name           = "USERS"
  network        = "192.0.2.0/24"
  default_router = "192.0.2.1"
  dns_server     = "192.0.2.53"
}
```

The pool has one network (/8–/30), router and DNS server. Names use ASCII letters, digits, underscores and hyphens (1–32 characters). Import an existing compatible pool with `terraform import rtl930x_dhcp_pool.users USERS`. Pools with unsupported settings are rejected instead of being overwritten or deleted. This resource does not enable or disable the global DHCP server, configure exclusions, or manage leases. Creating a pool can affect clients if DHCP is already enabled; use an isolated network and verify the switch configuration first.

## DHCP server service

```hcl
resource "rtl930x_dhcp_server" "service" {
  enabled = true
}
```

The resource manages the global `service dhcp` setting only; it does not create a pool or configure relay behavior. Import an already-enabled service with `terraform import rtl930x_dhcp_server.service service-dhcp`. Destroy requests that DHCP service be disabled. The positive command was confirmed from running-config after the feature was enabled in the web UI, and the user independently confirmed that `no service dhcp` works on their firmware. The provider's enable/disable lifecycle was tested against a local SSH fixture only; the assistant did not run either command on the physical switch. Review pool and client impact before changing DHCP service state.

## DHCP excluded addresses

```hcl
resource "rtl930x_dhcp_excluded_address" "gateway" {
  start_address = "192.0.2.1"
}

resource "rtl930x_dhcp_excluded_address" "static_range" {
  start_address = "192.0.2.10"
  end_address   = "192.0.2.20"
}
```

This resource manages one IPv4 address or inclusive IPv4 range excluded from DHCP allocation. Existing overlapping exclusions are rejected; import an exact existing entry using the address for a single IP or `start-end` for a range. Changing either endpoint replaces the resource. Exclusions affect DHCP allocation if the server is enabled; verify the pool and client impact before applying.

## DHCP relay information data source

```hcl
data "rtl930x_dhcp_relay_information" "current" {}
```

The data source reports `server_option_enabled` and `relay_option_enabled` for DHCP relay information option 82. It only reads switch status and does not change configuration. Relay destination, unicast/share-VLAN behavior, and option 82 formatting are not managed yet.

## DHCP relay Option 82 resource

```hcl
resource "rtl930x_dhcp_relay_option82" "relay" {
  enabled = true
}
```

This resource manages only the relay-side Option 82 flag using `ip dhcp relay information option`; it does not enable DHCP server or relay service. Import an already-enabled setting with `terraform import rtl930x_dhcp_relay_option82.relay option-82`. Destroy disables this flag. Because it is a device-wide setting, review its effect on relayed clients before applying it; use the status data source to inspect both Option 82 flags.

## Local development

```bash
go test ./...
go build -o terraform-provider-rtl930x .
```

For local development, configure a Terraform `dev_overrides` entry for `registry.terraform.io/d3m0k1d/rtl930x`.

## Limitations

- SSH host keys are currently not verified.
- CLI prompt detection is specific to the current switch output.
- Pagination and command output formats may vary by firmware.
- Global `ip routing`, OSPF settings beyond network-to-area statements, general ACL expressions/outbound bindings, and physical-port trunk native VLAN are not currently exposed as Terraform resources. The tested firmware did not recognize `ip routing ?`; this is separate from supported `ip route` static route commands.
- On the tested switch, simultaneous SSH handshakes timed out. The provider serializes operations targeting the same configured hostname and port within one provider process. Different hostnames for the same device, separate Terraform processes and other SSH clients are not coordinated; `-parallelism=1` alone also cannot coordinate separate processes.
- VLAN table reads are checked against the switch's reported VLAN count. Before removing a missing VLAN from Terraform state, the provider also checks `show vlan id`; inconsistent or malformed output preserves state and reports an error. This cannot eliminate races if the switch configuration changes between commands.

## License

See [LICENSE](LICENSE).
