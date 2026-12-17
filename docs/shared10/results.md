# Shared10 UniFi regression results

**17 December 2026 · Passed offline · Pre-commit test build based on `49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb`**

[Audit](../shared10-heavy-audit.md) · [Test instructions](README.md) · [Build spec](../BUILD-SPEC.md) · [Earlier failures and logs](baseline-49d13c1.md)

The normal Linux run passed **241 of 246 top-level tests** in eight packages. All **five opt-in tests passed separately**. Three additional packages had no tests. Go 1.27.4 ran on Linux amd64 with local dependencies and loopback only. The privileged tests ran in separate network namespaces. The UI tests ran locally with synthetic RPC results.

| Check | Result |
|---|---|
| `sh tools/check.sh` | Formatting, module verification, vet, uncached Go tests, CLI guard, service mock, installer mock and Linux ARM64 build passed. |
| `go test -race -count=1 ./...` | Passed for the ordinary suite. The privileged sockets were tested separately without the race detector. |
| Adopted packet | Raw memory preserved. Invalid memory omitted. No simulator radios with an empty collector. Active widths 160/320 MHz, busy fractions 25%/10%, station totals 1/0, zero cross-channel delta. |
| Shared wiphy | The fake `iw` accepted only the 6535 MHz scan step. A same-BSSID 5180 MHz cache entry could not displace it. Survey and paired neighbor both retained channel 117. A one-minute-old survey kept its age. |
| Ownership | 17 cases passed. Only the standalone case with an empty peer list wrote a request in this fixture. It carried the local entry followed by the expected 6 GHz element. Separate default-mode checks exercised scan reporting with no AP client. |
| CLI, service and installer | Native and QEMU ARM64 mode checks passed. `management_build=false`. The service passed `-manage-neighbors=false` by default, accepted `1` and rejected invalid input. A stale `telemetry_only=1` had no effect. Mismatched init scripts from both earlier pins blocked binary-only updates without changes or restarts. |
| LuCI | Node RPC, ACL and form checks passed, including the disabled neighbor default and cached reading label. Offline Chromium counted 0 reads while hidden, 1 for concurrent status polls, 2 after an actual change, still 2 detached or with log auto-refresh off, and 4 after two visible log refreshes. Stable rows, unchanged log text and the active filter survived. |
| `TestInteropWrite` and `TestInteropRead` | Baseline and edited builds decoded each other’s synthetic CBC and GCM files in both directions. This covers two builds of the same implementation. |
| `TestGuestDump` | Produced a 1,720-byte fixture. No firewall rules were installed. |

## Isolated FT relay tests

Each test started in a fresh Linux network, PID and mount namespace with only `lo`. The test binary had the network administration and raw socket capabilities. Neither the agent service nor a radio was started.

| Test | Clean pin | Patched build | Checks |
|---|---:|---:|---|
| `TestPlumbing` | 0.39 s | 0.36 s | Two-way FT frame translation, local and remote roam announcements, stale station removal and bridge port repair. |
| `TestPlumbingBridgeVLAN` | 0.43 s | 0.45 s | VLAN-filtered bridge with untagged LAN traffic on VLAN 1, two-way translation, announcement, port repair and interface replacement with a new index. |

The VLAN test logged `FT: reading brv0.1: network is down`. The [test](../../internal/ftrelay/plumbing_test.go) deliberately deletes and recreates `brv0.1` and checks that the relay binds to its new index. The final repair assertion passed. These tests do not measure client roaming, key exchange on real equipment, RF continuity or FT-over-MLO.

## Artifact hashes

These are **unsigned test builds** with the existing version strings and `vcs.modified=true`. The [20 source hashes](source.sha256) match the files committed in [`34baa0f`](https://github.com/auzair/unifi-openwrt-sbe1v1k/commit/34baa0fb10f6b930acd8e77dbf2ce97c01b2155b). A rebuild from the commit will embed different Git metadata. The manifest SHA-256 is `4d99822b3deb001298d69624436bb1fae9d23e882d1333eff6228ab7eec9ed58`.

| File under `dist/` | Bytes | SHA-256 |
|---|---:|---|
| `openwrt/bin/uow-aarch64` | 9,175,200 | `1a5c8a660db2c0d9520b620cf6872a2fbc1a61867d14622a61ce19288ea9e28f` |
| `apk/unifi-openwrt-sbe1v1k_0.3.1-r1_aarch64_cortex-a53.apk` | 3,659,152 | `6fb5b6356e4b32452c588f03ae687c30efc5cf3942ab79ba1417375c6750aa42` |
| `apk/luci-app-unifi-openwrt_0.1.2-r1_noarch.apk` | 9,545 | `cacbffaab18b93dba51bab34aed3ef46558b3fa3111fee1acc3ba4c772ba57f1` |

apk-tools 3.0.12-r0 verified both archives with `--allow-untrusted`. Extracted daemon, service, configuration, views, menu, ACL and RPC contents matched their inputs. The configuration was mode 0600. The daemon, service and RPC helper were executable. A temporary archive round-trip also verified the binary, both packages, installer and init script against their checksums. No signing, deployment, controller access or real AP tests occurred.
