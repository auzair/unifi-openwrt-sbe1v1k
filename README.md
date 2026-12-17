# UniFi integration for the Askey SBE1V1K — develop

[![Linux tests and ARM64 build](https://github.com/auzair/unifi-openwrt-sbe1v1k/actions/workflows/check.yml/badge.svg)](https://github.com/auzair/unifi-openwrt-sbe1v1k/actions/workflows/check.yml)

Run an Askey SBE1V1K on OpenWrt and see its radios, clients and Ethernet links in stock UniFi Network. The agent runs on the AP, reports through `/inform` and appears as a **U7 Pro** for compatibility. No browser extension, controller patch, database edit or UniFi API key is required.

**With `apply '0'`, UniFi can still reboot the AP, disconnect or block clients, run RF scans and control LEDs.** The agent also maintains neighbor reports and forwards encrypted syslog when requested. It previews proposed OpenWrt changes and saves adoption state and controller replies locally. Both branches refuse UniFi firmware images.

This branch defaults to preview. Only `develop` accepts `apply '1'` to provision OpenWrt settings. See [development management mode](#development-management-mode).

## What appears in UniFi

| View | What this fork reports |
| --- | --- |
| Radios | Active 5 and 6 GHz radios, Wi-Fi 7 capability, measured stream count, channel, width and transmit power. Disabled radios are omitted. Preview also omits radios with no enabled interface. |
| Clients | Associated stations under their AP, including channel, signal, negotiated rates, retries and traffic counters when the driver provides them. |
| Ethernet | `wan` as the uplink on Port 1. `lan1`, `lan2` and `lan3` are Ports 2–4. The agent distinguishes port capability from negotiated speed. |
| Topology | LLDP neighbors on physical ports. When multiple chassis appear on `wan`, only neighbors advertising the default gateway's management IP are retained there. |
| System | Measured memory, load averages, uptime and CPU usage. The final adopted report preserves the collected radio statistics. |

**Known limits.** UniFi can retain a wired client on a LAN port and still draw it below the upstream switch or gateway. The `U7PRO` profile lacks the switch functionality used by in-wall models. The controller decides when links animate. AirView is unavailable. OpenWrt remains the source of hardware information.

## Integrated fork improvements

This fork combines the outstanding work reviewed from mucnet, girthub,
aidanrigoni and rbferreira. [Provenance and integration notes](docs/fork-integration.md)
record the pinned source commits, overlaps and validation limits.

On `develop`, Mesh Connect waits for all wired `br-lan` members to lose link
for 20 seconds. A connected LAN client can prevent wireless failover.
Mesh Parent and ordinary wired operation are independent of this check.

| Feature | `main` | `develop` |
| --- | --- | --- |
| Measured Askey telemetry, WAN LLDP, 4×4 5/6 GHz and Ethernet capabilities | Enabled | Enabled |
| Atomic controller-state writes, bounded history, cached configuration parsing and inform timing | Enabled | Enabled |
| `uow -doctor`, `-status`, `-temperature`, optional LuCI diagnostics | Available | Available |
| IPv6 controller addresses | Supported | Supported |
| LAN discovery for adoption | Off by default | Off by default |
| Stable port numbering and per-port Ethernet telemetry | Available | Available |
| Runtime commands and provisioning preview | Enabled | Enabled |
| OpenWrt provisioning, port VLANs, RADIUS, guest portal, mesh, FT relay and SNMP configuration | Rejected | Explicit opt-in |
| Persistent provisioning rollback and boot recovery | Inactive | Required for OpenWrt apply |

Both the CLI and the service default to `apply=0`. Background scans skip busy radios and respect the memory guard. Set `background_scan=0` to disable periodic scanning. Controller-requested scans remain available.

**Upgrading from a telemetry-only build** requires replacing the daemon and init script together. Remove `-telemetry-only` from custom launchers and `telemetry_only` from manual configurations. An old UCI entry cannot suppress runtime commands. Review saved client blocks, LED settings and encrypted log forwarding before restarting an adopted AP.

The optional LuCI package exposes status, cached diagnostics and bounded logs.
Its provisioning controls are unavailable with a main-branch binary. The doctor
reports the installed Wi-Fi package, visible hostapd ubus objects and sockets,
physical ports and whether a WAN LLDP neighbor advertises the default gateway.
Local temperature diagnostics do not create an AirView or temperature panel in UniFi.

## Development management mode

No new management feature in this integration has been tested on the live Askey APs. The controls below are available for future lab testing. A radio disabled in OpenWrt stays disabled and hidden, including the 2.4 GHz radio.

Start with a development binary and the development service script installed together. The package and SSH installer include the persistent recovery helper and enable its early boot service for this build. An existing SSH install with a different service script requires an explicit migration; `--binary-only` refuses that mismatch. Keep a wired management path when testing provisioning.

| Mode | UCI settings in `unifi-openwrt.main` |
| --- | --- |
| Runtime commands and configuration preview (default) | `apply=0`, saved provisioning options ignored |
| Apply supported controller settings | `apply=1` |
| Guest portal, Mesh Connect or FT relay | Apply mode plus `portal_listen=:8882`, `mesh_uplink=1` or `ft_relay=1`, respectively |
| Mesh Parent | Apply mode plus `mesh_downlink=1`, `mesh_uplink=0` and compatible controller mesh settings |
| Apply SNMP even if the WLAN plan is blocked | `apply=1` plus `apply_snmp=1`, optionally `snmp_temperature=1` |

**SNMP service handoff.** When provisioning is enabled and an agent-managed SNMP configuration exists, the service stops and disables OpenWrt's own `snmpd` to free port 161. Returning to preview does not re-enable it. If you install `snmpd` later, reload `unifi-openwrt` to start the managed instance.

On the CLI, use `-apply` to provision or omit it to preview. Portal, mesh uplink and FT also require their individual flags. LuCI enables provisioning controls only when the binary reports management capability. Before applying, the daemon requires the persistent rollback helper, its boot hook and no pending recovery. Provisioning retains the Wi-Fi and controller-reachability checks and may reload Wi-Fi or networking.

Enterprise WLAN support needs a compatible full `wpad` package and a reachable RADIUS server. These features use the same integration sources and test limitations recorded in [the integration notes](docs/fork-integration.md).

## Before installing

**Already running `/usr/bin/unifi-wrt`?** Follow the [legacy migration guide](docs/legacy-migration.md) first. The executable and default adoption-state directory changed. A binary-only update cannot migrate the old service.

This project targets the OpenWrt board ID `askey,sbe1v1k` on `qualcommbe/ipq95xx`. It does not flash OpenWrt. You need an existing, working AP with `wan` bridged into `br-lan`, SSH access and an accessible UniFi Network controller. Check the AP first.

```sh
cat /tmp/sysinfo/board_name
ubus call system board
ubus list 'hostapd.*'
ubus call iwinfo devices
lldpcli show neighbors
```

- The AP needs `iw`, `ethtool`, `jsonfilter`, `hexdump`, `rpcd-mod-iwinfo` and `lldpd` with `lldpctl`. The tested APs use `wpad-openssl`. The SSH installer does not replace packages or restart Wi-Fi.
- Bind `lldpd` to `wan`, `lan1`, `lan2` and `lan3`. Verify that the actual upstream neighbor is visible on `wan`. Filtering affects the report sent to UniFi. It leaves the raw LLDP neighbor list intact.
- If you already run another `unifi-openwrt` service, keep its private state and configuration. The SSH installer refuses to replace an existing installation during first setup. Do not run two agents for the same AP.
- Use a trusted management network. The default inform destination uses TCP 8080. The agent's adoption responder listens on TCP 2222, separate from OpenWrt SSH.
- Leave `discovery=0` for normal adoption. With `discovery=1`, an unadopted AP announces itself for up to 15 minutes at service start or after removal from UniFi. Set `discovery_from` to the controller address or CIDR. Leaving it empty allows any host on the AP's subnet to adopt during that window. [Discovery details](docs/internals.md#discovery)

## Build and install one AP

On a Mac or Linux machine with Git and Go 1.26 or newer, run the following from a fresh checkout. Use this fork's `main` branch. Tags inherited from upstream predate the SBE1V1K changes.

```sh
git clone https://github.com/auzair/unifi-openwrt-sbe1v1k.git
cd unifi-openwrt-sbe1v1k
sh tools/build.sh
cp packaging/files/etc/config/unifi-openwrt ap.local.config
```

Edit `ap.local.config` before installing. Use your own controller address, AP name and WLAN mappings. The addresses and names below are examples.

```uci
config unifi 'main'
    option enabled '1'
    option apply '0'
    option model 'U7PRO'
    option hostname 'Askey AP'
    option inform_url 'http://192.0.2.1:8080/inform'
    option state_dir '/etc/unifi-openwrt/state'
    option uplink_port 'wan'
    option wlan_ids 'Example=2,Example Guest=3'
```

`wlan_ids` pairs each existing OpenWrt SSID with its UniFi WLAN's numeric short ID. The agent can also read matching IDs from a controller reply. An explicit mapping helps when the controller omits a WLAN, for example when it is disabled in UniFi but active in OpenWrt. Omit the option when automatic matching works. Do not put Wi-Fi passwords in this file. SSIDs containing `,` or `=` cannot use the explicit mapping format.

Replace `192.0.2.6` with the AP address and run this command from the checkout.

```sh
sh deploy/install.sh 192.0.2.6 ap.local.config
```

The installer checks the board, hashes and requested provisioning mode, installs `/usr/bin/uow`, `/etc/init.d/unifi-openwrt` and `/etc/config/unifi-openwrt`, then starts the service. Adopt the pending AP in UniFi Network. Give each AP its own configuration and state. Never copy the adoption directory between APs or publish it.

For an OpenWrt package build, see [Packaging](docs/packaging.md). Choose one installation method per AP.

## Verify and update

Use the [telemetry field map](docs/field-map.md) to match UniFi readings to OpenWrt. The [earlier hardware results](docs/lab-validation.md) explain how to distinguish a missing measurement from a controller display limitation.

Run these checks over SSH on the AP.

```sh
/etc/init.d/unifi-openwrt status
uci -q get unifi-openwrt.main.uplink_port
iw dev
ubus call system info
logread -e unifi-openwrt
```

Confirm the AP is online and its channels match `iw dev`. Check a connected wireless client under the expected AP. If clients are absent, compare the active `hostapd` objects, SSIDs and WLAN IDs. If 6 GHz power reports `255` through `iwinfo`, the agent uses the current frequency's `iw phy` maximum when available. A reported minimum of `0` means the lower bound is unknown in this case.

For an existing **SSH installation of this fork**, use `--binary-only` only when the installed init script matches this checkout. If it differs, back up the adoption state and use the [manual migration guide](docs/legacy-migration.md) to update both files.

```sh
git pull --ff-only
sh tools/build.sh
sh deploy/install.sh 192.0.2.6 --binary-only
```

The update restarts only `unifi-openwrt` and prints a backup directory on the AP. To restore the saved binary before reboot, substitute the printed directory in these AP-side commands.

```sh
cp -p /tmp/unifi-wrt-prev.XXXXXX/agent /usr/bin/uow.restore
mv /usr/bin/uow.restore /usr/bin/uow
/etc/init.d/unifi-openwrt restart
```

## Tested hardware

| Device | Hardware | OpenWrt | Adopted as | UniFi | Tested |
| --- | --- | --- | --- | --- | --- |
| [Askey SBE1V1K](https://github.com/openwrt/openwrt/commit/31c49dd07660a8c9a3b8a34f6fb66ec37244c948) | Qualcomm IPQ9570, `ath12k`, Wi-Fi 7 | Custom SNAPSHOT, kernel 6.18.66 | U7 Pro (`U7PRO`) | Network 11.1.61 on UDM Pro | [@auzair](https://github.com/auzair) tested two APs with the telemetry modifications. Both reported 4×4 5 and 6 GHz, wireless clients, four Ethernet ports and the OpenWrt RAM total. |

Both units report `IPQ9570` in `/sys/devices/soc0/machine`. The [OpenWrt device tree](https://github.com/openwrt/openwrt/blob/main/target/linux/qualcommbe/dts/ipq9570-sbe1v1k.dts) uses the shared `qcom,ipq9574` compatibility string.

We ran the read-only `owprobe` from [upstream 0134660](https://github.com/antoniocosta/unifi-openwrt/tree/0134660334713bc78a339292cc9210cb031c2b6f) and this fork on both units. Both probes found the active stations and four ports. Upstream reported `255` for both 6 GHz power limits, called every port gigabit and included an empty 2.4 GHz radio on one unit. This fork reported a 30 dBm upper limit, distinguished the 10 and 2.5 GbE ports and omitted the empty radio. The results describe these two setups.

Adoption was verified with the modified telemetry agent. Unmodified upstream adoption, provisioning and mesh were outside this test. The public installer and APK were tested off-device only.

## Development

Run `sh tools/check.sh` on Linux for formatting, module verification, vet, Go tests, service and installer checks and an ARM64 build. Tests use synthetic or sanitized data and need no controller access.

See [how the telemetry works](docs/internals.md), [how to review upstream changes](docs/upstream.md) and [contributing](CONTRIBUTING.md). This fork builds on [Antonio Costa's unifi-openwrt](https://github.com/antoniocosta/unifi-openwrt). The upstream project also supports controller management and additional hardware.

This independent project is unaffiliated with Ubiquiti and OpenWrt. UniFi's unofficial device protocol can change between controller versions. See the [GPL-2.0-or-later license](LICENSE), [third-party notices](NOTICE) and [upstream contributor credits](https://github.com/antoniocosta/unifi-openwrt/blob/1b9c925eeea65000ea4c51ddd0f5bea718890848/README.md#credits).
