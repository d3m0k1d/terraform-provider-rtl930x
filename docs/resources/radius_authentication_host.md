---
page_title: "rtl930x_radius_authentication_host Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages one exact bare RADIUS authentication host entry.
---

# Resource: rtl930x_radius_authentication_host

Manages one bare `radius-server authentication host <IP>` entry. The provider verifies the exact running-config line and removes it with `no radius-server authentication host <IP>`. Creation refuses to take over an existing entry.

This resource does not configure a shared secret, port, access mode, primary-host option, RADIUS accounting, or other host options. It does not enable 802.1X on any interface. Firmware help exposed additional host options, but those forms do not have the lifecycle/readback evidence needed for provider ownership. Do not put RADIUS secrets in Terraform state through this resource.

## Example Usage

```terraform
resource "rtl930x_radius_authentication_host" "primary" {
  address = "192.0.2.1"
}
```

## Argument Reference

- `address` (Required, String) Canonical IPv4 address of the authentication server. Changing it replaces the resource.

## Import

Import by canonical server IP address:

```shell
terraform import rtl930x_radius_authentication_host.primary 192.0.2.1
```
