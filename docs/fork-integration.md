# Fork integration

This integration combines the outstanding improvements identified in the December 13, 2026 review of all 20 other public forks and their 73 branch heads. It preserves the SBE1V1K changes already in this project. It does not reopen upstream PR #37 or change #34–36.

## Operating modes

`main` requires telemetry mode for a real AP and rejects configuration application, portal, mesh uplink, FT relay and SNMP configuration. Telemetry still saves adoption state and controller replies in the private agent directory. Diagnostics and runtime status are available without enabling configuration control.

`develop` enables optional management. Both its CLI and OpenWrt service default to telemetry. Management requires explicit telemetry opt-out, with `apply` required for provisioning, runtime controller actions, portal, mesh and FT. Independent SNMP management is a separate explicit option. Firmware upgrades remain refused. Existing OpenWrt-disabled radios remain disabled and hidden in either mode.

The common code contains the planners and platform implementations. The build policy in `cmd/uow/mode.go`, service validation and CLI checks determine what a branch can execute. LuCI reads build capabilities and makes management controls unavailable for main builds. A missing capabilities response also leaves those controls unavailable.

## Source record

| Source | Pinned revision | Integrated work |
| --- | --- | --- |
| [mucnet/unifi-openwrt](https://github.com/mucnet/unifi-openwrt/tree/441bd10649b45c3d67092aa06605dd059d576497) | `441bd10649b45c3d67092aa06605dd059d576497` | Atomic controller configuration replacement, unchanged-content deduplication, count and byte limits for history, configuration caching, inform timing/trace, doctor, temperature inventory, runtime status, LuCI, legacy switch telemetry and VLANs, logical WLAN identity resolution, mesh-parent planning, LED selection/blackout/Locate, SNMP options, low-memory checks, persistent rollback and boot recovery, upgrade preflight and package tooling. |
| [girthub/unifi-openwrt](https://github.com/girthub/unifi-openwrt/tree/704c705ddc4546438b83891c9dde22e936efc606) | `704c705ddc4546438b83891c9dde22e936efc606` | Per-port native/tagged VLANs, port disablement, bridge-VLAN migration, scoped network/Wi-Fi reloads, FT bridge handling and port-native-VLAN reporting. |
| [aidanrigoni/unifi-openwrt](https://github.com/aidanrigoni/unifi-openwrt/tree/6ca52f6a1962ce7be67c3a48136cae4b625c91bb) | `6ca52f6a1962ce7be67c3a48136cae4b625c91bb` | WPA2/WPA3 Enterprise, primary RADIUS authentication/accounting, dynamic VLANs and stale credential cleanup; green-LED fallback; `bg-scan` compatibility alias. |
| [rbferreira/unifi-openwrt](https://github.com/rbferreira/unifi-openwrt/tree/39a967e9d0fddbe4a3f77fca1ce67a76b5d5d14e) | `39a967e9d0fddbe4a3f77fca1ce67a76b5d5d14e` | Wired-gateway ARP probing for mesh recovery, platform support and experimental Apple AirPort/NetBSD reporting and control backend, backend tests, toolchain patches and runbooks. |
| Earlier SBE1V1K agent by [auzair](https://github.com/auzair) | [Integrated tests](../cmd/uow/portal_test.go) | Serialized portal requests and tests, preserving single ownership of session state during guest authorization. |

The source documentation and copyright notices remain with the imported code. Historical device and release results in those documents belong to the original authors. This project's current validation is recorded below.

## Overlaps and integration corrections

- aidanrigoni's `adopted-real-stats` commit `7e89b04fb904f70899011395dbc0283fd1f5ecaf` predates our upstream #35. This integration credits that work and retains our existing fallback behavior, which never fills gaps in a real measured snapshot with sample statistics. The explicit `rpcd-mod-iwinfo` dependency was also already present here.
- The SSH adoption improvements in that fork are covered by current upstream's adoption allowlist and inform-address migration. The current implementation is retained.
- mucnet's background scan setting and memory guard cover aidanrigoni's scan toggle. Both `-background-scan` and the compatibility spelling `-bg-scan` work. Telemetry never starts scans.
- The three forks from dohun0310, Lukas-Heiligenbrunner and Kelon5212001 already have their relevant patches in the upstream base. The other thirteen forks contributed no unique changes at the reviewed heads. No duplicate patches were added.
- Physical port numbering is now shared by the device report, LLDP and configuration planner. The reproduced girthub discrepancy is corrected. A regression test moves the gateway among jacks and checks that every reported port, downlink plan and LLDP entry keeps the same physical identity.
- Linux network-device VLAN planning and legacy `swconfig` planning are combined while retaining the latter's verified CPU/uplink paths. A legacy hardware-switch jack is not treated as a Linux interface by the bridge-VLAN planner.
- Persistent rollback is retained alongside girthub's network-before-Wi-Fi reload ordering. IP/DNS-only changes do not acquire an unnecessary Wi-Fi reload.
- RADIUS dynamic VLANs honor an explicit uplink. The AirPort backend continues to reject Enterprise WLANs because its backend does not configure RADIUS; it cannot accidentally reinterpret one as a personal PSK WLAN.
- Idle enabled radios can retain board-derived capabilities in development management mode. Telemetry keeps this fork's policy of omitting empty radios. Radios explicitly disabled in OpenWrt are always omitted.
- Existing Askey Ethernet speed capabilities, 4×4 radio reporting, EHT fields, WAN/gateway LLDP filtering, the 6 GHz transmit-power sentinel fix and measured adopted statistics remain in place.
- The doctor adds SBE1V1K checks for `wan`/`lan1`–`lan3`, installed Wi-Fi packages, visible hostapd ubus objects/control sockets and WAN neighbors advertising the default gateway. It reads these sources without changing them.
- The earlier agent’s portal serialization avoids concurrent mutation of session state by HTTP handlers and the inform loop.

## Tooling and packaging

The project retains its SBE1V1K package name, module path, U7PRO default and ARM64 target. The optional LuCI package depends on `unifi-openwrt-sbe1v1k`. No new Go dependency is required.

Core APK and LuCI APK tooling are included separately. `tools/get-apk.sh` retrieves a host apk-tools 3 binary from Alpine and checks the package control/data hashes against the downloaded index. `APK_STATIC_VER` can pin a version; otherwise the current version listed in the index is selected. Package verification and SHA-256 checksums are required before installing artifacts.

Upgrade preflight refuses pending rollback work, stops the agent before replacement and returns the agent's own service settings to telemetry. It does not edit wireless or network configuration. Persistent recovery helpers are included, but their boot service is enabled automatically only for a management-capable build. The daemon refuses OpenWrt provisioning when required recovery support is unavailable.

Fork-specific automatic upstream merges and release identities were not copied into our automation. CI uses this project's checks on main and develop, including the LuCI regression tests. Versions are not advanced by this integration. Mainline upstream pull requests remain separate from this integration.

## Validation and limits

Validation uses synthetic fixtures and local shell stubs. No live AP was provisioned, no Wi-Fi was reloaded and no controller or browser file was modified for this integration. The existing AP installations remain unchanged.

The integration is checked with formatting, module verification, vet, all Go tests on Linux, CLI mode checks, service and installer fixtures, LuCI contract tests, and Linux ARM64 builds. The standard Go NetBSD ARM cross-build is also checked; running on the old AirPort firmware requires the separately documented patched toolchain and has not been validated here. Package artifacts are built and verified separately.

Completed checks for the telemetry integration on Linux with Go 1.27.1 included
`sh tools/check.sh` (formatting, module verification, vet, every Go package,
mode/service/installer fixtures and ARM64 build). Final changes to the port-state
refresh and installer also received targeted regression checks. LuCI tests passed
with Node on macOS. The normal Go NetBSD ARM cross-build succeeded. Core and
LuCI APKs were built with apk-tools 3.0.12-r0 and passed `apk verify
--allow-untrusted`. No package was installed on an AP.

These tests do not establish new Askey hardware validation for mesh failover, Enterprise/RADIUS, VLAN provisioning, persistent recovery during a power failure, or AirPort operation. Such control features remain opt-in on develop. Existing hardware evidence from earlier builds is not relabeled as evidence for this integration.

The current U7PRO compatibility identity and stock UniFi renderer still determine whether wired clients appear beneath additional AP ports and whether upstream edges animate. The imported features do not establish a new end-to-end topology result. AirView remains unavailable, and temperature support is local diagnostics rather than a new UniFi panel.

Development validation also passed formatting, module verification, vet and the
complete Linux Go test suite. The CLI/service matrix covered telemetry defaults,
preview, provisioning, portal, mesh, FT, independent SNMP, conflicting options and
missing recovery support. The installer fixture caught an SSH-script quoting
error in the management capability check; after correction it verified that boot
recovery is enabled for development builds and remains inactive for main builds.
Final installer, mode and service checks passed. Development ARM64 core and LuCI
APKs were built and verified; LuCI view/RPC regression tests passed on macOS.
The optional AirPort bootstrap passed Linux shell syntax checks and now supplies
the explicit telemetry opt-out required by the development CLI. It has not run
on AirPort hardware here.
