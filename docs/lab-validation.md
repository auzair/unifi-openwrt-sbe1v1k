# SBE1V1K telemetry observations

These observations come from the earlier telemetry agent on two [Askey SBE1V1K units](../README.md#tested-hardware) using the U7 Pro compatibility profile. They cover adoption and reporting. The public installer, package upgrade path and optional management mode still need separate hardware validation.

| Check | Earlier hardware result | What to verify on another build |
| --- | --- | --- |
| Adoption and configuration | Both units remained adopted in telemetry mode. Existing OpenWrt configuration files matched their pretest hashes. | Wait for a fresh inform after restart. Check the existing device record, running mode and local configuration hashes. |
| Memory and load | An earlier bug replaced measured values with simulator defaults after adoption. A separate percentage graph could still look plausible. | Compare the same report’s raw memory total and load with OpenWrt. The [serialization regression test](../internal/device/telemetry_test.go) checks the final payload. |
| Wireless | Active 5 and 6 GHz interfaces reported 4×4 EHT. Clients appeared under their associated AP with channel and signal. An inactive radio was omitted from the report. | Compare active BSSs, WLAN IDs and stations locally. A stale controller row may outlive the report that created it. |
| Radio power | The driver returned `255` for the 6 GHz limits. The agent reported the current frequency’s regulatory maximum and an unknown minimum. | Compare with `iw phy` for the current frequency. Do not assume the same limit applies in another regulatory domain. |
| LLDP | The agent filtered extra uplink neighbors while retaining a directly connected LAN neighbor. | Compare LLDP management addresses with the AP’s default gateway and check the reported local port. |
| Wired topology | A learned client appeared in the bridge database and the correct port’s `mac_table`. UniFi retained the port’s `last_connection` but drew the client upstream. | Check bridge learning, the emitted port row and the controller view separately. The U7 Pro profile does not guarantee switch-style placement. |

Use the [field map](field-map.md) to trace a discrepancy. Keep raw reports, client records, controller replies, adoption state and backups private. Publish only sanitized results.
