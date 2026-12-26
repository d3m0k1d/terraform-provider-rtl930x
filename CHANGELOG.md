# Changelog

## Unreleased

### Added

- Terraform resources for VLANs, VLAN IPv4 addresses, DHCP pools, DHCP exclusions, DHCP relay Option 82, and the global DHCP service.
- Terraform data sources for VLAN lookup and DHCP Option 82 status.
- Provider Registry documentation for every registered resource and data source.
- Local SSH-fixture integration coverage for VLAN state preservation and DHCP resource lifecycles.
- Guarded live read tests and isolated live checks for VLAN and relay Option 82 behavior.

### Changed

- VLAN refresh validates the table against the switch summary and confirms missing VLANs with a targeted lookup before removing them from state.
- VLAN update and delete operations detect external drift and verify their CLI results.
- SSH operations are serialized per configured host and port within a provider process to avoid simultaneous handshakes against the tested firmware.
- DHCP server activation is managed through the user-confirmed `service dhcp` setting. The user also confirmed that `no service dhcp` works on their firmware; Terraform lifecycle tests use a local SSH fixture, and the assistant has not applied these commands to physical hardware.

### Limitations

- The DHCP server resource has completed a Terraform CLI apply/refresh/destroy cycle against a local SSH fixture only. No DHCP server command was applied by the provider to physical hardware.
- SSH host keys are not verified, and firmware CLI output can differ between versions.
