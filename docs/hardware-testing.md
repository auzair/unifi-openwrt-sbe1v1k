> Imported reference from mucnet/unifi-openwrt at 441bd106. Hardware results and branch/release names below belong to that fork. See [our integration record](fork-integration.md) for this project.

# Testing on OpenWrt hardware

Use the [feature table](../README.md#integrated-fork-improvements) to choose a test. Record the board revision, switch backend, radio driver, OpenWrt version, daemon and LuCI builds, adopted model, UniFi Network version and console alongside the result. Add observed results to the existing [device row](../README.md#tested-hardware). Include the stage reached if the run stopped during preview or association.

For APK upgrades, use `tools/update-evaluate.sh /tmp/package.apk SHA256`
on the AP after copying the script and the package over. It stops the daemon,
disables provisioning, verifies the package checksum and reports bounded,
non-secret diagnostics. Invoke with no arguments for evaluation only.

Test on an isolated AP with wired management and local recovery access. Back up the configuration and retain the previous APK. Do not factory-reset or forget an adopted AP to upgrade. Never publish raw state files, passwords, SNMP credentials or MAC/IP inventories.

## Install and baseline

For an APK installation, choose the build for the device architecture. Copy the package and `tools/update-evaluate.sh` from the source tree of the same release tag to the AP. Releases contain only the packages and `SHA256SUMS`. With the verified absolute package path in `APK` and its release checksum in `SHA256`, run:

```sh
sh /tmp/update-evaluate.sh "$APK" "$SHA256"
```

Keep the script's private backup securely off-device. On an already installed device, `sh /tmp/update-evaluate.sh` alone collects a baseline. Confirm a fresh successful inform with `uow -status`.

Verify country matches the installation location before enabling wireless provisioning. Check adoption, management IP, route, overlay and all existing clients. Keep `apply=0` throughout the monitoring tests.

## Controller and monitoring tests

On either branch, use an isolated AP with `apply=0`. Verify that a controller change appears in the preview and leaves the wireless, system and network configurations unchanged. Runtime commands can interrupt service. Test Reconnect, Block and Unblock on a dedicated client, then check LED and Locate operations.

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
ip link show
bridge vlan show
lldpctl -f json0
```

Disable inform tracing after the test. Compare the bridge members with the physical jack labels.

## SNMP on develop

Use an isolated AP already approved for `apply=1` after reviewing its entire plan. SNMP requires provisioning. The optional `apply_snmp=1` allows SNMP updates even when the WLAN plan is blocked.

Install the supported SNMP package, e.g. `apk add snmpd-ssl`, and ensure no competing daemon is listening. Enable SNMP in the controller, accepting the configured community literally. Prefer a unique monitoring community or SNMPv3; do not expose UDP 161 to untrusted networks.

```sh
[ "$(uci -q get unifi-openwrt.main.apply)" = 1 ] || exit 1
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

Stop if validation fails. Review the proposed WLAN network operations with `apply=0`. Resolve ambiguous memberships with `wlan_vlan_map` and verify that the upstream switch allows the required tags while preserving the native management VLAN.

On an isolated test site only, assign a single untagged test SSID to this AP, with correct country and known supported encryption. Re-run preflight. With local recovery access and backup, enable `apply=1` only after review. Confirm association, DHCP, gateway reachability, DNS, authentication, existing wired clients and inform health. Exercise separate changes to SSID, channel, width and security, one at a time; verify actual association and no management loss. For a tagged test SSID, have an administrator establish a dedicated test trunk and DHCP network beforehand, then rerun the preflight. Verify the client is in the intended VLAN, cannot reach disallowed networks, and cannot obtain a lease from the native LAN. Remove the test SSID and verify only managed VLAN interfaces are removed. Check reboot persistence.

## Ethernet port profiles

Use an isolated SBE1V1K on `develop` with wired recovery access. Confirm that `wan` stays on port 1 and `lan1` through `lan3` stay on ports 2 through 4. Test one downlink at a time. Compare the native VLAN, tagged membership and link status against `bridge vlan show` and the controller report. Verify the test client receives the expected lease and can reach allowed destinations. Check that disallowed destinations stay isolated. Restore the original profile and verify management connectivity after reprovisioning and reboot.

## Mesh roles

| Role under test | Setup | Passing result |
|---|---|---|
| Mesh Connect | Keep a known working parent wired. Enable site meshing and Mesh Connect for the OpenWrt child. Disconnect every wired bridge member on the child for at least 20 seconds. | It joins the intended parent, stays reachable from the controller and passes native LAN traffic from a client. Reconnecting the cable restores wired operation. Record the radio driver and channel. |
| Mesh Parent | Keep the OpenWrt parent wired. Enable site meshing and Mesh Parent, check for the controller downlink, then review and apply the plan. Use a genuine UniFi child with Mesh Connect enabled and disconnect the child's cable. | The child appears on the downlink, obtains management connectivity and informs through it. A client behind the child gets native LAN DHCP and passes traffic. Check that the controller names the intended parent and that service recovers when the child is recabled. |

Record association, data forwarding and controller topology individually. Record the driver and whether another WLAN shared the uplink radio. Record skipped runs and their reason, including a provisioning memory guard, without weakening the guard. Use the [link counter procedure](check-link.md) for traffic reporting.

## Recovery and CI

If behavior regresses, stop provisioning via local wired access, clear portal, mesh uplink, FT and SNMP options, set `apply=0`, restart the service and reinstall the previous known-good APK (using `apk add --allow-untrusted --force-old-apk` if needed). Restore the backup only if required and with local recovery access. Verify adoption and management before resuming.

Run `sh tools/check.sh` on Linux and `node tools/test-luci.js`. Run `go test -race ./...` on a supported native architecture. Record any skipped checks and distinguish offline results from tests on the AP.
