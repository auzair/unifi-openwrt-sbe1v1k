// SPDX-License-Identifier: GPL-2.0-or-later

package openwrt

import (
	"bufio"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

// RF scan and neighbour list (docs/internals.md). A UAP reports, per radio
// row of radio_table:
//
//	scan_table: [{bssid, essid, channel, bw, freq, center_freq, rssi, signal,
//	              security (open|wep|wpapsk|wpaeap), age (s), band, is_unifi, serialno}]
//	spectrum_table: [{channel, width, center_freq, utilization (%), interference (dBm)}]
//	spectrum_table_time: age of spectrum_table in seconds
//
// and spectrum_scanning=true at the top level while an RF scan runs. Here
// both come from one `iw scan` per radio, plus the channel survey the scan
// leaves behind (busy/active time per channel visited).

// BSS is one neighbour network seen by a scan.
type BSS struct {
	BSSID, SSID string
	Freq        int // MHz, primary channel
	Channel     int
	Width       int // MHz: 20, 40, 80, 160, 320
	CenterFreq  int // MHz, centre of the whole width
	Signal      int // dBm
	AgeMs       int
	Security    string
	AKMs        []string  // RSN key management as iw prints it: "PSK", "FT/PSK", "SAE", "FT/SAE", ...
	Seen        time.Time // when a scan last returned it (zero: the result's Time)
}

// ChanSurvey is one `iw survey dump` entry.
type ChanSurvey struct {
	Freq   int
	Noise  int
	InUse  bool
	Active int64 // ms
	Busy   int64 // ms
}

// ScanResult is what one scan of one radio found.
type ScanResult struct {
	Band         string // ng / na / 6e
	Time         time.Time
	BSS          []BSS
	Spectrum     []SpectrumEntry
	SpectrumTime time.Time // the last survey can predate this scan
}

// SpectrumEntry is one row of spectrum_table.
type SpectrumEntry struct {
	Channel, Width, CenterFreq, Utilization, Interference int
}

// Scan runs an active scan on an AP interface (ap-force: a UAP's RF scan
// also leaves the channel briefly) and reads the channel survey around it.
// perStep: channels per off-channel step (1 on a radio with clients: about
// 0.1 s away, then 1 s back on its channel).
func (cl *Client) Scan(iface, band string, perStep int) ([]BSS, []ChanSurvey, error) {
	if perStep < 1 || perStep > 8 {
		perStep = 4
	}
	if !ifaceSafe(iface) {
		return nil, nil, fmt.Errorf("scan: bad interface %q", iface)
	}
	// Multiple interfaces can share a wiphy. Select the requested band's
	// enabled primaries before scanning, and filter the shared cache again
	// before deduplicating BSSIDs.
	if band != "ng" && band != "na" && band != "6e" {
		return nil, nil, fmt.Errorf("scan: unknown band %q", band)
	}
	inventory, err := cl.Run("phy=$(cat /sys/class/net/" + iface + "/phy80211/name) && iw phy \"$phy\" info")
	if err != nil {
		return nil, nil, fmt.Errorf("scan %s: %w", iface, err)
	}
	var freqs []string
	for _, line := range strings.Split(string(inventory), "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || f[0] != "*" || f[2] != "MHz" || strings.Contains(line, "disabled") {
			continue
		}
		if mhz := parseMHz(f[1]); primaryBand(mhz) == band {
			freqs = append(freqs, strconv.Itoa(mhz))
		}
	}
	if len(freqs) == 0 {
		return nil, nil, fmt.Errorf("scan %s: no enabled %s channels", iface, band)
	}
	// Limit dwell away from the AP's channel. A failed scan must not
	// replace the last good cache with a partial or empty result.
	out, err := cl.Run(fmt.Sprintf(`IF=%[1]s
N=%[2]d
iw dev $IF survey dump; echo @@SCAN@@
set -- %[3]s
while [ $# -gt 0 ]; do
	chunk="$1"; shift
	i=1; while [ $i -lt $N ] && [ $# -gt 0 ]; do chunk="$chunk $1"; shift; i=$((i+1)); done
	iw dev $IF scan freq $chunk ap-force 2>/dev/null || { sleep 1; iw dev $IF scan freq $chunk ap-force 2>/dev/null || exit 1; }
	sleep 0.3 2>/dev/null || sleep 1
done
echo @@SURVEY@@; iw dev $IF survey dump`, iface, perStep, strings.Join(freqs, " ")))
	if err != nil {
		return nil, nil, fmt.Errorf("scan %s: %v (%s)", iface, err, firstLine(string(out)))
	}
	s := string(out)
	before, rest, ok1 := strings.Cut(s, "@@SCAN@@")
	scan, after, ok2 := strings.Cut(rest, "\n@@SURVEY@@\n")
	if !ok1 || !ok2 {
		return nil, nil, fmt.Errorf("scan %s: unexpected output", iface)
	}
	// each step prints the whole cache: keep the newest copy of each BSS
	// (the kernel drops entries after 30 s, so a final dump would lose the
	// first channels of a slow scan)
	all := ParseScan(scan)
	idx := map[string]int{}
	var bss []BSS
	for _, b := range all {
		if !b.onBand(band) {
			continue
		}
		if i, ok := idx[b.BSSID]; ok {
			bss[i] = b
			continue
		}
		idx[b.BSSID] = len(bss)
		bss = append(bss, b)
	}
	return bss, SurveyDelta(ParseSurvey(before), ParseSurvey(after)), nil
}

