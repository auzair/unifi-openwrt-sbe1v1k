// SPDX-License-Identifier: GPL-2.0-or-later

package openwrt

import (
	"fmt"
	"strings"
)

// doctorScript deliberately reads only capabilities, not configuration
// values such as WLAN passwords, SNMP communities or adoption keys.
const doctorScript = `
for c in swconfig bridge iw iwinfo ubus hostapd_cli lldpctl snmpd usteer tc nft ethtool jsonfilter; do
  if command -v "$c" >/dev/null 2>&1; then echo "$c=yes"; else echo "$c=no"; fi
done
if command -v apk >/dev/null 2>&1; then
  apk info -e snmpd-ssl >/dev/null 2>&1 && echo 'snmpd_ssl=yes'
elif command -v opkg >/dev/null 2>&1; then
  opkg list-installed snmpd-ssl | grep -q '^snmpd-ssl ' && echo 'snmpd_ssl=yes'
fi
for iface in wan lan1 lan2 lan3; do
  [ ! -d /sys/class/net/$iface ] || echo "physical_port=$iface"
done
ubus list 'hostapd.*' 2>/dev/null | sed 's/^/hostapd_object=/'
for socket in /var/run/hostapd/*; do
  [ ! -S "$socket" ] || echo "hostapd_socket=${socket##*/}"
done
if command -v apk >/dev/null 2>&1; then
  apk info 2>/dev/null | grep -E '^(wpad|hostapd)(-|$)' | sed 's/^/wifi_package=/'
elif command -v opkg >/dev/null 2>&1; then
  opkg list-installed 2>/dev/null | awk '/^(wpad|hostapd)(-| )/ {print "wifi_package=" $1}'
fi
echo "configured_uplink=$(uci -q get unifi-openwrt.main.uplink_port)"
echo "overlay_free_kib=$(df -k /overlay 2>/dev/null | awk 'END {print $4}')"
echo "mem_available_kib=$(awk '/^MemAvailable:/ {print $2}' /proc/meminfo)"
if [ -x /usr/libexec/uow-rollback ] && [ -x /etc/rc.d/S17unifi-openwrt-recover ]; then echo 'boot_recovery=yes'; else echo 'boot_recovery=no'; fi
if [ -e /etc/unifi-openwrt/rollback/pending ]; then echo 'rollback_pending=yes'; else echo 'rollback_pending=no'; fi
echo "regulatory_country=$(iw reg get 2>/dev/null | awk '/^country / {sub(/:$/, "", $2); print $2; exit}')"
for l in /sys/class/leds/*; do
  [ -f "$l/brightness" ] && echo "led=${l##*/}"
done
true
`

// Doctor provides an offline, read-only capability and dependency report.
func (cl *Client) Doctor() (string, error) {
	s, err := cl.Collect()
	if err != nil {
		return "", err
	}
	raw, err := cl.Run(doctorScript)
	if err != nil {
		return "", err
	}
	hostapd, _ := cl.Run(featureScript)
	report := doctorReport(s, string(raw), string(hostapd))
	temps, err := cl.Temperatures()
	if err != nil {
		return report + "Temperature sensors: unavailable\n", nil
	}
	return report + temperatureReport(temps), nil
}

func temperatureReport(temps []Temperature) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Temperature sensors: %d\n", len(temps))
	for _, t := range temps {
		fmt.Fprintf(&b, "  %s (%s %s): %.1f C\n", t.ID, t.Chip, t.Label, t.Celsius)
	}
	return b.String()
}

func doctorReport(s *Snapshot, raw, hostapd string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Device: %s\nOpenWrt: %s\n", s.Model, s.Release)
	fmt.Fprintf(&b, "Radios: %d enabled, %d disabled\n", len(s.Radios), len(s.OffRadios))
	for _, r := range s.Radios {
		fmt.Fprintf(&b, "  %s: %s, %d streams, %d MHz, %d WLANs\n", r.Section, r.Band, r.NSS, r.Width, len(r.VAPs))
	}
	fmt.Fprintf(&b, "Ethernet ports: %d\n", len(s.physPorts()))
	for _, p := range s.physPorts() {
		fmt.Fprintf(&b, "  %s: up=%t speed=%d Mbit/s\n", p.Name, p.Up, p.Speed)
	}
	fmt.Fprintf(&b, "Management IPv4 present: %t\nDefault gateway present: %t\n", s.IP != "", s.Gateway != "")
	wanNeighbors, gatewayNeighbors := 0, 0
	for _, n := range s.LLDP {
		if n.Port != "wan" {
			continue
		}
		wanNeighbors++
		for _, ip := range n.MgmtIPs {
			if s.Gateway != "" && ip == s.Gateway {
				gatewayNeighbors++
				break
			}
		}
	}
	fmt.Fprintf(&b, "LLDP on wan: %d neighbors, %d advertising the default gateway\n", wanNeighbors, gatewayNeighbors)
	if wanNeighbors > 1 && gatewayNeighbors == 0 {
		fmt.Fprintln(&b, "Note: multiple WAN neighbors cannot be attributed to the gateway from LLDP management addresses.")
	}
	caps := map[string]bool{}
	for _, x := range strings.Fields(hostapd) {
		caps[x] = true
	}
	fmt.Fprintf(&b, "hostapd capabilities: 802.11k=%t 802.11v=%t 802.11r=%t\n", caps["11k"], caps["11v"], caps["11r"])
	fmt.Fprintln(&b, "Local dependencies and hardware:")
	b.WriteString(raw)
	if !strings.HasSuffix(raw, "\n") {
		b.WriteByte('\n')
	}
	if !caps["11k"] || !caps["11v"] {
		fmt.Fprintln(&b, "Note: full wpad may be needed for roaming features.")
	}
	if strings.Contains(raw, "swconfig=yes") {
		fmt.Fprintln(&b, "Note: legacy switch detected; do not assume physical jacks are Linux netdevs.")
	}
	for _, dep := range []struct{ key, note string }{
		{"lldpctl", "Optional: install lldpd for upstream neighbor discovery."},
		{"snmpd", "Optional: install snmpd-ssl for controller-managed SNMP."},
		{"usteer", "Optional: install usteer for band steering if requested."},
		{"tc", "Optional: install a suitable tc package for traffic limits if requested."},
		{"bridge", "Optional: install the bridge utility for DSA diagnostics."},
	} {
		if strings.Contains(raw, dep.key+"=no\n") {
			fmt.Fprintln(&b, dep.note)
		}
	}
	if strings.Contains(raw, "boot_recovery=no") {
		fmt.Fprintln(&b, "Warning: persistent recovery helper or boot service missing; provisioning will be refused.")
	}
	if s.Gateway == "" {
		fmt.Fprintln(&b, "Warning: no default gateway detected.")
	}
	return b.String()
}
