---
page_title: "rtl930x_rip_prefix_list_entry Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages one exact, lifecycle-verified IPv4 entry in a dedicated prefix list.
---

# Resource: rtl930x_rip_prefix_list_entry

Manages one entry in a dedicated prefix list. Firmware assigns sequence `5` when the entry is created without an explicit sequence; refresh and delete use that exact readback form. Create refuses to take over any existing entry under the name.

Only the following forms have exact readback and inverse evidence:

| `prefix` | `action` | `modifier` | `modifier_length` | `le_length` | `sequence` |
| --- | --- | --- | ---: | ---: | ---: |
| `192.0.2.0/24` | `permit` (default) | omitted | omitted | omitted | omitted (firmware uses `5`) |
| `192.0.2.0/24` | `deny` | omitted | omitted | omitted | omitted (firmware uses `5`) |
| `192.0.2.0/24` | `deny` | `ge` | `25` | omitted | omitted (firmware uses `5`) |
| `192.0.2.0/24` | `deny` | `le` | `28` | omitted | omitted (firmware uses `5`) |
| `192.0.2.0/24` | `permit` | `ge` | `25`, `26`, `27`, `28`, `29`, `30`, `31`, or `32` | omitted | omitted (firmware uses `5`) |
| `192.0.2.0/24` | `permit` | `le` | `24`, `25`, `26`, `27`, `28`, or `32` | omitted | omitted (firmware uses `5`) |
| `192.0.2.0/24` | `permit` | `ge` | `25` | `28` | omitted (firmware uses `5`) |
| `192.0.2.0/24` | `permit` | omitted | omitted | omitted | `10` or `20` |

Other prefixes, qualifier values, combined `ge`/`le` pairs, deny modifiers other than `ge 25` and `le 28`, sequence values other than `10` or `20`, and other prefix-list forms are unsupported. Explicit sequences `10` and `20` are supported only for a plain permit entry. Firmware canonicalizes permit `ge 25 le 32` to `ge 25`; only the exact permit `ge 25 le 28` pair is supported. This resource does not attach the list to RIP. Use [`rtl930x_rip_distribute_prefix_list`](rip_distribute_prefix_list.md) separately to reference an externally managed list from the RIP process.

## Example Usage

```terraform
resource "rtl930x_rip_prefix_list_entry" "route" {
  name   = "RIP_ROUTES"
  prefix = "192.0.2.0/24"
}

resource "rtl930x_rip_prefix_list_entry" "longer" {
  name            = "RIP_LONGER_ROUTES"
  prefix          = "192.0.2.0/24"
  action          = "permit"
  modifier        = "ge"
  modifier_length = 25
}

resource "rtl930x_rip_prefix_list_entry" "bounded" {
  name            = "RIP_BOUNDED_ROUTES"
  prefix          = "192.0.2.0/24"
  action          = "permit"
  modifier        = "ge"
  modifier_length = 25
  le_length       = 28
}

resource "rtl930x_rip_prefix_list_entry" "sequenced" {
  name     = "RIP_SEQUENCED_ROUTES"
  prefix   = "192.0.2.0/24"
  action   = "permit"
  sequence = 10
}
```

## Argument Reference

- `name` (Required, String) Dedicated prefix-list name, 1–64 letters, digits, dot, underscore, or hyphen.
- `prefix` (Required, String) The exact canonical IPv4 prefix `192.0.2.0/24`.
- `action` (Optional, String) `permit` (default) or `deny`.
- `modifier` (Optional, String) One of `ge` or `le`; permit supports the table values, while deny supports only `ge 25` or `le 28`.
- `modifier_length` (Optional, Integer) Required with `modifier`; only the exact combinations in the table above are supported.
- `le_length` (Optional, Integer) Additional `le` bound; only `28` with `modifier = "ge"` and `modifier_length = 25` is supported.
- `sequence` (Optional, Integer) Only `10` or `20` is supported, and only with a plain `permit` entry for `192.0.2.0/24`. Omit to use the firmware-assigned sequence `5`.

All arguments require replacement when changed.

## Import

Import using one of these forms:

- `NAME|192.0.2.0/24` for plain permit.
- `NAME|192.0.2.0/24|deny` for plain deny.
- `NAME|192.0.2.0/24|permit|ge|25` (or `ge|26`, `ge|27`, `ge|28`, `ge|29`, `ge|30`, `ge|31`, `ge|32`, `le|24`, `le|25`, `le|26`, `le|27`, `le|28`, `le|32`) for a qualified permit.
- `NAME|192.0.2.0/24|deny|ge|25` and `NAME|192.0.2.0/24|deny|le|28` for the exact tested deny qualifiers.
- `NAME|192.0.2.0/24|permit|ge|25|le|28` for the exact combined form.
- `NAME|192.0.2.0/24|permit|seq|10` for the exact explicit sequence form.
- `NAME|192.0.2.0/24|permit|seq|20` for the exact explicit sequence-20 form.

```shell
terraform import rtl930x_rip_prefix_list_entry.route 'RIP_ROUTES|192.0.2.0/24'
```
