---
page_title: "rtl930x_ethernet_port_description Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the description of one physical RTL930x Ethernet port.
---

# rtl930x_ethernet_port_description (Resource)

Manages the description of one physical Ethernet port. The switch accepts 1–200 characters. Destroying the resource removes the description.

## Example Usage

```terraform
resource "rtl930x_ethernet_port_description" "port5" {
  port        = 5
  description = "edge uplink"
}
```

## Schema

### Required

- `port` (Number) Physical Ethernet port number.
- `description` (String) Description with 1–200 characters and no line breaks.

## Import

Import using `PORT|DESCRIPTION`, for example:

```shell
terraform import rtl930x_ethernet_port_description.port5 '5|edge uplink'
```
