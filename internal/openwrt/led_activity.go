// SPDX-License-Identifier: GPL-2.0-or-later

package openwrt

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// LEDActivity manages optional activity-LED blackout on a local AP.
// The original trigger and its supported parameters survive daemon restarts
// in the root-only state directory. A reboot invalidates old snapshots.
type LEDActivity struct {
	root, state, boot string
}

type activityLED struct {
	Name, Trigger, Brightness string
	Settings                  []ledSetting
}

type ledSetting struct{ Name, Value string }

type activityState struct {
	Boot string
	LEDs []activityLED
}

var safeLEDName = regexp.MustCompile(`^[A-Za-z0-9_.:+-]+$`)
var switchLED = regexp.MustCompile(`^switch[0-9]+$`)
var phyLED = regexp.MustCompile(`^phy[0-9]+(rx|tx|assoc|radio|tpt)$`)

func NewLEDActivity(stateDir string) (*LEDActivity, error) {
	boot, err := os.ReadFile("/proc/sys/kernel/random/boot_id")
	if err != nil {
		return nil, err
	}
	return &LEDActivity{root: "/sys/class/leds", state: filepath.Join(stateDir, "led-activity.json"), boot: strings.TrimSpace(string(boot))}, nil
}

func ledRead(path string) (string, error) {
	b, err := os.ReadFile(path)
	return strings.TrimSpace(string(b)), err
}

func ledWrite(path, value string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_TRUNC, 0)
	if err != nil {
		return err
	}
	_, err = f.WriteString(value + "\n")
	return errors.Join(err, f.Close())
}

func activeTrigger(s string) string {
	for _, field := range strings.Fields(s) {
		if strings.HasPrefix(field, "[") && strings.HasSuffix(field, "]") {
			return strings.Trim(field, "[]")
		}
	}
	return ""
}

// The supported attributes follow OpenWrt's native LED init script. A
// trigger with unknown parameters is left untouched, not guessed at.
func triggerSettings(trigger string) ([]string, bool) {
	switch trigger {
	case "none", "default-on", "activity":
		return nil, true
	case "timer", "oneshot":
		return []string{"delay_on", "delay_off"}, true
	case "heartbeat":
		return []string{"invert"}, true
	case "netdev":
		return []string{"device_name", "link", "link_10", "link_100", "link_1000", "link_2500", "full_duplex", "half_duplex", "rx", "tx", "interval"}, true
	case "usbport":
		return nil, true // individual ports collected below
	case "port_state":
		return []string{"port_state"}, true
	case "gpio":
		return []string{"gpio", "inverted"}, true
	}
	if switchLED.MatchString(trigger) {
		return []string{"port_mask", "speed_mask", "mode"}, true
	}
	return nil, phyLED.MatchString(trigger)
}

func (a *LEDActivity) capture(name string) (activityLED, error) {
	l := activityLED{Name: name}
	if !safeLEDName.MatchString(name) || name == "." || name == ".." {
		return l, fmt.Errorf("invalid LED name")
	}
	dir := filepath.Join(a.root, name)
	triggers, err := ledRead(filepath.Join(dir, "trigger"))
	if err != nil {
		return l, err
	}
	l.Trigger = activeTrigger(triggers)
	keys, known := triggerSettings(l.Trigger)
	if !known {
		return l, fmt.Errorf("%s: unsupported LED trigger %q", name, l.Trigger)
	}
	if l.Brightness, err = ledRead(filepath.Join(dir, "brightness")); err != nil {
		return l, err
	}
	if l.Trigger == "usbport" {
		ports, err := os.ReadDir(filepath.Join(dir, "ports"))
		if err != nil {
			return l, err
		}
		for _, p := range ports {
			if safeLEDName.MatchString(p.Name()) && !p.IsDir() {
				keys = append(keys, "ports/"+p.Name())
			}
		}
	}
	for _, key := range append([]string{"multi_intensity"}, keys...) {
		value, err := ledRead(filepath.Join(dir, key))
		if os.IsNotExist(err) {
			continue // hardware/driver-specific optional attribute
		}
		if err != nil {
			return l, err
		}
		l.Settings = append(l.Settings, ledSetting{key, value})
	}
	return l, nil
}

func (a *LEDActivity) readState() (activityState, error) {
	state := activityState{Boot: a.boot}
	b, err := os.ReadFile(a.state)
	if os.IsNotExist(err) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	if err = json.Unmarshal(b, &state); err != nil {
		return state, err
	}
	if state.Boot != a.boot {
		return activityState{Boot: a.boot}, nil
	}
	return state, nil
}

func (a *LEDActivity) save(state activityState) error {
	b, err := json.Marshal(state)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(a.state), ".led-activity-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), a.state)
}

// Blackout captures all selected non-status LEDs before changing any.
// A bad explicit mapping fails without writes; unsupported triggers are
// reported and left alone. Status LEDs continue to use normal UniFi logic.
func (a *LEDActivity) Blackout(selection, mapping string) error {
	return a.override(selection, mapping, false)
}

// Locate temporarily flashes selected activity LEDs, sharing the original
// snapshot with blackout so changing modes never captures a temporary state.
func (a *LEDActivity) Locate(selection, mapping string) error {
	return a.override(selection, mapping, true)
}

