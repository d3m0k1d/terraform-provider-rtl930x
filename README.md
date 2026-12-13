# terraform-provider-rtl930x

Terraform provider for Realtek RTL930x-based switches with a Cisco-like CLI over SSH.

## Status

The provider is under active development. VLAN read and basic CRUD commands are implemented.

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
vlan 50
name USERS
exit
```

The VLAN ID must be between 1 and 4094. During refresh, the provider runs `show vlan`, finds the VLAN by name, and stores its ID in Terraform state.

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

## License

See [LICENSE](LICENSE).
