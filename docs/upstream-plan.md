> Imported reference from mucnet/unifi-openwrt at 441bd106. Hardware results and branch/release names below belong to that fork. See [our integration record](fork-integration.md) for this project.

# Upstream contribution plan

This is the fork maintainer's queue. The comparison on 2026-12-09 covers fork `r11-release` at `c000017` and upstream `main` at `0134660`. The fork delta spans 66 files. A trial integration needed two manual resolutions, in `internal/translate/translate.go` and `packaging/files/etc/config/unifi-openwrt`. Both sides add valid settings there. Preserve upstream's `force_11k` from UCI through the translator and its tests when extracting topics.

Rechecked 2026-12-09 against `r11-release` at `c582c70` (adds only the development release workflow after `c000017`): upstream `main` is still `0134660`, and the heads of #25 (`b86aabc`) and #23 (`4e5dbae`) are unchanged since November. The same day upstream `0134660` (force_11k, #29) was merged into the fork at `8acdcd5`, and the fork's `main` moved there.

## Fork branches

- `main` is the fork: every fork feature, the fork's README with its device table, the docs and the tools. Topics are extracted from it. Tests and development releases run on it.
- Upstream changes come into `main` by merge, never by rebase: `git fetch upstream && git merge upstream/main`, then run the tests. `main` therefore always contains upstream `main`.
- `r11-release` is frozen at `8acdcd5`, where `main` took over. Keep it for reference.
- `contrib-<topic>` branches start on the newest upstream `main` and carry exactly one review topic, taken from the newest state of the fork's `main`. Only these become upstream PRs, never `main` itself. Before a PR is opened or updated, rebase its branch on the newest upstream `main` (these branches are ours alone, so rebasing them is fine) and rerun its `ci/<topic>`. When upstream merges a topic, the next upstream merge into `main` brings it back.
- Before further PRs, the [roadmap issue](upstream-prs/roadmap-issue.md) asks the maintainer which features he wants and in which form. Its answer decides the order below.
- Each upstream PR text is drafted in `docs/upstream-prs/<topic>.md` and linked from its row below before the PR is opened.
- `ci/<topic>` is `contrib-<topic>` plus a CI-only workflow commit, used to test a topic alone. Delete it after the PR is merged or closed.
- The earlier `lab-*`, `openwrt-*` and `uow-*` branches were superseded: on 2026-12-09 every feature they add was present in `r11-release` (now `main`), partly reworked. They stay in the fork for now; do not open PRs from them. Their last commits are listed below.
- `main` follows upstream `main` and carries no fork changes.

<details><summary>Superseded branches and their last commits</summary>

| Branch | Commit |
|---|---|
| `lab-blackout-doctor` | `c1d01956967c1ef7598bb7ecab72eb89ba3fa8c3` |
| `lab-combined` | `eb55f3612415461f96e99ea1c547cf4be8f5038e` |
| `lab-r10` | `fc58433922d0e4f4d51e238d7707eab48128224b` |
| `lab-r10-luci2` | `9ae3f8c1f532a70ec9208fbfc98011bedbc615c0` |
| `lab-r10-luci3` | `4fc210d8cadcb30a87da56b240c15185ec49c62b` |
| `lab-r10-luci4` | `2ed59f5c88e2eea54453ad626e64ecf50d691776` |
| `lab-r11-wlan` | `c07b5f37da34ea54bd779bfbb9ae299a236a8680` |
| `lab-r3` | `5c1283f9dddb1f87d147d762ea2e2f1d63aae2bf` |
| `lab-r4` | `ff7855f14cd4b3440e7b07ad90570da1cb942d88` |
| `lab-r5` | `4d1898987fbfa9d4308f35aa9ec6d52460b19467` |
| `lab-r6` | `c059a2ad29895fa8ed385e09462bd02503493ad6` |
| `lab-r7-led` | `31bb34f12adf5251ee0702746594696b8956b92e` |
| `lab-r8` | `f079708ccdeb46f43fdae1a1efed02a1988e51c6` |
| `lab-r9` | `5fa4388d41b43f38c527a460b9b7e15f6a6ad54c` |
| `openwrt-doctor` | `005084a02c56fb66e6ce6b5528cee14b69a9e451` |
| `openwrt-idle-radio-capabilities` | `8091c95133a0c4bfce58cbb987386165b86b843a` |
| `openwrt-led-blackout` | `5abdd3147f76ef1616e702f535040d406545439e` |
| `openwrt-led-scope` | `012c5ec85389f0a1daa41d03894b295088824f47` |
| `openwrt-snmp-explicit-community` | `624d2657ac4b84c545c9eaf43e470f1abe13b6ec` |
| `openwrt-snmp-optin` | `0309a64b96d821833097daf1326df2ab208f4070` |
| `openwrt-swconfig-monitoring` | `1fb0b4116ebcf1ca6ca3142aaf9ab77060125186` |
| `openwrt-temperature` | `6a2aad626ce456d90f0dcefe44a9967062106e62` |
| `uow-inform-timing` | `8c593820fde4929cfb0e64ea8638ab67971a1ed1` |
| `uow-inform-trace` | `a664691939e83f6648e2b4745ecb5fe21f899bab` |

