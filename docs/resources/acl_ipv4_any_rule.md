---
page_title: "rtl930x_acl_ipv4_any_rule Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages one standalone extended ACL wildcard IPv4 permit or deny rule.
---

# Resource: rtl930x_acl_ipv4_any_rule

Manages a named extended ACL containing exactly one IPv4 wildcard rule: `permit ip any any` or `deny ip any any`. Both actions were live-tested as unbound ACLs, including readback and removal. The resource deliberately does not bind the ACL to an interface. A wildcard permit or deny can affect all IPv4 traffic if another configuration binds this ACL; do not bind it without reviewing the policy and traffic impact.

## Example Usage

```terraform
resource "rtl930x_acl_ipv4_any_rule" "example" {
  name   = "TF_EXAMPLE"
  action = "deny"
}
```

## Argument Reference

- `name` (Required, String) Extended ACL name (1–64 ASCII letters, digits, underscores, or hyphens). The resource refuses to take over an existing ACL.
- `action` (Required, String) Either `permit` or `deny`. Changes replace the resource.

This is intentionally not a general ACL policy resource. Protocol-specific matches, source/destination prefixes, ports, sequence numbers, time ranges, and outbound bindings are not managed.

## Import

Import an ACL that contains only the matching wildcard rule and is not bound to an interface. The ID is `NAME|ACTION`:

```shell
terraform import rtl930x_acl_ipv4_any_rule.example TF_EXAMPLE|deny
```

The provider reports drift if the ACL has extra entries, the action differs, or the ACL is bound to an interface. Destroy removes the ACL only when it still contains exactly the managed rule and is unbound.