func (a *LEDActivity) override(selection, mapping string, locate bool) error {
	if selection == "" {
		return nil
	}
	entries, err := os.ReadDir(a.root)
	if err != nil {
		return err
	}
	var all []LED
	for _, e := range entries {
		if _, err := os.Stat(filepath.Join(a.root, e.Name(), "brightness")); err == nil {
			all = append(all, parseLEDs(e.Name()+" 1")...)
		}
	}
	status, err := selectLEDs(all, mapping)
	if err != nil {
		return err
	}
	skip := map[string]bool{}
	for _, l := range status {
		skip[l.Name] = true
	}
	selected := all
	if selection != "all" {
		selected, err = selectLEDs(all, selection)
		if err != nil {
			return err
		}
	}
	state, err := a.readState()
	if err != nil {
		return err
	}
	saved := map[string]bool{}
	for _, l := range state.LEDs {
		saved[l.Name] = true
	}
	var errs []error
	wanted := map[string]bool{}
	for _, l := range selected {
		if !skip[l.Name] {
			wanted[l.Name] = true
		}
	}
	// Restore previously owned LEDs which are not part of the new selection.
	var retained []activityLED
	for _, l := range state.LEDs {
		if wanted[l.Name] {
			retained = append(retained, l)
			continue
		}
		if err := a.restore(l); err != nil {
			retained = append(retained, l)
			errs = append(errs, err)
		}
	}
	state.LEDs = retained
	for _, l := range selected {
		if skip[l.Name] || saved[l.Name] {
			continue
		}
		c, err := a.capture(l.Name)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		state.LEDs = append(state.LEDs, c)
		saved[l.Name] = true
	}
	if len(state.LEDs) == 0 {
		return errors.Join(errors.Join(errs...), a.save(state))
	}
	if err := a.save(state); err != nil {
		return err
	}
	for _, l := range state.LEDs {
		if !wanted[l.Name] {
			continue
		}
		if !safeLEDName.MatchString(l.Name) || l.Name == "." || l.Name == ".." {
			continue
		}
		dir := filepath.Join(a.root, l.Name)
		if locate {
			if err := flashActivityLED(dir); err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", l.Name, err), a.restore(l))
			}
			continue
		}
		if err := ledWrite(filepath.Join(dir, "trigger"), "none"); err != nil {
			errs = append(errs, err)
			continue
		}
		if err := ledWrite(filepath.Join(dir, "brightness"), "0"); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func flashActivityLED(dir string) error {
	max, err := ledRead(filepath.Join(dir, "max_brightness"))
	if err != nil {
		return err
	}
	n, err := strconv.Atoi(max)
	if err != nil || n <= 0 {
		return fmt.Errorf("invalid maximum LED brightness")
	}
	for _, kv := range []ledSetting{{"trigger", "none"}, {"brightness", max}, {"trigger", "timer"}, {"delay_on", "150"}, {"delay_off", "150"}} {
		if err := ledWrite(filepath.Join(dir, kv.Name), kv.Value); err != nil {
			return err
		}
	}
	return nil
}

func (a *LEDActivity) restore(l activityLED) error {
	if !safeLEDName.MatchString(l.Name) || l.Name == "." || l.Name == ".." {
		return fmt.Errorf("invalid saved LED name")
	}
	dir := filepath.Join(a.root, l.Name)
	keys, known := triggerSettings(l.Trigger)
	if !known {
		return fmt.Errorf("unsupported saved LED trigger %q", l.Trigger)
	}
	allowed := map[string]bool{"multi_intensity": true}
	for _, key := range keys {
		allowed[key] = true
	}
	if err := ledWrite(filepath.Join(dir, "trigger"), "none"); err != nil {
		return err
	}
	if err := ledWrite(filepath.Join(dir, "brightness"), l.Brightness); err != nil {
		return err
	}
	if err := ledWrite(filepath.Join(dir, "trigger"), l.Trigger); err != nil {
		return err
	}
	for _, kv := range l.Settings {
		port, isPort := strings.CutPrefix(kv.Name, "ports/")
		if !allowed[kv.Name] && !(l.Trigger == "usbport" && isPort && safeLEDName.MatchString(port) && port != "." && port != "..") {
			return fmt.Errorf("invalid saved LED setting %q", kv.Name)
		}
		if err := ledWrite(filepath.Join(dir, kv.Name), kv.Value); err != nil {
			return err
		}
	}
	return nil
}

// Restore releases only LEDs we captured. Failed restorations retain their
// snapshot for a retry, while a reboot discards obsolete runtime state.
func (a *LEDActivity) Restore() error {
	state, err := a.readState()
	if err != nil {
		return err
	}
	var pending []activityLED
	var errs []error
	for _, l := range state.LEDs {
		if err := a.restore(l); err != nil {
			pending = append(pending, l)
			errs = append(errs, err)
		}
	}
	if len(pending) > 0 {
		state.LEDs = pending
		return errors.Join(errors.Join(errs...), a.save(state))
	}
	if err := os.Remove(a.state); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
