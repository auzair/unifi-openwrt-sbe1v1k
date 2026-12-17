# Shared10 UniFi audit and verified fixes

**17 December 2026 · Fixes in [`34baa0f`](https://github.com/auzair/unifi-openwrt-sbe1v1k/commit/34baa0fb10f6b930acd8e77dbf2ce97c01b2155b) based on [main at `49d13c1`](https://github.com/auzair/unifi-openwrt-sbe1v1k/tree/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb) · Offline checks passed**

The original scan and neighbor failures now pass in the [tested source](shared10/source.sha256). Keep `manage_neighbors=0` on every AP running usteer. The agent can report wireless neighbors to UniFi without changing hostapd’s 802.11k list. **Main still accepts runtime commands with `apply=0`.** Sites requiring telemetry-only behavior should keep their compatible daemon and service together.

[Results and hashes](shared10/results.md) · [Run the tests](shared10/README.md) · [Build specification](BUILD-SPEC.md) · [Historical failures](shared10/baseline-49d13c1.md)

## Active radio reports

The [packet test](../internal/device/shared10_test.go) uses two active interfaces on the same wiphy. It passes the synthetic reading through collection, field mapping, adopted payload construction, encoding and decoding.

| Check | At `49d13c1` | After fixes |
|---|---|---|
| Measured memory after adoption | Correct when collection succeeded | Still correct. Total 2,072,018,944 bytes, used 1,042,018,944 and buffered 30,000,000. Missing or inconsistent memory omits the corresponding fields. |
| Empty collector | Template radio inventory leaked | No sample radio inventory or statistics. Explicit simulator behavior remains available. |
| Mixed in-use surveys in opposite orders | 5 and 6 GHz showed 2% and 0% | 25% and 10% in both `athstats` and `radio_table_stats`. Decimal MHz and shared-phy fallback are covered. |
| Active widths and stations | EHT320 fell back to 20 MHz | 160 and 320 MHz, one and zero stations. A disabled radio stays out of the active inventory. |
| Channel change | Utilization carried across channels | Zero until the same band and channel have a usable baseline. |

A failed collection still uses the previous snapshot to keep the inform running. [Runtime status](../cmd/uow/status.go) includes `last_sample` and `sample_cached`. LuCI marks cached readings separately from acknowledgements. A snapshot timestamp cannot prove every counter was present. See the [field map](field-map.md#reading-the-shared10-results).

## Scan and neighbor reporting

The [scan parser](../internal/openwrt/scan.go) selects enabled primaries by band before invoking `iw`. It filters the shared cache before deduplicating BSSIDs and filters survey entries before grouping by channel. A failed scan leaves the last good result in place. A missing survey retains its original timestamp. Auto-channel counts also stay separate across bands.

| Synthetic case | Earlier result | After fixes |
|---|---|---|
| 6535 MHz scan | Channel 0 | Channel 117 |
| 6535 MHz survey | No rows | Channel 117 at 6535 MHz |
| Mixed 5180 and 6535 MHz labeled `6e` | Only 5180 MHz | Only 6535 MHz. The 5 GHz control remains channel 36. |
| Same AP, 6 GHz channel 117 | 2992 MHz, class 81, PHY 7 | 6535 MHz, class 131, PHY 14. The 13-byte element for the synthetic BSSID is `020000000006af40000083750e`. |
| 6 GHz boundary and width cases | Absent from the old audit | 5935 MHz uses channel 2 and class 136. Channels 1 and 233 round-trip. Valid segments give 160 MHz centered on 6505 or 320 MHz centered on 6585 in the fixtures. |

The [neighbor encoder](../internal/openwrt/rrm.go) describes the primary 20 MHz channel and HE capability. The wider scan value comes from validated HE or EHT operation segments. Ambiguous or inconsistent wide-channel data falls back to a narrower supported reading. The fixtures use [hostap channel definitions](https://android.googlesource.com/platform/external/wpa_supplicant_8/+/518dd89047232a23d0487c67d6608a8fe642b32e/src/common/ieee802_11_common.c), [HE and neighbor information constants](https://raw.githubusercontent.com/greearb/hostap-ct/master/src/common/ieee802_11_defs.h) and [iw operation output](https://raw.githubusercontent.com/greearb/iw-ct/master/util.c).

### Who controls the hostapd list

The old [mock](shared10/runtime_test.go.in) captured a replacement containing only the local BSS after an empty scan. That would omit an existing peer. In the current tree the [scheduler](../cmd/uow/scan.go) skips publication by default, including after forced scans and reloads. The [new tests](../internal/openwrt/shared10_test.go) exercise both the default and the optional publisher alongside the [scanner tests](../cmd/uow/shared10_test.go).

- **With usteer**, leave `manage_neighbors=0`. This turns off the writer even if usteer is restarting. Saving a background scan preference cannot grant write access.
- **Standalone only**, `manage_neighbors=1` allows additions when no other service owns the list. A usteer executable, configuration, init script, process or ubus object suppresses writes. Missing bus access or invalid hostapd responses also stop the update.
- Existing peers must match exactly. A missing or changed peer blocks the entire replacement. The agent rechecks ownership and compares the local and peer entries immediately before writing. This deliberately leaves stale peers for their owner to resolve. The final read and write are separate operations, so never enable competing writers.

## LuCI and FT relay

The [UniFi status and log views](../packaging/luci/htdocs/luci-static/resources/view/unifi-openwrt) skip hidden and detached polling, coalesce overlapping reads and avoid replacing unchanged content. Browser checks covered a single changed row and a filtered log refresh. The RPC methods and ACL remained unchanged.

The [isolated FT tests](shared10/results.md#isolated-ft-relay-tests) passed on the baseline and edited source. Both used simulated endpoints, raw sockets and virtual links. Main continues to reject live FT relay activation. FT-over-MLO remains deferred. Nothing ran on real AP hardware.

## Upgrade compatibility

Using the new service with an old binary would pass an unknown flag. The mocked installer refused a binary-only update with the `49d13c1` and `1c614f2` init scripts. Daemon, init, configuration, synthetic adoption state and restart log stayed identical. The matching-service update passed. Keep one identity and the configured state path. The standalone default is `/etc/unifi-openwrt/state`. The legacy default is `/root/uow-telemetry-state`.

The ARM64 daemon reported `management_build=false` and rejected `-telemetry-only`. The service fixture produced identical arguments with `telemetry_only=1` and with that key absent. The [package hooks](../packaging/openwrt/unifi-openwrt-sbe1v1k/Makefile) can restart an enabled service. No package was installed.

## What changed in the base commit

| Boundary | Behavior at `49d13c1` | Evidence |
|---|---|---|
| Provisioning | The main binary rejects `apply=1`, mesh uplink, the portal, FT relay and SNMP configuration. The planner can report proposed changes. It returns before applying them in preview. | [Mode validation](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/cmd/uow/mode.go#L7-L23), [preview return](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/cmd/uow/main.go#L1006-L1045), [service checks](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/tools/check-service.sh#L70-L121). The synthetic plan proposed one change and the fixture saw no UCI write. |
| Runtime actions | The agent dispatches actions whenever it has an AP client. A mock recorded a disconnect and a 90-second fallback ban. The decoder queued restart, scan, spectrum scan and locate. No restart or scan was dispatched by the decoder fixture. | [Dispatch](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/cmd/uow/main.go#L595-L618), [action handler](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/cmd/uow/main.go#L1222-L1271), [test](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/cmd/uow/mode_test.go#L49-L110), [decoder probe](shared10/runtime_test.go.in#L16-L44). |
| Blocks and saved state | Where available the agent uses hostapd’s runtime deny list. The fallback uses a timed ban. The loop can refresh stored blocks every 30 seconds. A local agent also starts LED handling and checks saved configuration for encrypted remote syslog. | [Hostapd paths](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/internal/openwrt/actions.go#L47-L98), [startup](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/cmd/uow/main.go#L490-L526), [syslog conditions](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/cmd/uow/main.go#L1664-L1703). These are code paths, with only the fallback ban exercised here. |
| Firmware and adoption | The upgrade handler records a reported version and simulated boot time. It downloads nothing. A device reset clears adoption state. Neither request queued an AP reboot in the decoder test. A restart request did. | [Session behavior](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/internal/device/session.go#L489-L514) and [command handling](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/internal/device/session.go#L531-L550). |
| Scan scheduling | The wrapper enables background scans by default, with a 16 MiB available-memory threshold. The 15-minute background scan skips radios with clients or a mesh uplink. Controller requests use the forced path, including when periodic scanning is disabled. At this pin, completed scans could replace the 802.11k list. The fixes gate this separately. | [Service defaults](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/packaging/files/etc/init.d/unifi-openwrt#L54-L89), [busy check and scheduler](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/cmd/uow/scan.go#L34-L108), [requested scan](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/cmd/uow/main.go#L1252-L1256). No RF traffic was generated. |
| LuCI | Status labels preview as runtime commands plus configuration preview. Main keeps apply read-only while exposing background scans, LED controls and verbose planning. | [Settings](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/packaging/luci/htdocs/luci-static/resources/view/unifi-openwrt/settings.js#L9-L30), [contract checks](https://github.com/auzair/unifi-openwrt-sbe1v1k/blob/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb/tools/test-luci.js#L25-L57). |

## Source accounting

The [183 fork files](shared10/coverage.tsv#L139-L321) include 132 Go files. The audit compared all 28 changed paths since `1c614f2` and traced the affected launch, collection, mapping, session, action and packaging paths. The [137 legacy files](shared10/coverage.tsv#L2-L138) at `4fb0f81` remain a historical comparison. The legacy Linux suite was not rerun for this revision. Inventory hashes cover committed files before any local changes. Candidate line numbers are a search aid and do not measure executed code.

The [source manifest](shared10/source.sha256) lists all 20 code, packaging and test inputs that differ from the fork pin. The historical coverage file still describes the original revisions.
