// SPDX-License-Identifier: GPL-2.0-or-later

package openwrt

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestSixGHzChannels(t *testing.T) {
	for _, tc := range []struct{ freq, ch, class int }{
		{5935, 2, 136}, {5955, 1, 131}, {5975, 5, 131}, {6535, 117, 131}, {7115, 233, 131},
	} {
		if freqChannel(tc.freq) != tc.ch || channelFreq(tc.ch, "6e") != tc.freq || opClass(tc.freq, tc.ch) != tc.class {
			t.Errorf("bad primary: %+v", tc)
		}
	}
	for _, tc := range []Neighbor{
		{Band: "na", Freq: 6535, Channel: 117}, {Band: "6e", Freq: 5180, Channel: 36},
		{Freq: 2992, Channel: 117}, {Freq: 6535, Channel: 113}, {Freq: 5960, Channel: 2},
		{Freq: 5950, Channel: 1}, {Freq: 7135, Channel: 237}, {Freq: 6536, Channel: 117},
	} {
		tc.BSSID = "02:00:00:00:00:06"
		if _, err := NeighborElement(tc); err == nil {
			t.Errorf("invalid neighbor accepted: %+v", tc)
		}
	}
	mixed := []ChanSurvey{{Freq: 2412, Active: 1}, {Freq: 5180, Active: 1}, {Freq: 5935, Active: 1}}
	for _, f := range []int{5955, 5975, 5995, 6015} {
		mixed = append(mixed, ChanSurvey{Freq: f, Active: 10, Busy: 3, Noise: -99})
	}
	got := Spectrum(mixed, "6e")
	if len(got) != 8 || got[7] != (SpectrumEntry{Channel: 1, Width: 80, CenterFreq: 5985, Utilization: 30, Interference: -99}) {
		t.Fatalf("6 GHz spectrum: %+v", got)
	}
	if len(Spectrum(mixed, "ng")) != 1 || len(Spectrum(mixed, "na")) != 1 || len(Spectrum(mixed, "unknown")) != 0 {
		t.Fatal("spectrum crossed bands")
	}
}

func TestSixGHzScanWidth(t *testing.T) {
	const base = `BSS 02:00:00:00:00:06
	freq: 6535.0
	SSID: Example
	HE Operation:
		6 GHz Operation Information:
			Channel Width: 80+80 or 160 MHz
			Center Frequency Segment 0: 119
			Center Frequency Segment 1: 111
`
	const eht = `	EHT Operation:
		EHT Operation Info:
			Channel Width: 320 MHz
			Center Frequency Segment 0: 111
			Center Frequency Segment 1: 127
`
	for _, tc := range []struct {
		text          string
		width, center int
	}{
		{base, 160, 6505}, {base + eht, 320, 6585},
		{base + strings.Replace(eht, "127", "159", 1), 160, 6505},
		{strings.Replace(base, "111", "151", 1), 20, 6535},
	} {
		got := ParseScan(tc.text)
		if len(got) != 1 || got[0].Channel != 117 || got[0].Width != tc.width || got[0].CenterFreq != tc.center {
			t.Errorf("scan: %+v want %d MHz centered at %d", got, tc.width, tc.center)
		}
	}
	if got := ParseScan("BSS 02:00:00:00:00:06\n\tfreq:\n\tsignal:\nBSS 02:00:00:00:00:07\n\tfreq: 6535.5\n"); len(got) != 0 {
		t.Errorf("bad frequency accepted: %+v", got)
	}
}

