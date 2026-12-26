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
- On the tested switch, simultaneous SSH handshakes timed out. The provider serializes operations targeting the same configured hostname and port within one provider process. Different hostnames for the same device, separate Terraform processes and other SSH clients are not coordinated; `-parallelism=1` alone also cannot coordinate separate processes.
- VLAN table reads are checked against the switch's reported VLAN count. Before removing a missing VLAN from Terraform state, the provider also checks `show vlan id`; inconsistent or malformed output preserves state and reports an error. This cannot eliminate races if the switch configuration changes between commands.

## License

See [LICENSE](LICENSE).
