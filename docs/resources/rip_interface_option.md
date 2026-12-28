---
page_title: "rtl930x_rip_interface_option Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages one exact, lifecycle-tested RIP interface option on Vlan1.
---

# Resource: rtl930x_rip_interface_option

Manages one exact tested option in the `Vlan1` interface stanza. The resource does not require the global RIP process resource, though RIP must be configured for interface options to affect routing.

Supported options:

- `send-packet-disabled` — applies `no ip rip send-packet`.
- `receive-packet-disabled` — applies `no ip rip receive-packet`.
- `split-horizon-disabled` — applies `no ip rip split-horizon`.
- `cisco-compatible-authentication` — applies `ip rip authentication cisco-compatible` only; no key or secret is configured.
- `authentication-md5` — applies `ip rip authentication mode md5` only; this does not configure an authentication key.
- `authentication-text` — applies `ip rip authentication mode text` only; this does not configure an authentication string.
- `authentication-string` — manages the separately lifecycle-tested clear-text value (1–16 visible ASCII characters) on `Vlan1`. The Terraform `value` attribute is sensitive; diagnostics redact configuration failures.
- `authentication-key-chain` — binds an existing key-chain name on `Vlan1`. Exact binding readback, inverse, and cleanup were lifecycle-tested with an empty key ID; this does not prove working key-based authentication.
- `aggregate-address` — manages canonical IPv4 `/23`, `/24`, `/25`, `/26`, or `/30` prefixes.

Positive packet-enable and explicit `split-horizon poisoned` commands did not produce explicit running-config lines and are not managed. Key strings are unsupported: guarded live CLI help rejected `key ... key-string ?` as an unrecognized command. The key-chain option manages only the Vlan1 binding to an existing chain; its lifecycle was tested with an empty key ID. Complete key-chain/key-string authentication remains unsupported because the firmware does not accept a key string. Other interfaces and other aggregate prefix lengths are also unsupported. MD5 and text modes are configured as selectors only; authentication material is not managed by those selector options.

## Example Usage

```terraform
resource "rtl930x_rip_interface_option" "send_packets_disabled" {
  interface = "Vlan1"
  option    = "send-packet-disabled"
}

resource "rtl930x_rip_interface_option" "aggregate" {
  interface = "Vlan1"
  option    = "aggregate-address"
  prefix    = "192.0.2.0/24"
}
```

For `authentication-string`, set `option = "authentication-string"` and provide `value` through a secret-managed Terraform variable. Do not put an actual secret in shell history or checked-in configuration.

Review packet behavior, authentication compatibility, and aggregate-route effects before applying. Changing any argument replaces the resource.

## Argument Reference

- `interface` (Required, String) Exact tested interface name `Vlan1`.
- `option` (Required, String) One supported option listed above.
- `prefix` (Optional, String) Required only for `aggregate-address`; canonical IPv4 `/23`, `/24`, `/25`, `/26`, or `/30` prefix. Firmware rejected `/0` and `/32`; other untested prefix lengths are unsupported.
- `value` (Optional, Sensitive String) Required for `authentication-string` or `authentication-key-chain`; use a 1–16 visible ASCII secret for the former and an existing chain name for the latter. Terraform stores the string in state, so protect the state backend and backups.

## Import

Import non-prefix options as `INTERFACE|OPTION`, and aggregate addresses as `INTERFACE|aggregate-address|PREFIX`:

```shell
terraform import rtl930x_rip_interface_option.send_packets_disabled 'Vlan1|send-packet-disabled'
terraform import rtl930x_rip_interface_option.aggregate 'Vlan1|aggregate-address|192.0.2.0/24'
terraform import rtl930x_rip_interface_option.key_chain 'Vlan1|authentication-key-chain|RIP_KEYS'
```
