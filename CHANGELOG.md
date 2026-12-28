# Changelog

## [0.2.1] - 2026-12-28

### Added

- Terraform resources for VLANs, VLAN IPv4 addresses, DHCP pools, DHCP exclusions, DHCP relay Option 82, and the global DHCP service.
- IPv4 static route management using the firmware-confirmed `ip route` command.
- Ethernet physical-port mode management for access, hybrid, and trunk modes using the tested port-mode commands.
- Ethernet physical-port access VLAN management with a verified default-VLAN rollback.
- One numeric VLAN allowed on an Ethernet trunk port, with an exact verified default-list rollback.
- One inclusive numeric VLAN range allowed on an Ethernet trunk port, with an exact verified default-list rollback.
- Ethernet physical-port administrative state and description management using verified port-5 command inverses.
- OSPF IPv4 network-to-area statement management with process/network/area validation and drift checks.
- Global RIP process lifecycle, canonical IPv4 prefix network statements and the exact `Vlan1` interface network statement, IPv4 neighbor statements, the tested passive `Vlan1` setting, Vlan1 send versions 1, 1-compatible, 2 and receive versions 1, 2, exact Vlan1 packet-disabled and split-horizon-disabled settings, Cisco-compatible/MD5/text authentication-mode selectors, a separately managed sensitive Vlan1 authentication string, and an empty key identifier plus key-chain binding (not working key authentication); canonical IPv4 `/23`, `/24`, `/25`, `/26`, and `/30` aggregate addresses; connected/static/BGP/kernel/IS-IS and OSPF-process redistribution; metrics 0–16 on all six supported redistribution sources; default metric (1–16); tested three-value basic timers; RIP UDP receive buffer size (8192–2147483647 bytes); maximum-prefix with firmware-default or explicit warning percentage; process-wide and source-prefix RIP distance (1–255; ACL-qualified form unsupported); default-information originate; global explicit version 1; process-level distribute-list references to external ACLs and prefix lists in or out; process-level offset-list metric offsets from 0 through 16; and exact prefix-list entry forms for `192.0.2.0/24` (sequence 5 by default; plain permit sequences 10 and 20; permit `ge` 25–32, permit `le` 24–28 or 32, deny `ge 25` or `le 28`, and combined permit `ge 25 le 28`; other forms unsupported), with exact readback/inverses. Process deletion refuses remaining RIP settings.
- A deliberately narrow extended ACL resource for one unbound wildcard IPv4 permit or deny rule.
- Inbound binding of an existing named ACL to one Ethernet port.
- One unbound IPv4 `/24` prefix-to-prefix permit ACL rule with exact rule and ACL cleanup.
- One unbound TCP permit ACL rule: canonical IPv4 `/24` source to any destination on one numeric destination port (0–65535), with exact rule and ACL cleanup; import is limited to an exact matching unbound ACL.
- One unbound IPv4 `/25` source-to-any-destination permit ACL rule with exact rule and ACL cleanup.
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
- Global `ip routing`, RIP passive interfaces other than `Vlan1`, per-interface version forms other than send `1`, `1-compatible`, `2` or receive `1`, `2` on `Vlan1`, positive packet-enable state, full key-string/key-chain authentication, aggregate prefixes other than IPv4 `/23`, `/24`, `/25`, `/26`, or `/30`, ACL-qualified RIP distance, all route-map redistribution options, explicit global version 2 (omitted as the firmware default), OSPF settings beyond network-to-area statements, general ACL expressions/sequence numbers/outbound bindings, and physical-port trunk native VLAN plus comma-separated/add/remove/all/except/none list operations are not implemented. RIP redistribution sources with exact bare statements are limited to connected, static, BGP, kernel, IS-IS, and OSPF process IDs 1–65535; connected, static, BGP, kernel, IS-IS, and OSPF also support verified metrics 0–16. Metric-bearing connected/static forms use source-level inverses and each resource must be the sole owner of its source. RIP network support includes canonical IPv4 prefix statements and only the exact interface statement `network Vlan1`; other interface names/aliases are not managed. IPv4 neighbor statements are supported. Global default metric supports 1–16 and global explicit version 1 is managed. Cisco-compatible, MD5, and text authentication modes are interface selectors; the exact Vlan1 sensitive authentication-string form and an empty key identifier/binding in a dedicated key chain are managed, but full key-string/key-chain authentication is not supported. Redistribution can advertise routes when RIP is enabled on interfaces; review its routing impact. ACL support is limited to exact wildcard, IPv4 `/24` prefix-permit, IPv4 `/25` source-to-any-destination permit, and single TCP destination-port permit forms documented in the resource references; it does not imply general TCP or ACL matching support. TCP port ranges are not managed. One inclusive numeric trunk VLAN range is supported. `ip routing ?` was unrecognized on the tested firmware; static `ip route` support is separate.
- SSH host keys are not verified, and firmware CLI output can differ between versions.