func ifaceSafe(s string) bool {
	if s == "" || len(s) > 15 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.') {
			return false
		}
	}
	return true
}

func firstLine(s string) string {
	l, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return l
}

// ParseScan reads `iw dev X scan` output.
func ParseScan(out string) []BSS {
	var res []BSS
	var b *BSS
	var privacy, rsn, wpa, eap bool
	var htSec string
	var vhtWidth, vhtSeg1, vhtWide int
	var he, eht, op *sixGHzOperation
	section := ""
	flush := func() {
		if b == nil {
			return
		}
		switch {
		case rsn || wpa:
			b.Security = "wpapsk"
			if eap {
				b.Security = "wpaeap"
			}
		case privacy:
			b.Security = "wep"
		default:
			b.Security = "open"
		}
		b.Channel = freqChannel(b.Freq)
		if b.Channel == 0 {
			b = nil
			return
		}
		b.Width, b.CenterFreq = 20, b.Freq
		if htSec == "above" {
			b.Width, b.CenterFreq = 40, b.Freq+10
		} else if htSec == "below" {
			b.Width, b.CenterFreq = 40, b.Freq-10
		}
		if vhtWidth >= 1 && vhtSeg1 > 0 { // 1 = 80 MHz (or 160/80+80 with seg2)
			b.Width, b.CenterFreq = 80, channelFreq(vhtSeg1, primaryBand(b.Freq))
		}
		if vhtWide > b.Width {
			b.Width = vhtWide
		}
		if primaryBand(b.Freq) == "6e" {
			b.Width, b.CenterFreq = 20, b.Freq
			for _, operation := range []*sixGHzOperation{eht, he} {
				if center := operation.center(b.Freq); center != 0 {
					b.Width, b.CenterFreq = operation.width, center
					break
				}
			}
		}
		res = append(res, *b)
		b = nil
	}
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "BSS ") {
			flush()
			mac := strings.TrimPrefix(line, "BSS ")
			if i := strings.IndexAny(mac, "( "); i > 0 {
				mac = mac[:i]
			}
			b = &BSS{BSSID: strings.ToLower(mac), AgeMs: -1}
			privacy, rsn, wpa, eap = false, false, false, false
			htSec, vhtWidth, vhtSeg1, vhtWide = "", 0, 0, 0
			he, eht, op = nil, nil, nil
			section = ""
			continue
		}
		if b == nil {
			continue
		}
		t := strings.TrimSpace(line)
		if !strings.HasPrefix(line, "\t\t") && !strings.HasPrefix(t, "*") {
			section, op = "", nil
		}
		switch {
		case strings.HasPrefix(t, "freq:"):
			b.Freq = parseMHz(firstField(t))
		case strings.HasPrefix(t, "signal:"):
			f, _ := strconv.ParseFloat(firstField(t), 64)
			b.Signal = int(math.Round(f))
		case strings.HasPrefix(t, "last seen:") && strings.HasSuffix(t, "ms ago"):
			b.AgeMs, _ = strconv.Atoi(firstField(t))
		case strings.HasPrefix(t, "SSID:"):
			b.SSID = unescapeSSID(strings.TrimPrefix(strings.TrimPrefix(t, "SSID:"), " "))
			if strings.Trim(b.SSID, "\x00") == "" {
				b.SSID = "" // hidden network
			}
		case strings.HasPrefix(t, "capability:"):
			privacy = strings.Contains(t, "Privacy")
		case strings.HasPrefix(t, "RSN:"):
			rsn, section = true, "rsn"
		case strings.HasPrefix(t, "WPA:"):
			wpa, section = true, "wpa"
		case strings.HasPrefix(t, "HT operation:"):
			section = "ht"
		case strings.HasPrefix(t, "VHT operation:"):
			section = "vht"
		case strings.HasPrefix(t, "6 GHz Operation Information:"):
			he = &sixGHzOperation{}
			op = he
		case strings.HasPrefix(t, "EHT Operation Info:"):
			eht = &sixGHzOperation{}
			op = eht
		case op != nil && strings.HasPrefix(t, "Channel Width:"):
			op.width, _ = strconv.Atoi(firstField(t))
			if strings.HasSuffix(t, "80+80 or 160 MHz") {
				op.width = 160 // only if the two segments confirm contiguous 160
			}
		case op != nil && strings.HasPrefix(t, "Center Frequency Segment 0:"):
			op.seg0, _ = strconv.Atoi(firstField(t))
		case op != nil && strings.HasPrefix(t, "Center Frequency Segment 1:"):
			op.seg1, _ = strconv.Atoi(firstField(t))
		case strings.HasPrefix(t, "* Authentication suites:") && (section == "rsn" || section == "wpa"):
			if section == "rsn" && b != nil {
				b.AKMs = strings.Fields(strings.TrimPrefix(t, "* Authentication suites:"))
			}
			if strings.Contains(t, "IEEE 802.1X") || strings.Contains(t, "802.1X") {
				eap = true
			}
		case strings.HasPrefix(t, "* secondary channel offset:") && section == "ht":
			htSec = strings.TrimSpace(strings.TrimPrefix(t, "* secondary channel offset:"))
		case strings.HasPrefix(t, "* channel width:") && section == "vht":
			vhtWidth, _ = strconv.Atoi(firstField(t))
		case strings.HasPrefix(t, "* center freq segment 1:") && section == "vht":
			vhtSeg1, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(t, "* center freq segment 1:")))
		case strings.HasPrefix(t, "* center freq segment 2:") && section == "vht":
			if v, _ := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(t, "* center freq segment 2:"))); v > 0 && vhtWidth >= 1 {
				if d := v - vhtSeg1; d == 8 || d == -8 {
					vhtSeg1 = v // 160 MHz: seg2 is the centre
					vhtWide = 160
				}
			}
		}
	}
	flush()
	return res
}

