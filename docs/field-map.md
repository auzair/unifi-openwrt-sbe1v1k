# How OpenWrt readings reach UniFi

For an adopted SBE1V1K with `apply=0`, start with the [collector](../internal/openwrt/collect.go), follow the values into [Snapshot.Fields](../internal/openwrt/unifi.go), then check [Session.Payload](../internal/device/session.go) for the report sent to the controller. A controller graph can combine several fields or compute a rate across reports.

## System and Ethernet

| Report field | Source and interpretation |
| --- | --- |
| `mac`, `ip`, `gateway_ip`, `model` | The service reads the bridge MAC from `br-lan`. Address and route information come from OpenWrt. The configured model defaults to `U7PRO` for compatibility. |
| `sys_stats` | Load averages and memory in bytes come from `ubus call system info`. Used memory equals total minus free, buffered and cached memory. Compare `mem_total` directly with the AP’s `memory.total`. |
| `system-stats` | CPU and memory percentages and uptime. CPU usage comes from successive `/proc/stat` readings. A plausible graph alone cannot confirm the raw `sys_stats` values. |
| `port_table[].port_idx`, `ifname`, `up`, `speed`, `full_duplex` | Match each physical jack to its interface before interpreting the port number. Sysfs reports link state, negotiated speed and duplex. Port numbering stays tied to the jack when a cable moves. |
| `port_table[].media`, `speed_caps` | Supported modes from `ethtool` describe port capability. A 10 GbE jack can negotiate at 1 Gb/s. |
| `port_table[].mac_table` | The bridge forwarding database associates learned MACs with bridge ports. A controller can retain the last connection on a port while drawing the client under an upstream device. |
| `if_table` and uplink counters | Interface statistics in sysfs supply byte and packet totals. Compare changes between reports when checking traffic rates. |
| `lldp_table` | The agent reads `lldpctl -f json0`. With several neighbors on the uplink, it keeps those advertising the default gateway’s management IP. LAN neighbors remain eligible. |

## Radios and clients

| Report field | Source and interpretation |
| --- | --- |
| `radio_table`, `support_wifi6e` | OpenWrt wireless status, iwinfo and `iw dev` supply channel, width and active bands. Preview omits disabled radios and radios with no enabled BSS. Check for an active 6 GHz interface when 6E is missing. |
| `nss`, MIMO, `is_11be` | The TX antenna mask from `iw phy` supplies the stream count. A mask of `0xf` has four set bits. Supported modes from iwinfo identify EHT capability. |
| `radio_table_stats`, `athstats` | Survey deltas supply channel utilization. Check active channels, transmit power and station totals against the corresponding interface. |
| `min_txpower`, `max_txpower`, `tx_power` | A 6 GHz iwinfo power list containing the sentinel `255` triggers a lookup of the regulatory maximum for the current frequency. A lower bound of zero in that case means unknown. Current transmit power is a separate reading. |
| `vap_table[].id`, `essid`, `bssid`, `channel` | Match each active BSS to its UniFi WLAN short ID via `wlan_ids` or the saved controller configuration. OpenWrt can keep an SSID active even when its controller counterpart is disabled. |
| `vap_table[].sta_table` | iwinfo associations and hostapd client data supply signal, noise, rate, MCS, width and counters. Check that the active BSS has a hostapd ubus object. |
| `tx_retries_mov`, `wifi_tx_attempts_mov`, `wifi_tx_dropped_mov` | Station packet, retry and failure counters feed per-report changes. VAP totals and client deltas cover different scopes. |
| `radio_table[].scan_table` | Only BSSes on the requested band enter the scan cache. The primary frequency determines the channel. Valid 6 GHz HE/EHT operation segments supply the center and width. |
| `radio_table[].spectrum_table` | Per-band 20 MHz survey rows and 40/80 MHz blocks with complete coverage. `spectrum_table_time` measures the age of the survey even if a later BSS scan produced no survey. |

### Reading the Shared10 results

The [adopted packet test](../internal/device/shared10_test.go) covers measured memory, EHT160/EHT320 and channel utilization. Invalid or incomplete memory readings omit the memory fields. Survey counters must come from the matching in-use MHz block. A missing baseline, counter reset or channel change can produce zero utilization. Zero alone does not establish an idle radio.

Check `last_sample` and `sample_cached` in local runtime status alongside `last_successful_inform`. A collection error can leave the previous snapshot in use even when the controller accepts a new inform. LuCI labels a cached reading. These fields describe snapshot collection, not the freshness of every statistic.

The [scan fixture](../internal/openwrt/shared10_test.go) checks 6535 MHz on channel 117 independently of the active-radio width. UniFi receives scan rows with `manage_neighbors=0`. That setting leaves hostapd’s neighbor list untouched. See the [offline results](shared10/results.md).

AirView is unavailable. See [observed results and limits](lab-validation.md) for checks that distinguish reporting errors from controller display behavior.