</details>

## Existing work to build on

| Upstream work | How to contribute |
|---|---|
| [#25, per-port VLAN assignment](https://github.com/antoniocosta/unifi-openwrt/pull/25) (open) | Compare controller parsing, port numbering, DSA handling and reload order with the PR head. Offer the sanitized legacy fixture and native-port results on that PR. Agree on the shared parsing boundary with the author. Submit only the additional swconfig backend once that boundary is available. |
| [#23, wired uplink detection](https://github.com/antoniocosta/unifi-openwrt/pull/23) (open) | Test the author's branch with a live LAN client while the gateway uplink is unplugged, then recable. Contribute Mesh Connect failover evidence there. Review Mesh Parent as a separate role. |
| [#29, 802.11k](https://github.com/antoniocosta/unifi-openwrt/issues/29), [#27, DFS](https://github.com/antoniocosta/unifi-openwrt/pull/27), [#24, Google Wifi VLANs](https://github.com/antoniocosta/unifi-openwrt/pull/24), [#18, Ethernet enumeration](https://github.com/antoniocosta/unifi-openwrt/issues/18) (closed) | Exercise the existing fixes when testing scan guards, post-apply checks, tagged WLANs and physical port discovery. Include any new failing fixture and the affected driver in the relevant discussion. |

## Review queue

Start each independently reviewable change on current upstream main. The stages below are ordered by dependency. Within a stage, each row is a proposed review topic. Include its tests, options and user-facing documentation in the same PR.

| Stage and topic | Scope | Evidence needed for review |
|---|---|---|
| 1. Read-only hardware diagnostics | `-doctor`, optional dependencies, idle radio capabilities and hwmon/thermal readings. Split temperature out if reviewed independently. | Exercise missing tools, no sensors and a real sensor. Record full/basic wpad differences. A capability report establishes availability, while a roam test establishes interoperability. |
| 1. Legacy port monitoring | Board metadata, link/MIB counters, ARL wired clients, LLDP attribution and fallback. | Start with the Archer port walk and LLDP uplink. Add a different port layout or a sanitized capture. Retest DSA and single-port enumeration. Exclude CPU ports and ambiguous client attribution. **Status:** Topic branch `contrib-switch-monitor` on upstream `0134660`: `de2736d` (read-only port monitoring) and `a0f505d` (wired clients on trunks via the bridge FDBs). Trunk and VLAN-slot discovery stays with legacy switch writes. Hosted gofmt, vet, `go test ./...` and `tools/build.sh` passed on the topic alone via `ci/contrib-switch-monitor` ([run](https://github.com/mucnet/unifi-openwrt/actions/runs/48328467897)). Archer C7 v5, OpenWrt 25.12.6, Network 11.1.61 on a UDM SE: a probe built from the topic branch alone (SHA-256 `c95c8d80…c15679c`) reported exactly five jacks, `wan` as the only uplink, the LLDP neighbour on `wan` and the wired device on the trunk `lan1` with VLAN 90 (2026-12-09). A client on a tagged trunk VLAN was not present. Second legacy chipset pending. Upstream PR [#30](https://github.com/antoniocosta/unifi-openwrt/pull/30) opened as a draft on 2026-12-09 ([text](upstream-prs/legacy-port-monitoring.md)). |
| 1. LED control | Mapping, blackout, Locate and restoration of native activity triggers. | Verify off/on, Locate cancellation and daemon restart on switch, USB, radio and status LEDs. Exercise a different layout to check defaults. |
| 1. Inform timing and logging | Cadence during config changes, bounded retry, optional timing trace and concise plan logs. | Test slow collection, unreachable controller and recovery. Confirm a fresh inform and continuous adoption during a config change. |
| 2. State, status and resource use | Atomic config/history writes, retention, parse caching, volatile runtime status and background-scan memory threshold. Extract storage and scan changes separately where independent. | Test repeated configs, restarts, bounded flash growth, low memory and resumption. Verify the scan threshold leaves the independent provisioning and install guards effective. |
| 2. Rollback and upgrade | Persistent recovery journal, boot service, safe reinstall, upgrade preflight and backup. Ship init scripts in the SDK and standalone APK. | On an isolated AP interrupt a pending apply by rebooting. Verify restored management and a subsequent clean apply. Test an aborted low-memory upgrade, successful upgrade, config preservation and service recovery. |
| 2. SNMP | Independent opt-in, management IPv4 binding, literal community, procd lifecycle and optional temperature extension after the sensor collector lands. | Poll v2c from a management host, reject wrong credentials, disable/re-enable and test after an address change. Validate v3 authPriv on an SSL build before claiming live support. |
| 3. WLAN identity and policy | Resolve logical WLANs and tagged bridge membership across radios. Follow with guest filtering and rate limits on reused VAP names. | Use a sanitized duplicate-name fixture. On each band confirm BSSID, DHCP, DNS and permitted/denied traffic. Check both limit directions and an uncapped control SSID. Ambiguous QoS rows must remain visible and skipped. |
| 3. Legacy switch writes | After monitoring and recovery, add opt-in CPU/uplink trunks and then per-port native/tagged membership coordinated with #25. | Existing Archer results cover native leases on three jacks. Also test tagged and excluded VLANs with a VLAN-aware wired client, management continuity, profile removal, reboots and a board with different numbering. Check the live PVID and hardware table against the plan. |
| 3. Mesh Parent | Controller-supplied native-LAN WDS downlink and child reporting. Keep Mesh Connect testing with #23. | Keep the parent wired. Use a genuine UniFi child. Verify association, management DHCP, inform, traffic from a client behind the child, topology and recovery after recabling. Tagged mesh VLANs are future implementation work. |
| 3. Client Activity | Offer the on-demand link measurement tool alongside monitoring. Track the graph anomaly independently. | Compare aligned five-minute intervals, direction, physical uplink and client counters. The observed LAN2 traffic explains one sample. The historical controller spike remains unresolved. Change accounting only with a reproducer. |
| 4. Optional LuCI app | After CLI/status fields settle, deliver the noarch package, model catalogue, help, settings, bounded logs, asynchronous diagnostics and narrow RPC permissions. | Test clean install, upgrade, slow diagnostics, stopped daemon, Save/Apply and removal. Verify core-only operation and record compressed size. |
| 4. Packaging and release CI | Reuse both packagers. In the fork, first run tests and build unsigned core APKs per supported target plus one LuCI noarch APK. Verify package contents, dependencies, versions and SHA-256 manifest. Propose tag publication separately with maintainer agreement. | Produce artifacts on a hosted runner, install the matching pair on an AP and test upgrade from the previous release. Distinguish a PR build from a maintainer-authorized release. Package signing and release tags belong to the publishing project. **Status:** Fork workflow `dev-release.yml` at `c582c70` runs the tests, builds core APKs for eleven architectures and the LuCI noarch APK, verifies each with `apk verify --allow-untrusted` and checks `SHA256SUMS` before publishing prerelease `dev-0.3.1_p20261209-r15`. Installing the pair on an AP and the upgrade from the previous build are still to be recorded. |

## How to close the queue

1. Before opening each PR, fetch upstream main and relevant PR heads, search open and closed issues, and compare the actual diff. If another branch owns the same change, offer the test or patch there. Record its issue/PR URL and tested SHA in the corresponding row of this file.
2. Extract by behavior. Shared files such as `cmd/uow/main.go` and the init script contain several topics. Carry only the flags, implementation and tests needed for the current topic. Rebase dependent patches after their prerequisites merge.
3. Run formatting, vet and the full Go suite on a Linux runner permitting Unix sockets. Run LuCI contract tests for interface changes and package checks for install changes. The nine socket tests blocked in the local trial pass on GitHub's Ubuntu runner: "R11 integration tests" ran the full suite, `node tools/test-luci.js` and `tools/build.sh` cleanly at `c582c70` ([run](https://github.com/mucnet/unifi-openwrt/actions/runs/48242000430)). Topic branches are tested alone by pushing them with the CI-only workflow under `ci/<topic>`. That commit is never part of an upstream PR.
4. Add device findings to the existing [hardware table](../README.md#tested-devices) and capability changes to [What works](../README.md#what-works). Follow the [hardware guide](hardware-testing.md) and [contribution rules](../CONTRIBUTING.md). Include daemon, OpenWrt, Network and console versions when known. Distinguish a preview, a hardware readback and a successful client transaction.
5. After each merge, compare upstream with the pinned fork baseline by path and by behavior. Account for each remaining hunk as merged (link), already covered (upstream commit), pending (missing test or dependency), or fork-only (reason). Keep lab release numbers, download-host instructions and this tracking document in the fork. Carry reusable evaluation tools and development guidance with the corresponding feature. Completion means every difference has a recorded disposition and each claimed supported path has the appropriate evidence.