// iw prints the center of the primary half in segment 0 for contiguous
// 160/320 MHz. Require both segments before advertising a wide channel.
type sixGHzOperation struct{ width, seg0, seg1 int }

func (o *sixGHzOperation) center(primary int) int {
	if o == nil || primary == 5935 {
		return 0
	}
	ch := o.seg0
	switch o.width {
	case 40, 80:
	case 160, 320:
		ch = o.seg1
		offset := o.width / 20
		if o.seg0 != ch-offset && o.seg0 != ch+offset {
			return 0
		}
		if d := primary - channelFreq(o.seg0, "6e"); d <= -o.width/4 || d >= o.width/4 {
			return 0
		}
	default:
		return 0
	}
	// 320 MHz blocks may overlap by 160 MHz.
	first := ch - o.width/10 + 2
	if first < 1 || (first-1)%min(o.width/5, 32) != 0 || ch+o.width/10-2 > 233 {
		return 0
	}
	center := channelFreq(ch, "6e")
	if d := primary - center; d <= -o.width/2 || d >= o.width/2 {
		return 0
	}
	return center
}

// unescapeSSID undoes iw's \xNN escaping (and "\ " for spaces).
func unescapeSSID(s string) string {
	var b []byte
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) && s[i+1] == 'x' {
			if v, err := strconv.ParseUint(s[i+2:i+4], 16, 8); err == nil {
				b = append(b, byte(v))
				i += 3
				continue
			}
		}
		if s[i] == '\\' && i+1 < len(s) && (s[i+1] == ' ' || s[i+1] == '\\') {
			b = append(b, s[i+1])
			i++
			continue
		}
		b = append(b, s[i])
	}
	return string(b)
}

// ParseSurvey reads `iw dev X survey dump`.
func ParseSurvey(out string) []ChanSurvey {
	var res []ChanSurvey
	var c *ChanSurvey
	for _, line := range strings.Split(out, "\n") {
		t := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(t, "Survey data from"):
			if c != nil {
				res = append(res, *c)
			}
			c = &ChanSurvey{}
		case c == nil:
		case strings.HasPrefix(t, "frequency:"):
			f := strings.Fields(strings.TrimPrefix(t, "frequency:"))
			if len(f) > 0 {
				c.Freq = parseMHz(f[0])
			}
			c.InUse = strings.Contains(t, "[in use]")
		case strings.HasPrefix(t, "noise:"):
			f := strings.Fields(strings.TrimPrefix(t, "noise:"))
			if len(f) > 0 {
				c.Noise, _ = strconv.Atoi(f[0])
			}
		case strings.HasPrefix(t, "channel active time:"):
			c.Active = surveyMs(t)
		case strings.HasPrefix(t, "channel busy time:"):
			c.Busy = surveyMs(t)
		}
	}
	if c != nil {
		res = append(res, *c)
	}
	return res
}

