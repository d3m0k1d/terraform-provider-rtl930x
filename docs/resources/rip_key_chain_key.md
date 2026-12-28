---
page_title: "rtl930x_rip_key_chain_key Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages one empty key identifier in a dedicated RIP key chain.
---

# Resource: rtl930x_rip_key_chain_key

Manages a dedicated key chain with one empty key identifier:

```text
key chain KEY_CHAIN
 key KEY_ID
```

This resource does **not** configure a key string or secret and does not by itself enable RIP authentication. It refuses to take over an existing key chain and will not inspect, modify, or remove a chain containing any additional configuration. It is not a substitute for complete authentication-key management.

Guarded live CLI help probes confirmed that `key chain ... key ... key-string ?` returns `% Unrecognized command` on the tested firmware. A guarded lifecycle also created an empty key ID, bound its chain on `Vlan1`, verified the exact running-config line, removed the binding with `no ip rip authentication key-chain`, then removed the empty key ID and chain. This proves only that the binding statement is configurable and reversible; with no supported key-string command, the empty chain cannot provide verified usable authentication. Therefore this provider does not claim complete key-chain authentication support; only empty key-ID and binding syntax lifecycle are verified.

## Example Usage

```terraform
resource "rtl930x_rip_key_chain_key" "empty_slot" {
  key_chain = "RIP_KEYS"
  key_id    = 7
}
```

## Argument Reference

- `key_chain` (Required, String) Dedicated key-chain name. Existing chains are not taken over.
- `key_id` (Required, Integer) Empty key identifier from `0` through `2147483647`.

Both arguments require replacement when changed. Create refuses an existing chain. Read and delete refuse chains with any additional or unexpected configuration; diagnostics do not include key-chain contents.

## Import

Import with `KEY_CHAIN|KEY_ID`:

```shell
terraform import rtl930x_rip_key_chain_key.empty_slot RIP_KEYS\|7
```
