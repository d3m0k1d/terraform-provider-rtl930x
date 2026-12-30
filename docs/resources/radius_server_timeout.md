---
page_title: "rtl930x_radius_server_timeout Resource - terraform-provider-rtl930x"
subcategory: ""
description: |-
  Manages the exact lifecycle-verified global RADIUS server timeout.
---

# Resource: rtl930x_radius_server_timeout

Manages only the exact lifecycle-verified global setting `radius-server timeout 2`, with inverse `no radius-server timeout`. Other values have CLI help but do not have lifecycle evidence and are rejected by this resource. This resource does not configure RADIUS hosts, shared secrets, or 802.1X interface controls.

```terraform
resource "rtl930x_radius_server_timeout" "tested" {
  seconds = 2
}
```

Import ID is the exact supported timeout: `2`.

## Schema

### Required

- `seconds` (Number) Must be `2`.
