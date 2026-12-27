---
page_title: "rtl930x_acl_inbound_binding Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Binds an existing named ACL inbound on one Ethernet interface.
---

# Resource: rtl930x_acl_inbound_binding

Manages one inbound (`in`) binding of an existing named ACL to an Ethernet port. The resource does not create or modify ACL contents. Removing the binding does not delete the ACL.

## Example Usage

```terraform
resource "rtl930x_acl_inbound_binding" "port5" {
  port = 5
  name = "EDGE_FILTER"
}
```

## Argument Reference

- `port` (Required, Number) Ethernet port number in the switch's `1/0/<port>` interface namespace. Changes replace the resource.
- `name` (Required, String) Name of an existing ACL. Changes replace the resource.

The provider supports inbound bindings only. It refuses to overwrite a different existing inbound binding on the same port and detects removal during refresh. Deleting the resource removes only the matching binding. Review ACL rules before binding: an ACL can affect traffic on that interface.

## Import

Import an existing inbound binding using `PORT|ACL_NAME`:

```shell
terraform import rtl930x_acl_inbound_binding.port5 '5|EDGE_FILTER'
```
