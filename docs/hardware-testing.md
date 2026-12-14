> Imported reference from mucnet/unifi-openwrt at 441bd106. Hardware results and branch/release names below belong to that fork. See [our integration record](fork-integration.md) for this project.

# Testing on OpenWrt hardware

Use the [feature table](../README.md#what-works) to choose a test. Record the board revision, switch backend, radio driver, OpenWrt version, daemon and LuCI builds, adopted model, UniFi Network version and console alongside the result. Add observed results to the existing [device row](../README.md#tested-devices). Include the stage reached if the run stopped during preview or association.

For r9 and newer, use `tools/update-evaluate.sh /tmp/package.apk SHA256`
on the AP after copying the script and the package over. It stops the daemon,
disables provisioning, verifies the package checksum and reports bounded,
non-secret diagnostics. Invoke with no arguments for evaluation only.

Test on an isolated AP with wired management and local recovery access. Back up the configuration and retain the previous APK. Do not factory-reset or forget an adopted AP to upgrade. Never publish raw state files, passwords, SNMP credentials or MAC/IP inventories.

## Install and baseline

For an APK installation, choose the build for the device architecture. Copy the package and `tools/update-evaluate.sh` from the source tree of the same release tag to the AP. Releases contain only the packages and `SHA256SUMS`. With the verified absolute package path in `APK` and its release checksum in `SHA256`, run:

```sh
sh /tmp/update-evaluate.sh "$APK" "$SHA256"
```

Keep the script's private backup securely off-device. On an already installed device, `sh /tmp/update-evaluate.sh` alone collects a baseline. Confirm a fresh successful inform with `uow -status`. On an opkg installation use the [installation instructions](../README.md#setup-point-it-at-your-ap-pick-a-model-click-adopt) for that release.

Verify country matches the installation location before enabling wireless provisioning. Check adoption, management IP, route, overlay and all existing clients. Keep `apply=0` throughout the monitoring tests.

## Controller and monitoring tests

| Test | Expected outcome |
|---|---|
| LED off/on five times, wait for each change | Status and selected activity LEDs extinguish and restore; AP stays connected |
| Locate then stop, while enabled and while disabled | All supported selected LEDs flash; original activity or blackout returns |
| Change LED setting during Locate | Locate continues until canceled, then most recent LED setting is honored |
| Restart service while locating | Original activity settings recover; subsequent controller state is respected |
| Move one test cable between every physical jack | Correct link, speed and client attribution; uplink remains unchanged |
| Disconnect test client, then reconnect | Client eventually disappears/reappears; no upstream clients shown as local wired clients |
| LLDP | Real upstream switch/port, or no neighbor when discovery is unavailable |
| Reboot, DHCP renewal, 30 min idle | Same adoption identity, stable informs, no repeated service restarts |
| Temperature | Available hwmon/thermal sensors in CLI; no invented controller temperature field |

```sh
uci set unifi-openwrt.main.inform_trace=1
uci commit unifi-openwrt
/etc/init.d/unifi-openwrt restart
logread -f
# separate session
for l in /sys/class/leds/*; do echo "=== ${l##*/} ==="; cat "$l/trigger" "$l/brightness"; done
swconfig dev switch0 show # legacy switches only
swconfig dev switch0 get arl_table # where supported
lldpctl -f json0
```

Disable inform tracing after the test. On DSA devices use `ip link show`, `bridge link` and `bridge vlan show` if available. Do not assume port names or switch indices are identical across boards.

## SNMP (optional independent feature)

Install the supported SNMP package, e.g. `apk add snmpd-ssl`, and ensure no competing daemon is listening. Enable SNMP in the controller, accepting the configured community literally. Prefer a unique monitoring community or SNMPv3; do not expose UDP 161 to untrusted networks.

```sh
uci set unifi-openwrt.main.apply_snmp=1
uci set unifi-openwrt.main.snmp_temperature=1
uci commit unifi-openwrt
/etc/init.d/unifi-openwrt restart
netstat -lnup | grep ':161'
```

From a trusted monitoring host with Net-SNMP tools, replace the example address (and set the community locally):

```sh
snmpget -v2c -c "$COMMUNITY" 192.0.2.10 .1.3.6.1.2.1.1.3.0
snmpget -v2c -c "$COMMUNITY" 192.0.2.10 .1.3.6.1.2.1.1.5.0
snmpwalk -v2c -c "$COMMUNITY" 192.0.2.10 .1.3.6.1.4.1.8072.1.3
```

Verify correct community works, incorrect community fails, disabling controller SNMP stops the managed listener, and enabling it restores access. Confirm temperatures only if sensors and the optional extension are available.

## Provisioning preflight (no writes)

```sh
uow -validate /etc/unifi-openwrt/state/system_cfg.txt
echo "exit=$?"
```

Exit zero means the VLAN preflight passed, not that every controller feature is supported. A nonzero exit is a stop condition. For legacy swconfig tagged WLANs, the uplink must be unambiguous. By default each VLAN must already have both CPU and uplink tagged in live and committed switch configuration. Explicit logical WLAN mappings may be added with `wlan_vlan_map` (see internals). `legacy_auto_trunk=1` permits additive entries when all topology and capacity checks pass. Verify the upstream switch allows these tags and the native VLAN remains the management LAN. Review the printed trunk and WLAN network operations with `apply=0`; never enable provisioning when validation fails.

On an isolated test site only, assign a single untagged test SSID to this AP, with correct country and known supported encryption. Re-run preflight. With local recovery access and backup, enable `apply=1` only after review. Confirm association, DHCP, gateway reachability, DNS, authentication, existing wired clients and inform health. Exercise separate changes to SSID, channel, width and security, one at a time; verify actual association and no management loss. For a tagged test SSID, have an administrator establish a dedicated test trunk and DHCP network beforehand, then rerun the preflight. Verify the client is in the intended VLAN, cannot reach disallowed networks, and cannot obtain a lease from the native LAN. Remove the test SSID and verify only managed VLAN interfaces are removed. Check reboot persistence.

## Ethernet port profiles

Choose the test for the actual switching hardware.

| Hardware | What to exercise | Evidence to record |
|---|---|---|
| Legacy swconfig | Identify CPU, management uplink and downlink jacks from board metadata and live link changes. Preview a native VLAN change on one downlink and a tagged VLAN on that same jack. | After apply, read the live PVID and VLAN membership. With Wi-Fi disconnected, renew the wired lease. Verify the native subnet, then use a tagged client for the allowed VLAN and check an excluded VLAN. Check management and an untouched jack. |
| DSA | Identify user ports and the uplink using netdev and bridge membership. Test a tagged WLAN against a known upstream trunk. | Record an anonymized WLAN label, band, bridge membership, client lease and DNS result. Track DSA Ethernet profile programming in [upstream PR #25](https://github.com/antoniocosta/unifi-openwrt/pull/25). |
| Single Ethernet port | Use the sole jack as the uplink and exercise native and tagged WLANs with a wireless client. | Record association to the test AP, lease, gateway and DNS for each network. Mark downlink jack tests inapplicable. |

On all three, confirm the management path survives reprovisioning and reboot. Test removal of a legacy profile against the original port membership. For a tagged WLAN, a successful association and a DHCP lease from the intended subnet establish different things. Verify both on the same client. For guest isolation use a known disallowed destination and a permitted control destination.

## Mesh roles

| Role under test | Setup | Passing result |
|---|---|---|
| Mesh Connect | Keep a known working parent wired. Enable site meshing and Mesh Connect for the OpenWrt child. Remove its wired uplink. | It joins the intended parent, stays reachable from the controller and passes native LAN traffic from a client. Reconnecting the cable restores wired operation. Record the radio driver and channel. |
| Mesh Parent | Keep the OpenWrt parent wired. Enable site meshing and Mesh Parent, check for the controller downlink, then review and apply the plan. Use a genuine UniFi child with Mesh Connect enabled and disconnect the child's cable. | The child appears on the downlink, obtains management connectivity and informs through it. A client behind the child gets native LAN DHCP and passes traffic. Check that the controller names the intended parent and that service recovers when the child is recabled. |

Record association, data forwarding and controller topology individually. The BE800 and E4200 v2 [device reports](../README.md#tested-devices) illustrate why mesh results include the driver and whether another WLAN shared the uplink radio. Record skipped runs and their reason, including a provisioning memory guard, without weakening the guard. Use the [link counter procedure](check-link.md) for traffic reporting.

## Recovery and CI

If behavior regresses, stop provisioning via local wired access, set `apply=0`, restart the service and reinstall the previous known-good APK (using `apk add --allow-untrusted --force-old-apk` if needed). Restore the backup only if required and with local recovery access. Verify adoption and management before resuming.

On a development machine: `gofmt -l .`, `go vet ./...`, `go test ./...`, `go test ./... -race` (supported native architecture). The test environment must permit Unix-domain sockets; do not treat skipped tests as a full pass. Run multi-architecture builds and repeat hardware checks on legacy swconfig, DSA, and a single-port AP before upstream submission.