func surveyMs(t string) int64 {
	_, v, _ := strings.Cut(t, ":")
	f := strings.Fields(v)
	if len(f) == 0 {
		return 0
	}
	n, _ := strconv.ParseInt(f[0], 10, 64)
	return n
}

// SurveyDelta: what the scan saw per channel. The channel in use counts
// since boot (take the difference); off-channel entries hold the last dwell
// (ath10k) or a running total (others): busy/active is right either way.
func SurveyDelta(before, after []ChanSurvey) []ChanSurvey {
	old := map[int]ChanSurvey{}
	for _, c := range before {
		old[c.Freq] = c
	}
	var res []ChanSurvey
	for _, c := range after {
		if o, ok := old[c.Freq]; ok && c.InUse && c.Active > o.Active && c.Busy >= o.Busy {
			c.Active -= o.Active
			c.Busy -= o.Busy
		}
		if c.Active > 0 {
			res = append(res, c)
		}
	}
	return res
}

// Spectrum turns per-channel survey data into spectrum_table rows: every
// 20 MHz channel, plus each 40 and 80 MHz block whose channels were all seen.
func Spectrum(sv []ChanSurvey, band string) []SpectrumEntry {
	byCh := map[int]ChanSurvey{}
	var chans []int
	for _, c := range sv {
		ch := freqChannel(c.Freq)
		if ch <= 0 || c.Active <= 0 || primaryBand(c.Freq) != band {
			continue
		}
		if _, dup := byCh[ch]; !dup {
			chans = append(chans, ch)
		}
		byCh[ch] = c
	}
	sort.Ints(chans)
	// no noise reading (0 dBm: ath10k off-channel on 2.4 GHz) -> the noise
	// floor measured on the channel in use, else a typical -95
	floor := -95
	for _, c := range byCh {
		if c.InUse && c.Noise < 0 {
			floor = c.Noise
		}
	}
	for ch, c := range byCh {
		if c.Noise >= 0 {
			c.Noise = floor
			byCh[ch] = c
		}
	}
	util := func(c ChanSurvey) int { return pct(c.Busy, c.Active) }
	var res []SpectrumEntry
	for _, ch := range chans {
		c := byCh[ch]
		res = append(res, SpectrumEntry{Channel: ch, Width: 20, CenterFreq: c.Freq, Utilization: util(c), Interference: c.Noise})
	}
	if band != "na" && band != "6e" {
		return res
	}
	block := func(width int, first int) {
		n := width / 20
		var busy, act int64
		noise := -200
		for i := 0; i < n; i++ {
			c, ok := byCh[first+4*i]
			if !ok {
				return
			}
			busy, act = busy+c.Busy, act+c.Active
			if c.Noise > noise {
				noise = c.Noise
			}
		}
		res = append(res, SpectrumEntry{Channel: first, Width: width, CenterFreq: byCh[first].Freq + (width-20)/2,
			Utilization: pct(busy, act), Interference: noise})
	}
	if band == "6e" {
		// Channel 2 (5935 MHz) is standalone. Other primaries start at
		// channel 1, with aligned 40/80 MHz blocks every 8/16 channels.
		for _, width := range []int{40, 80} {
			for first := 1; first <= 233; first += width / 5 {
				block(width, first)
			}
		}
		return res
	}
	for _, first := range []int{36, 44, 52, 60, 100, 108, 116, 124, 132, 140, 149, 157, 165, 173} {
		block(40, first)
	}
	for _, first := range []int{36, 52, 100, 116, 132, 149, 165} {
		block(80, first)
	}
	return res
}

func firstField(line string) string {
	_, value, _ := strings.Cut(line, ":")
	if fields := strings.Fields(value); len(fields) != 0 {
		return fields[0]
	}
	return ""
}

// iw can print integral MHz with a decimal suffix. Never truncate a
// fractional frequency into another primary channel.
func parseMHz(value string) int {
	mhz, err := strconv.ParseFloat(value, 64)
	if err != nil || mhz < 1 || mhz > 7115 || math.Trunc(mhz) != mhz {
		return 0
	}
	return int(mhz)
}

