// SPDX-License-Identifier: GPL-2.0-or-later

package openwrt

import (
	"os/exec"
	"strings"
	"testing"
)

const onhubLEDs = `blue:status-0 255
blue:status-1 255
green:status-0 255
green:status-1 255
red:status-0 255
red:status-1 255
`

func TestLEDScriptRGB(t *testing.T) {
	leds := statusLEDs(parseLEDs(onhubLEDs))
	if len(leds) != 6 {
		t.Fatalf("leds %v", leds)
	}
	sc := ledScript(leds, LEDBlue)
	if !strings.Contains(sc, "echo 255 > /sys/class/leds/blue:status-0/brightness") ||
		!strings.Contains(sc, "echo 0 > /sys/class/leds/red:status-0/brightness") {
		t.Errorf("blue:\n%s", sc)
	}
	sc = ledScript(leds, LEDWhite)
	for _, c := range []string{"red", "green", "blue"} {
		if !strings.Contains(sc, "echo 255 > /sys/class/leds/"+c+":status-1/brightness") {
			t.Errorf("white needs %s:\n%s", c, sc)
		}
	}
	sc = ledScript(leds, LEDState{R: 255, G: 128, Brightness: 128})
	if !strings.Contains(sc, "echo 128 > /sys/class/leds/red:status-0/brightness") ||
		!strings.Contains(sc, "echo 64 > /sys/class/leds/green:status-0/brightness") {
		t.Errorf("orange at 50%%:\n%s", sc)
	}
	alt := LEDBlue
	alt.Blink = Alternate
	sc = ledScript(leds, alt)
	if !strings.Contains(sc, "echo timer > /sys/class/leds/red:status-0/trigger") ||
		strings.Contains(sc, "echo timer > /sys/class/leds/blue:status-0/trigger") {
		t.Errorf("alternate: red/green blink over steady blue:\n%s", sc)
	}
	if err := exec.Command("sh", "-n", "-c", sc).Run(); err != nil {
		t.Errorf("sh -n: %v", err)
	}
}

func TestLEDScriptSingleColour(t *testing.T) {
	leds := statusLEDs(parseLEDs("white:status 1\nblue:status 1\ngreen:wlan 1\n"))
	if len(leds) != 2 {
		t.Fatalf("status LEDs %v", leds)
	}
	sc := ledScript(leds, LEDWhite)
	if !strings.Contains(sc, "echo 1 > /sys/class/leds/white:status/brightness") ||
		!strings.Contains(sc, "echo 0 > /sys/class/leds/blue:status/brightness") {
		t.Errorf("white:\n%s", sc)
	}
	f := LEDBlue
	f.Blink = FastFlash
	sc = ledScript(leds, f)
	if !strings.Contains(sc, "echo timer > /sys/class/leds/blue:status/trigger") {
		t.Errorf("locate:\n%s", sc)
	}
	// a device with only a green power LED still shows something
	leds = statusLEDs(parseLEDs("green:power 255\n"))
	if sc := ledScript(leds, LEDBlue); !strings.Contains(sc, "echo 255 > /sys/class/leds/green:power/brightness") {
		t.Errorf("fallback:\n%s", sc)
	}
}

func TestExplicitLEDMapping(t *testing.T) {
	all := parseLEDs("green:system 1\ngreen:lan1 1\ngreen:usb 1\n")
	leds, err := selectLEDs(all, "green:system, green:usb,green:usb")
	if err != nil || len(leds) != 2 || leds[1].Name != "green:usb" {
		t.Fatalf("mapping = %+v, %v", leds, err)
	}
	if _, err := selectLEDs(all, "green:system,missing"); err == nil {
		t.Fatal("unknown mapping accepted")
	}
	if got, _ := selectLEDs(all, ""); len(got) != 1 || got[0].Name != "green:system" {
		t.Fatalf("default changed: %+v", got)
	}
}
