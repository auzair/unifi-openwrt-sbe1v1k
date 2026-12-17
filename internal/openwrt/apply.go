// SPDX-License-Identifier: GPL-2.0-or-later

package openwrt

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/translate"
)

// RunStdin runs a command with the given stdin (used so secrets travel in
// the session's input, never in a command line).
func (cl *Client) RunStdin(cmd string, stdin []byte) ([]byte, error) {
	if cl.t.Platform == PlatformAirPort {
		// as Run: nothing written for OpenWrt may reach an AirPort (the users
		// sync would edit its passwd file with -apply)
		return nil, ErrAirPort
	}
	return cl.runStdin(cmd, stdin)
}

// runStdin is RunStdin without the platform guard: the AirPort applier
// (airport_apply.go) is the one caller that may reach an AirPort.
func (cl *Client) runStdin(cmd string, stdin []byte) ([]byte, error) {
	if cl.t.Addr == "local" {
		if stdin == nil {
			stdin = []byte{}
		}
		return localRun(cmd, stdin)
	}
	cl.mu.Lock()
	defer cl.mu.Unlock()
	c, err := cl.conn()
	if err != nil {
		return nil, err
	}
	s, err := c.NewSession()
	if err != nil {
		c.Close()
		cl.c = nil
		return nil, err
	}
	defer s.Close()
	var out, errb bytes.Buffer
	s.Stdout, s.Stderr = &out, &errb
	s.Stdin = bytes.NewReader(stdin)
	if err := s.Run(cmd); err != nil {
		return out.Bytes(), fmt.Errorf("%v: %s", err, strings.TrimSpace(errb.String()))
	}
	return out.Bytes(), nil
}

// UCIBatch renders ops as `uci batch` input. Values are quoted for uci's
// parser; a value with a newline is refused.
func UCIBatch(ops []translate.Op) (string, error) {
	var b strings.Builder
	for _, op := range ops {
		if op.List != nil {
			fmt.Fprintf(&b, "delete %s\n", op.Key)
			for _, v := range op.List {
				if strings.ContainsAny(v, "\n\r") {
					return "", fmt.Errorf("refusing value with a newline for %s", op.Key)
				}
				fmt.Fprintf(&b, "add_list %s=%s\n", op.Key, uciQuote(v))
			}
			continue
		}
		if op.Del {
			fmt.Fprintf(&b, "delete %s\n", op.Key)
			continue
		}
		if strings.ContainsAny(op.Value, "\n\r") {
			return "", fmt.Errorf("refusing value with a newline for %s", op.Key)
		}
		fmt.Fprintf(&b, "set %s=%s\n", op.Key, uciQuote(op.Value))
	}
	return b.String(), nil
}

func uciQuote(v string) string {
	if !strings.Contains(v, "'") {
		return "'" + v + "'"
	}
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	return `"` + r.Replace(v) + `"`
}

// LiveLists is what Apply needs to change MAC filters without a Wi-Fi
// reload (LiveACL).
type LiveLists struct {
	ACLs []translate.ACL // the wanted filter of every planned WLAN section
	Keep []string        // blocked clients: never taken off a deny list
}

