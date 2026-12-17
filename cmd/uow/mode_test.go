// SPDX-License-Identifier: GPL-2.0-or-later

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/device"
	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/openwrt"
	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/unifiapi"
)

func TestProvisioningBoundary(t *testing.T) {
	if err := (runMode{}).validate(); err != nil {
		t.Fatal(err)
	}
	for _, m := range []runMode{
		{portal: ":8882"}, {mesh: true}, {ft: true}, {snmp: true}, {temperature: true},
	} {
		if m.validate() == nil {
			t.Fatalf("accepted provisioning without -apply: %+v", m)
		}
	}
	for _, m := range []runMode{
		{apply: true},
		{apply: true, ft: true, mesh: true, portal: ":8882", snmp: true, temperature: true},
	} {
		if accepted := m.validate() == nil; accepted != managementBuild {
			t.Fatalf("mode %+v accepted=%v managementBuild=%v", m, accepted, managementBuild)
		}
	}
}

func TestLostUplinkClearsPreviousPortPlan(t *testing.T) {
	oldUplink, oldPorts := detectedUplink, switchPorts
	defer func() { detectedUplink, switchPorts = oldUplink, oldPorts }()
	detectedUplink = "wan"
	switchPorts = map[int]string{2: "lan1"}
	refreshPortMapping(&openwrt.Snapshot{})
	if detectedUplink != "" || switchPorts != nil {
		t.Fatal("a lost gateway retained the previous port plan")
	}
}

// Exercise controller replies with a private PATH so no real AP utilities can run.
func TestRuntimeCommandsAndPreview(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("CALLS", filepath.Join(dir, "calls"))
	write := func(name, body string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(body), 0700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("ubus", `#!/bin/sh
case "$1 $2" in
	"list hostapd.*") echo hostapd.test ;;
	"call hostapd.test") echo "$*" >> "$CALLS" ;;
	"call system") echo '{}' ;;
esac
`)
	write("uci", `#!/bin/sh
case "$1 $2" in
	"show system") echo "system.@system[0]=system" ;;
	"show "*|"-q get") ;;
	*) echo "unexpected uci $*" >> "$CALLS" ;;
esac
`)
	write("cat", "#!/bin/sh\nexit 0\n")
	ap := openwrt.NewClient(openwrt.Target{Addr: "local"})
	x := &device.Session{StateDir: dir}
	for _, reply := range []string{
		`{"_type":"cmd","cmd":"kick-sta","mac":"02:00:00:00:00:01"}`,
		`{"_type":"setparam","blocked_sta":"02:00:00:00:00:02"}`,
	} {
		next, err := x.Handle([]byte(reply), time.Now())
		if err != nil {
			t.Fatal(err)
		}
		for _, action := range next.Actions {
			runAction(ap, x, action)
		}
	}
	previous := guestCfgPath
	guestCfgPath = ""
	defer func() { guestCfgPath = previous }()
	cfg := write("system_cfg.txt", "system.timezone=UTC0\n")
	if result, err := plan(ap, cfg); err != nil || len(result.Ops) == 0 || result.Blocked != "" {
		t.Fatalf("expected an actionable plan, got %+v, err=%v", result, err)
	}
	syncAP(ap, cfg, false, nil, unifiapi.Health{}, "", x.S.Blocked)
	if guestCfgPath != "" {
		t.Fatal("preview scheduled guest provisioning after reboot")
	}
	got, err := os.ReadFile(os.Getenv("CALLS"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(got)), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], `"ban_time":0`) || !strings.Contains(lines[1], `"ban_time":90000`) {
		t.Fatalf("want only a disconnect and temporary block, got %s", got)
	}
}