// All tools are private shell fixtures. Neither the host's iw nor ubus is on PATH.
func TestSharedWiphyScan(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	for tool, body := range map[string]string{
		"cat":   "echo phy0",
		"sleep": ":",
		"iw": `case "$*" in
	"phy phy0 info") printf '%s\n' ' * 2412 MHz' ' * 5180 MHz' ' * 6535.0 MHz' ' * 6555 MHz (disabled)' ;;
	"dev test survey dump") printf '%s\n' 'Survey data from test' 'frequency: 6535.0 MHz [in use]' 'channel active time: 500 ms' 'channel busy time: 80 ms' ;;
	"dev test scan freq 6535 ap-force")
		[ "$FAIL" != 1 ] || exit 1
		printf '%s\n' 'BSS 02:00:00:00:00:06' 'freq: 6535' 'SSID: Example' 'BSS 02:00:00:00:00:06' 'freq: 5180' 'SSID: Example' ;;
	*) exit 2 ;;
esac`,
	} {
		if err := os.WriteFile(filepath.Join(dir, tool), []byte("#!/bin/sh\n"+body+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	ap := NewClient(Target{Addr: "local"})
	defer ap.Close()
	bss, sv, err := ap.Scan("test", "6e", 4)
	if err != nil || len(bss) != 1 || bss[0].Freq != 6535 || len(sv) != 1 || sv[0].Freq != 6535 {
		t.Fatalf("scan: %+v survey: %+v err=%v", bss, sv, err)
	}
	now := time.Now()
	r := ScanResult{Band: "6e", Time: now, BSS: append([]BSS{{BSSID: bss[0].BSSID, SSID: "Example", Freq: 5180, Channel: 36}}, bss...)}
	lan := map[string]string{"02:00:00:00:00:01": "192.0.2.1"}
	rows := ScanTable(r, now, nil, nil, lan)
	nb := Siblings([]ScanResult{r}, "Example", nil, lan)
	if len(rows) != 1 || rows[0]["freq"] != 6535 || len(nb) != 1 || nb[0].Freq != 6535 {
		t.Fatalf("mixed scan: %+v %+v", rows, nb)
	}
	t.Setenv("FAIL", "1")
	if _, _, err := ap.Scan("test", "6e", 4); err == nil {
		t.Fatal("failed scan accepted")
	}
}

func TestNeighborOwnership(t *testing.T) {
	const shim = `#!/bin/sh
case "$1 $2 $3" in
	"list  ")
		[ "$MODE" != unavailable ] || exit 1
		echo hostapd.test
		case "$MODE" in
			active) echo usteer ;;
			object) echo usteer.remote_hosts ;;
			restart) if [ -e "$MARK" ]; then echo usteer; fi ;;
		esac ;;
	"call hostapd.test rrm_nr_get_own")
		if [ "$MODE" = reload ] && [ -e "$MARK" ]; then echo '{}'; exit 0; fi
		echo '{"value":["02:00:00:00:00:01","Example","aa"]}' ;;
	"call hostapd.test rrm_nr_list")
		case "$MODE" in
			invalid) echo '{"list":null}' ;;
			incomplete) echo '{}' ;;
			malformed) echo '{' ;;
			busy) exit 1 ;;
			peer) echo '{"list":[["02:00:00:00:00:02","Example","bb"]]}' ;;
			same-mac) echo '{"list":[["02:00:00:00:00:06","Example","cc"]]}' ;;
			same) echo '{"list":[["02:00:00:00:00:06","Example","020000000006af40000083750e"]]}' ;;
			change) if [ -e "$MARK" ]; then echo '{"list":[["02:00:00:00:00:02","Example","bb"]]}'; else echo '{"list":[]}'; fi ;;
			*) echo '{"list":[]}' ;;
		esac
		: > "$MARK" ;;
	"call hostapd.test rrm_nr_set") echo "$4" >> "$CALLS" ;;
	*) exit 1 ;;
esac
`
	for _, mode := range []string{"empty", "installed", "process", "reload", "active", "object", "restart", "unavailable", "busy", "invalid", "incomplete", "malformed", "peer", "same-mac", "same", "change", "standalone"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			calls := filepath.Join(dir, "calls")
			t.Setenv("PATH", dir)
			t.Setenv("CALLS", calls)
			t.Setenv("MARK", filepath.Join(dir, "read"))
			t.Setenv("MODE", mode)
			if err := os.WriteFile(filepath.Join(dir, "ubus"), []byte(shim), 0700); err != nil {
				t.Fatal(err)
			}
			if mode == "process" {
				if err := os.WriteFile(filepath.Join(dir, "pidof"), []byte("#!/bin/sh\n[ \"$1\" = usteer ]\n"), 0700); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "installed" {
				if err := os.WriteFile(filepath.Join(dir, "usteer"), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
					t.Fatal(err)
				}
			}
			ap := NewClient(Target{Addr: "local"})
			defer ap.Close()
			n := Neighbor{BSSID: "02:00:00:00:00:06", SSID: "Example", Band: "6e", Freq: 6535, Channel: 117}
			nb := []Neighbor{n}
			if mode == "empty" {
				nb = nil
			}
			changed, err := ap.SyncNeighbors("test", nb)
			wantErr := slices.Contains([]string{"unavailable", "busy", "invalid", "incomplete", "malformed"}, mode)
			if (err != nil) != wantErr || changed != (mode == "standalone") {
				t.Fatalf("changed=%t err=%v", changed, err)
			}
			raw, err := os.ReadFile(calls)
			if !changed {
				if !os.IsNotExist(err) {
					t.Fatalf("unexpected rrm_nr_set: %s", raw)
				}
				return
			}
			var req struct{ List [][]string }
			if err != nil || json.Unmarshal(raw, &req) != nil || len(req.List) != 2 ||
				!slices.Equal(req.List[0], []string{"02:00:00:00:00:01", "Example", "aa"}) ||
				!slices.Equal(req.List[1], []string{n.BSSID, n.SSID, "020000000006af40000083750e"}) {
				t.Fatalf("bad standalone request: %s (%v)", raw, err)
			}
		})
	}
}