// Apply applies ops to the AP's wireless config with an automatic rollback:
// the AP restores its previous config after `rollback` unless Confirm is
// called. It returns an id for Confirm/RollbackNow, and how the Wi-Fi took
// the change: "reload" (the plan's normal reloads, as before), "live" (MAC
// filters changed in hostapd, no reload; see LiveACL), or "reload:
// <reason>" (a live change was not possible, so it reloaded).
func (cl *Client) Apply(ops []translate.Op, ll LiveLists, rollback time.Duration) (string, string, error) {
	id := time.Now().Format("20060102-150405")
	batch, script, err := applyScript(ops, rollback, id)
	if err != nil {
		return "", "", err
	}
	how := "reload"
	if changed, ok := LiveACL(ops, ll.ACLs); ok {
		if b, s, err := liveApplyScript(ops, changed, ll.Keep, rollback, id); err != nil {
			how = "reload: " + err.Error()
		} else {
			batch, script, how = b, s, "live"
		}
	}
	// stdin = the batch only; the script reads it via `uci batch` (stdin).
	out, err := cl.RunStdin("sh -c "+shQuote(script), []byte(batch))
	if err != nil {
		return id, how, fmt.Errorf("apply: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	if !strings.Contains(string(out), "applied") {
		return id, how, fmt.Errorf("apply: unexpected output %q", out)
	}
	if how == "live" {
		how = liveOutcome(string(out))
	}
	return id, how, nil
}

// wifiReload is an apply's Wi-Fi reload: the scan interface may sit on a
// radio that gets an AP now; usually it is not there (set -e: iw's ENODEV
// must not stop us).
const wifiReload = "iw dev " + ScanIface + " del 2>/dev/null || true; wifi reload"

// liveApplyScript is applyScript for a plan of MAC filter changes only
// (LiveACL): the same backup, rollback timer and commit, with liveBlock in
// place of the Wi-Fi reload. The rollback still restores and reloads.
func liveApplyScript(ops []translate.Op, changed []translate.ACL, keep []string, rollback time.Duration, id string) (string, string, error) {
	batch, script, err := applyScript(ops, rollback, id)
	if err != nil {
		return "", "", err
	}
	block, err := liveBlock(changed, keep, "/var/run", wifiReload)
	if err != nil {
		return "", "", err
	}
	if strings.Count(script, wifiReload+"\n") != 1 {
		return "", "", fmt.Errorf("no single Wi-Fi reload in the apply script")
	}
	return batch, strings.Replace(script, wifiReload+"\n", block, 1), nil
}

// needsBridgeWifiReload reports whether ops change bridge VLAN filtering or
// network.lan.device (for example br-lan <-> br-lan.1). On OpenWrt 25.12,
// netifd drops default-network AP interfaces from the bridge across that
// transition unless wifi reload runs after /etc/init.d/network reload settles.
func needsBridgeWifiReload(ops []translate.Op) bool {
	for _, op := range ops {
		if op.Key == "network.lan.device" || (strings.HasPrefix(op.Key, "network.") && strings.HasSuffix(op.Key, ".vlan_filtering")) {
			return true
		}
	}
	return false
}

// applyScript builds the uci batch and the shell script for Apply.
func applyScript(ops []translate.Op, rollback time.Duration, id string) (string, string, error) {
	batch, err := UCIBatch(ops)
	if err != nil {
		return "", "", err
	}
	pkgs := map[string]bool{}
	for _, op := range ops {
		p, _, _ := strings.Cut(op.Key, ".")
		pkgs[p] = true
	}
	var packages, commit, reload []string
	withNetwork, withWireless := pkgs["network"], pkgs["wireless"]
	bridgeWifi := withNetwork && needsBridgeWifiReload(ops)
	for _, p := range []string{"wireless", "system", "network"} {
		if !pkgs[p] {
			continue
		}
		packages = append(packages, p)
		commit = append(commit, "uci commit "+p)
		switch p {
		case "wireless":
			if !withNetwork {
				reload = append(reload, wifiReload)
			}
		case "system":
			reload = append(reload, "/etc/init.d/system reload; /etc/init.d/sysntpd restart")
		case "network":
			// detached: the reload may drop this SSH session. When changing
			// vlan_filtering or network.lan.device, reload Wi-Fi after netifd
			// settles so AP interfaces re-attach to the rebuilt bridge.
			if bridgeWifi || withWireless {
				reload = append(reload, `(trap "" HUP; set +e; sleep 1; /etc/init.d/network reload; sleep 3; `+wifiReload+`) </dev/null >/dev/null 2>&1 &`)
			} else {
				reload = append(reload, "(sleep 1; /etc/init.d/network reload) </dev/null >/dev/null 2>&1 &")
			}
		}
		delete(pkgs, p)
	}
	if len(pkgs) > 0 {
		return "", "", fmt.Errorf("refusing ops on packages %v", pkgs)
	}
	rbReload := strings.ReplaceAll(strings.Join(reload, "\n"), "wifi reload", "wifi")
	script := fmt.Sprintf(`set -e
/usr/libexec/uow-rollback prepare %[1]s %[3]s
cat > /tmp/unifi-rollback-%[1]s.sh <<'RB'
#!/bin/sh
sleep %[2]d
if [ -f /tmp/unifi-ok-%[1]s ]; then
%[7]s
exit 0
fi
logger -t unifi-openwrt "apply %[1]s not confirmed: rolling back"
if /usr/libexec/uow-rollback restore %[1]s; then
%[4]s
else
  rc=$?; [ "$rc" = 3 ] || exit "$rc"
fi
%[7]s
RB
chmod +x /tmp/unifi-rollback-%[1]s.sh
# the timer must outlive this session; not every image has setsid (a
# BusyBox without the applet: the timer would silently never run)
if command -v setsid >/dev/null 2>&1; then
	setsid sh /tmp/unifi-rollback-%[1]s.sh </dev/null >/dev/null 2>&1 &
else
	(trap "" HUP; exec sh /tmp/unifi-rollback-%[1]s.sh) </dev/null >/dev/null 2>&1 &
fi
uci batch
%[5]s
%[6]s
echo applied
`, id, int(rollback.Seconds()), strings.Join(packages, " "), rbReload,
		strings.Join(commit, "\n"), strings.Join(reload, "\n"), cleanupScript(id))
	return batch, script, nil
}

// Confirm cancels the rollback of apply id.
func (cl *Client) Confirm(id string) error {
	// only the marker: the rollback timer, still sleeping, checks it and then
	// cleans up after itself (deleting the marker here would roll back)
	_, err := cl.Run(fmt.Sprintf("/usr/libexec/uow-rollback confirm %[1]s && touch /tmp/unifi-ok-%[1]s", id))
	return err
}

// cleanupScript removes apply id's backups and rollback files and keeps at
// most 3 backups per package (the AP's /etc is flash). Run only by the
// rollback timer itself (after it decided) or after RollbackNow.
func cleanupScript(id string) string {
	return fmt.Sprintf(`rm -f /tmp/unifi-rollback-%[1]s.sh /tmp/unifi-ok-%[1]s`, id)
}

func rollbackNowScript(id string) string {
	return fmt.Sprintf(`set -e
pkgs=$(/usr/libexec/uow-rollback restore %[1]s)
touch /tmp/unifi-ok-%[1]s
case " $pkgs " in *' system '*) /etc/init.d/system reload; /etc/init.d/sysntpd restart;; esac
case " $pkgs " in *' network '*) (trap "" HUP; set +e; sleep 1; /etc/init.d/network reload; sleep 3; wifi) </dev/null >/dev/null 2>&1 &;; *' wireless '*) wifi;; esac`, id)
}

// RollbackNow restores the configuration from the persistent journal.
func (cl *Client) RollbackNow(id string) error {
	_, err := cl.Run(rollbackNowScript(id))
	return err
}

// wifiProbe prints netifd's view of the radios, hostapd's state of every BSS
// ("hostapd.<ifname> <state>") and the kernel's interfaces. On OpenWrt 25.12+,
// hostapd does not register ubus objects until ACS and DFS CAC finish, so for
// any /var/run/hostapd/<ifname> socket not already answered by ubus, fall back
// to hostapd_cli when installed (zero extra forks during steady state).
const wifiProbe = `ubus call network.wireless status || exit 1
echo "=== hostapd"
seen=" "
for o in $(ubus list "hostapd.*" 2>/dev/null); do
  st=$(ubus call "$o" get_status 2>/dev/null | jsonfilter -e "@.status" 2>/dev/null)
  echo "$o $st"
  [ -n "$st" ] && seen="$seen${o#hostapd.} "
done
if command -v hostapd_cli >/dev/null 2>&1; then
  for s in /var/run/hostapd/*; do
    [ -S "$s" ] || continue
    i=${s##*/}
    [ "$i" = global ] && continue
    case "$seen" in *" $i "*) continue ;; esac
    st=$(hostapd_cli -p /var/run/hostapd -i "$i" status 2>/dev/null | sed -n 's/^state=//p' | head -n 1)
    [ -n "$st" ] && echo "hostapd.$i $st"
  done
fi
echo "=== iw"
iw dev 2>/dev/null
true`

const hostapdCtrlDir = "/var/run/hostapd"

var hostapdCtrlSeq atomic.Uint64

// hostapdCtrlState queries hostapd's UNIX datagram control socket directly for
// the BSS state ("DFS", "ACS", "HT_SCAN", "COUNTRY_UPDATE", "ENABLED", etc.).
// Used in local mode so stock OpenWrt APs without hostapd_cli still see exact
// states before hostapd registers its ubus objects.
func hostapdCtrlState(ctrlDir, ifname string) string {
	if ctrlDir == "" || ifname == "" || ifname == "global" || ifname == "." || ifname == ".." || strings.ContainsAny(ifname, `/\`) {
		return ""
	}
	sockPath := filepath.Join(ctrlDir, ifname)
	fi, err := os.Stat(sockPath)
	if err != nil || fi.Mode().Type() != os.ModeSocket {
		return ""
	}
	localPath := filepath.Join(os.TempDir(), fmt.Sprintf("uow-hp-%d-%d.sock", os.Getpid(), hostapdCtrlSeq.Add(1)))
	_ = os.Remove(localPath)
	conn, err := net.DialUnix("unixgram", &net.UnixAddr{Name: localPath, Net: "unixgram"}, &net.UnixAddr{Name: sockPath, Net: "unixgram"})
	if err != nil {
		_ = os.Remove(localPath)
		return ""
	}
	defer func() {
		_ = conn.Close()
		_ = os.Remove(localPath)
	}()
	// OpenWrt runs hostapd under procd-ujail as user/group network without
	// CAP_DAC_OVERRIDE; match the control socket's owner/group and mode 0660
	// so hostapd can sendto() replies back to our ephemeral client socket.
	_ = os.Chmod(localPath, 0o660)
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		if os.Lchown(localPath, int(st.Uid), int(st.Gid)) != nil {
			_ = os.Lchown(localPath, -1, int(st.Gid))
		}
	}
	_ = conn.SetDeadline(time.Now().Add(500 * time.Millisecond))
	if _, err := conn.Write([]byte("STATUS")); err != nil {
		return ""
	}
	buf := make([]byte, 8192)
	n, err := conn.Read(buf)
	if err != nil || n == 0 {
		return ""
	}
	for _, line := range strings.Split(string(buf[:n]), "\n") {
		if st, ok := strings.CutPrefix(strings.TrimSpace(line), "state="); ok && st != "" {
			return st
		}
	}
	return ""
}

// WifiHealthy checks that every enabled radio with interfaces is up and that
// each of its AP interfaces is on the air. A radio with no (enabled)
// interfaces is fine: a disabled device (Disable in the UniFi) gets no WLANs
// at all (docs/internals.md).
func (cl *Client) WifiHealthy() (bool, string) {
	ok, _, why := cl.WifiHealth()
	return ok, why
}

// WifiHealth is WifiHealthy plus starting: nothing is broken, but a BSS is
// still on its way up (hostapd is choosing a channel or scanning for
// neighbours), so the caller may look again.
func (cl *Client) WifiHealth() (ok, starting bool, why string) {
	out, err := cl.Run(wifiProbe)
	if err != nil {
		return false, false, err.Error()
	}
	var lookup func(string) string
	if cl.IsLocal() {
		lookup = func(ifname string) string {
			return hostapdCtrlState(hostapdCtrlDir, ifname)
		}
	}
	return wifiHealthWithFallback(out, lookup)
}

func wifiStatusOK(js []byte) (bool, string) {
	ok, _, why := wifiHealth(js)
	return ok, why
}

// WifiWaitDFSOnly reports whether a starting=true WifiHealth reason is waiting
// solely on unstarted sibling BSSes whose radio is in DFS CAC (no other radio
// is down, off the air, or still in ACS/HT_SCAN/COUNTRY_UPDATE).
func WifiWaitDFSOnly(why string) bool {
	return strings.HasPrefix(why, "WLANs waiting on DFS:")
}

// wifiHealth reads wifiProbe's output. netifd reports a radio as up as soon
// as its setup script has run, also when hostapd then failed to start the
// BSSes (seen with a failed automatic channel selection: WLANs off, radio
// "up"). So every AP interface is checked too:
//   - hostapd says ENABLED, or DFS (the radar check before the first beacon,
//     up to 10 minutes on some channels): fine.
//   - hostapd says ACS, HT_SCAN or COUNTRY_UPDATE, or netifd has no name for
//     the interface yet: starting.
//   - hostapd says anything else (DISABLED, UNINITIALIZED): not on the air.
//   - hostapd has no answer for it (no ubus object under that name): the
//     kernel's interface must be an AP on a channel, unless another AP BSS on
//     the same radio is in DFS (sibling BSSes wait until CAC finishes so they
//     are judged once on the air; callers may accept DFS alone if a long CAC
//     outlasts retries) or in ACS / HT_SCAN / COUNTRY_UPDATE (still starting).
//
// Output without the hostapd and iw parts (only the status JSON) checks the
// radios alone.
func wifiHealth(out []byte) (ok, starting bool, why string) {
	return wifiHealthWithFallback(out, nil)
}

func wifiHealthWithFallback(out []byte, lookup func(ifname string) string) (ok, starting bool, why string) {
	js, rest, probed := strings.Cut(string(out), "\n=== hostapd\n")
	hp, iw, _ := strings.Cut(rest, "=== iw\n")
	type radio struct {
		Up         bool `json:"up"`
		Disabled   bool `json:"disabled"`
		Interfaces []struct {
			Ifname string `json:"ifname"`
			Config struct {
				Mode string `json:"mode"`
			} `json:"config"`
		} `json:"interfaces"`
	}
	var m map[string]radio
	if err := json.Unmarshal([]byte(js), &m); err != nil {
		return false, false, "wireless status: " + err.Error()
	}
	state := map[string]string{} // ifname -> hostapd state
	for _, l := range strings.Split(hp, "\n") {
		if name, st, found := strings.Cut(strings.TrimPrefix(l, "hostapd."), " "); found && strings.HasPrefix(l, "hostapd.") && st != "" {
			state[name] = st
		}
	}
	onAir := map[string]bool{} // kernel interfaces of type AP with a channel
	var cur string
	var isAP bool
	for _, l := range strings.Split(iw, "\n") {
		f := strings.Fields(l)
		switch {
		case len(f) == 2 && f[0] == "Interface":
			cur, isAP = f[1], false
		case len(f) == 2 && f[0] == "type":
			isAP = f[1] == "AP"
		case len(f) > 1 && f[0] == "channel" && isAP:
			onAir[cur] = true
		}
	}
	var down, off, wait, dfsWait []string
	for name, r := range m {
		if r.Disabled || len(r.Interfaces) == 0 {
			continue
		}
		if !r.Up {
			down = append(down, name)
			continue
		}
		if !probed {
			continue
		}
		// In local mode, query /var/run/hostapd/<ifname> directly for any AP BSS
		// not already answered by ubus or hostapd_cli (e.g. OpenWrt 25.12 during
		// DFS CAC / ACS without hostapd-utils installed).
		if lookup != nil {
			for _, i := range r.Interfaces {
				if i.Config.Mode != "ap" || i.Ifname == "" || state[i.Ifname] != "" {
					continue
				}
				if st := lookup(i.Ifname); st != "" {
					state[i.Ifname] = st
				}
			}
		}
		// On multi-BSS radios, hostapd registers secondary BSSes only after the
		// primary BSS finishes ACS / HT_SCAN / COUNTRY_UPDATE / DFS CAC.
		var radioDFS bool
		var radioStarting string
		for _, i := range r.Interfaces {
			if i.Config.Mode != "ap" || i.Ifname == "" {
				continue
			}
			switch st := state[i.Ifname]; st {
			case "DFS":
				radioDFS = true
			case "ACS", "HT_SCAN", "COUNTRY_UPDATE":
				if radioStarting == "" {
					radioStarting = st
				}
			}
		}
		for _, i := range r.Interfaces {
			if i.Config.Mode != "ap" {
				continue
			}
			switch st := state[i.Ifname]; {
			case i.Ifname == "":
				wait = append(wait, name+" (an interface without a name yet)")
			case st == "ENABLED" || st == "DFS":
			case st == "ACS" || st == "HT_SCAN" || st == "COUNTRY_UPDATE":
				wait = append(wait, i.Ifname+" ("+st+")")
			case st != "":
				off = append(off, i.Ifname+" ("+st+")")
			case onAir[i.Ifname]:
			case radioStarting != "":
				wait = append(wait, i.Ifname+" (waiting on "+radioStarting+")")
			case radioDFS:
				dfsWait = append(dfsWait, i.Ifname+" (waiting on DFS)")
			default:
				off = append(off, i.Ifname+" (no channel)")
			}
		}
	}
	sort.Strings(down)
	sort.Strings(off)
	sort.Strings(wait)
	sort.Strings(dfsWait)
	switch {
	case len(down) > 0:
		return false, false, fmt.Sprintf("radios not up: %v", down)
	case len(off) > 0:
		return false, false, fmt.Sprintf("WLANs not on the air: %v", off)
	case len(wait) > 0:
		all := append(append([]string(nil), wait...), dfsWait...)
		sort.Strings(all)
		return false, true, fmt.Sprintf("WLANs still starting: %v", all)
	case len(dfsWait) > 0:
		return false, true, fmt.Sprintf("WLANs waiting on DFS: %v", dfsWait)
	}
	return true, false, fmt.Sprintf("%d radios ok", len(m))
}

func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// featureScript prints the optional hostapd features this AP has. hostapd
// has -v probes for 11r (and 11ac, 11ax, sae, ...), but not for 802.11k/v:
// those are detected by their config keys in the binary (bss_transition is
// only compiled in with CONFIG_WNM_AP). bss_transition must be a whole
// string: a wpad without WNM still holds "bss_transition_request" and
// friends, and hostapd then rejects the bss_transition line.
const featureScript = `if [ "$(uci -q get unifi-openwrt.main.mesh_downlink)" = 1 ] &&
   [ "$(uci -q get unifi-openwrt.main.mesh_uplink)" != 1 ]; then
	echo mesh-downlink
fi
b=$(readlink -f "$(command -v hostapd)"); [ -n "$b" ] || exit 0
hostapd -v11r >/dev/null 2>&1 && echo 11r
grep -q -a rrm_neighbor_report "$b" && echo 11k
tr '\0' '\n' < "$b" | grep -qx bss_transition && echo 11v
true`

// Features reports what the AP's hostapd supports, plus its radios.
func (cl *Client) Features() translate.Features {
	return cl.FeaturesForModel(0, "")
}

func (cl *Client) FeaturesForModel(rear int, uplink string) translate.Features {
	out, _ := cl.Run(featureScript)
	has := map[string]bool{}
	for _, l := range strings.Fields(string(out)) {
		has[l] = true
	}
	f := translate.Features{K: has["11k"], V: has["11v"], R: has["11r"], MeshDownlink: has["mesh-downlink"]}
	if snap, err := cl.Collect(); err == nil {
		f.Phys, f.Sections, f.TxPower = snap.RadioNames(), snap.RadioSections(), snap.RadioTxPower()
		if p := snap.gatewayPort(); p != nil && p.Switch != "" && len(p.SwitchCPU) == 1 {
			f.LegacyVLANPaths = map[string]string{}
			f.LegacySwitch, f.LegacyCPU, f.LegacyUplink = p.Switch, p.SwitchCPUPort, p.SwitchPort
			f.LegacyCPUDevice, f.LegacyNativeVLAN, f.LegacySlots = p.SwitchCPU[0], p.SwitchNativeVLAN, p.SwitchVLANSlots
			f.LegacyPorts = p.SwitchVLANPorts
			snap.UplinkName, snap.RearUplink = uplink, rear
			if reported := snap.uplinkPort(); reported != nil && reported.Switch == p.Switch && reported.SwitchPort == p.SwitchPort {
				f.LegacyDownlinks = map[int]int{}
				for _, np := range snap.numberedPorts() {
					port := np.port
					if port.Switch == p.Switch && port.SwitchPort != p.SwitchCPUPort && port.SwitchPort != p.SwitchPort {
						f.LegacyDownlinks[np.idx] = port.SwitchPort
					}
				}
			}
			if help, err := cl.Run("swconfig dev " + shQuote(p.Switch) + " help"); err == nil && strings.Contains(string(help), ": vid (") {
				fields := strings.Fields(string(help))
				for i, token := range fields {
					if token == "vlans:" && i+1 < len(fields) {
						f.LegacyCapacity, _ = strconv.Atoi(fields[i+1])
						break
					}
				}
			}
			for _, vid := range p.SwitchTrunkVLANs {
				id := strconv.Itoa(vid)
				f.LegacyVLANPaths[id] = p.SwitchCPU[0] + "." + id
			}
		}
	}
	return f
}

// VerifySwitch independently reads the active PVID on each profiled jack.
func (cl *Client) VerifySwitch(check translate.SwitchVerification, live translate.Features) error {
	if check.Name == "" || live.LegacySwitch != check.Name {
		return fmt.Errorf("legacy switch could not be verified after reload")
	}
	for slot, want := range check.Slots {
		if !translate.SameSwitchPorts(live.LegacyPorts[slot], want) {
			return fmt.Errorf("switch VLAN slot %d membership differs after reload", slot)
		}
	}
	for port, want := range check.PVID {
		out, err := cl.Run(fmt.Sprintf("swconfig dev %s port %d get pvid", shQuote(check.Name), port))
		if err != nil || strings.TrimSpace(string(out)) != strconv.Itoa(want) {
			return fmt.Errorf("switch port %d PVID differs after reload", port)
		}
	}
	return nil
}

// RecoveryReady checks prerequisites before any management subsystem starts.
func (cl *Client) RecoveryReady() error {
	_, err := cl.Run("test -x /usr/libexec/uow-rollback && test -x /etc/rc.d/S17unifi-openwrt-recover && test ! -e /etc/unifi-openwrt/rollback/pending")
	return err
}
