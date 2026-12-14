// SPDX-License-Identifier: GPL-2.0-or-later

package openwrt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func activityFixture(t *testing.T) *LEDActivity {
	t.Helper()
	root := t.TempDir()
	state := filepath.Join(t.TempDir(), "activity.json")
	for name, values := range map[string]map[string]string{
		"green:system": {"trigger": "[none] timer", "brightness": "1"},
		"green:lan1":   {"trigger": "none [switch0]", "brightness": "1", "port_mask": "0x04", "speed_mask": "0x02", "mode": "link", "max_brightness": "1", "delay_on": "0", "delay_off": "0"},
		"green:usb":    {"trigger": "none [usbport]", "brightness": "1", "ports/usb1-port1": "1", "max_brightness": "255", "delay_on": "0", "delay_off": "0"},
		"green:other":  {"trigger": "none [unknown]", "brightness": "1"},
	} {
		for attr, value := range values {
			path := filepath.Join(root, name, attr)
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(value), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return &LEDActivity{root: root, state: state, boot: "test-boot"}
}

func TestLEDLocateFromBlackout(t *testing.T) {
	a := activityFixture(t)
	_ = a.Blackout("all", "")
	_ = a.Locate("all", "")
	assertLED(t, a, "green:lan1", "trigger", "timer")
	assertLED(t, a, "green:usb", "brightness", "255")
	assertLED(t, a, "green:usb", "delay_on", "150")
	assertLED(t, a, "green:usb", "delay_off", "150")
	assertLED(t, a, "green:system", "brightness", "1")
	assertLED(t, a, "green:other", "brightness", "1")
	_ = a.Blackout("all", "")
	assertLED(t, a, "green:usb", "brightness", "0")
	if err := a.Restore(); err != nil {
		t.Fatal(err)
	}
	assertLED(t, a, "green:lan1", "trigger", "switch0")
	assertLED(t, a, "green:lan1", "port_mask", "0x04")
	assertLED(t, a, "green:usb", "trigger", "usbport")
	assertLED(t, a, "green:usb", "brightness", "1")
}

func TestLEDLocateSelectionChange(t *testing.T) {
	a := activityFixture(t)
	if err := a.Locate("green:lan1,green:usb", ""); err != nil {
		t.Fatal(err)
	}
	if err := a.Blackout("green:lan1", ""); err != nil {
		t.Fatal(err)
	}
	assertLED(t, a, "green:usb", "trigger", "usbport")
	assertLED(t, a, "green:lan1", "brightness", "0")
	if err := a.Restore(); err != nil {
		t.Fatal(err)
	}
	assertLED(t, a, "green:lan1", "trigger", "switch0")
}

func assertLED(t *testing.T, a *LEDActivity, name, attr, want string) {
	t.Helper()
	got, err := ledRead(filepath.Join(a.root, name, attr))
	if err != nil || got != want {
		t.Errorf("%s/%s = %q, %v; want %q", name, attr, got, err, want)
	}
}

func TestLEDActivityBlackoutRestore(t *testing.T) {
	a := activityFixture(t)
	if err := a.Blackout("all", ""); err == nil || !strings.Contains(err.Error(), "unsupported LED trigger") {
		t.Fatalf("unsupported trigger warning: %v", err)
	}
	assertLED(t, a, "green:system", "brightness", "1")
	assertLED(t, a, "green:other", "brightness", "1")
	assertLED(t, a, "green:lan1", "trigger", "none")
	assertLED(t, a, "green:lan1", "brightness", "0")
	assertLED(t, a, "green:usb", "brightness", "0")
	// Repeated blackout must not capture the already-dark state.
	_ = a.Blackout("all", "")
	if err := ledWrite(filepath.Join(a.root, "green:lan1", "port_mask"), "0"); err != nil {
		t.Fatal(err)
	}
	if err := ledWrite(filepath.Join(a.root, "green:usb", "ports/usb1-port1"), "0"); err != nil {
		t.Fatal(err)
	}
	// A new controller instance can restore the same-boot state.
	a = &LEDActivity{root: a.root, state: a.state, boot: a.boot}
	if err := a.Restore(); err != nil {
		t.Fatal(err)
	}
	assertLED(t, a, "green:lan1", "trigger", "switch0")
	assertLED(t, a, "green:lan1", "port_mask", "0x04")
	assertLED(t, a, "green:lan1", "brightness", "1")
	assertLED(t, a, "green:usb", "trigger", "usbport")
	assertLED(t, a, "green:usb", "ports/usb1-port1", "1")
	if _, err := os.Stat(a.state); !os.IsNotExist(err) {
		t.Fatalf("state remains: %v", err)
	}
}

func TestLEDActivitySelectionAndBoot(t *testing.T) {
	a := activityFixture(t)
	if err := a.Blackout("green:lan1,missing", ""); err == nil {
		t.Fatal("invalid selection accepted")
	}
	assertLED(t, a, "green:lan1", "brightness", "1")
	if err := a.Blackout("green:lan1", ""); err != nil {
		t.Fatal(err)
	}
	assertLED(t, a, "green:usb", "brightness", "1")
	a.boot = "different-boot"
	if err := a.Restore(); err != nil {
		t.Fatal(err)
	}
	// The old boot's settings were discarded, not replayed.
	assertLED(t, a, "green:lan1", "brightness", "0")
}