func primaryBand(f int) string {
	switch {
	case f == 2484 || (f >= 2412 && f <= 2472 && (f-2412)%5 == 0):
		return "ng"
	case f >= 5005 && f < 5900 && f%5 == 0:
		return "na"
	case f == 5935 || (f >= 5955 && f <= 7115 && (f-5955)%20 == 0):
		return "6e"
	}
	return ""
}

func freqChannel(f int) int {
	switch primaryBand(f) {
	case "ng":
		if f == 2484 {
			return 14
		}
		return (f - 2407) / 5
	case "na":
		return (f - 5000) / 5
	case "6e":
		if f == 5935 {
			return 2
		}
		return (f - 5950) / 5
	}
	return 0
}

// channelFreq also accepts center channels (e.g. VHT segment 1).
func channelFreq(ch int, band string) int {
	switch band {
	case "ng":
		if ch == 14 {
			return 2484
		}
		if ch >= 1 && ch <= 13 {
			return 2407 + 5*ch
		}
	case "na":
		if ch >= 1 && ch <= 179 {
			return 5000 + 5*ch
		}
	case "6e":
		if ch == 2 {
			return 5935
		}
		if ch >= 1 && ch <= 233 {
			return 5950 + 5*ch
		}
	}
	return 0
}

func (b BSS) onBand(band string) bool {
	return band != "" && primaryBand(b.Freq) == band && b.Channel == freqChannel(b.Freq)
}

// ScanTable builds radio_table[].scan_table rows. own: this AP's BSSIDs
// (left out). siteSSIDs: SSIDs the UniFi serves on this AP; a neighbour on
// one of those that can't be matched to a UniFi device is left out, so the
// controller doesn't raise a rogue-AP alarm for another AP of the same
// network (a UAP knows its siblings from the Ubiquiti beacon IE; we only
// know devices we can see on the LAN). neigh: the LAN devices
// (Snapshot.Neighbours).
func ScanTable(r ScanResult, now time.Time, own map[string]bool, siteSSIDs map[string]bool, neigh map[string]string) []map[string]any {
	age0 := int(now.Sub(r.Time).Seconds())
	if age0 < 0 {
		age0 = 0
	}
	var rows []map[string]any
	for _, b := range r.BSS {
		if own[b.BSSID] || !b.onBand(r.Band) {
			continue
		}
		dev := parentDevice(b.BSSID, neigh)
		if dev == "" && b.SSID != "" && siteSSIDs[b.SSID] {
			continue
		}
		age := age0
		if !b.Seen.IsZero() {
			age = max(0, int(now.Sub(b.Seen).Seconds()))
		}
		if b.AgeMs > 0 {
			age += b.AgeMs / 1000
		}
		rssi := b.Signal + 95
		if rssi < 0 {
			rssi = 0
		}
		row := map[string]any{
			"bssid": b.BSSID, "essid": b.SSID, "channel": b.Channel, "bw": b.Width,
			"freq": b.Freq, "center_freq": b.CenterFreq, "rssi": rssi, "signal": b.Signal,
			"security": b.Security, "age": age, "band": r.Band, "is_unifi": dev != "",
			"is_adhoc": false,
		}
		if dev != "" {
			row["serialno"] = dev
		}
		rows = append(rows, row)
	}
	return rows
}

// SpectrumRows: spectrum_table as inform JSON.
func SpectrumRows(sp []SpectrumEntry) []map[string]any {
	rows := make([]map[string]any, 0, len(sp))
	for _, e := range sp {
		rows = append(rows, map[string]any{"channel": e.Channel, "width": e.Width, "center_freq": e.CenterFreq,
			"utilization": e.Utilization, "interference": e.Interference})
	}
	return rows
}

// KeepSeen carries BSSes of an older result into a newer one when the new
// scan missed them (a 46 ms dwell does, now and then) and they were seen
// within keep. Their age keeps growing: the controller only lists rows
// younger than 30 s, the 802.11k neighbour list uses them all.
func KeepSeen(old, cur ScanResult, keep time.Duration) ScanResult {
	have := map[string]bool{}
	for i := range cur.BSS {
		if cur.BSS[i].Seen.IsZero() {
			cur.BSS[i].Seen = cur.Time
		}
		have[cur.BSS[i].BSSID] = true
	}
	for _, b := range old.BSS {
		if b.Seen.IsZero() {
			b.Seen = old.Time
		}
		if !have[b.BSSID] && cur.Time.Sub(b.Seen) < keep {
			cur.BSS = append(cur.BSS, b)
		}
	}
	return cur
}
