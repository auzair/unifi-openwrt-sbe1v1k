// SPDX-License-Identifier: GPL-2.0-or-later

package discovery

import (
	"bytes"
	"encoding/hex"
	"net"
	"testing"
)

func testAnnouncement() Announcement {
	return Announcement{
		MAC: net.HardwareAddr{0x02, 0, 0, 0, 0, 0x01}, IP: net.ParseIP("192.0.2.7"),
		Hostname: "ap", Model: "U7PG2", Version: "6.8.2.15592", Uptime: 300, Seq: 2, SSHPort: 2222,
	}
}

func TestPacket(t *testing.T) {
	p, err := testAnnouncement().Packet()
	if err != nil {
		t.Fatal(err)
	}
	want := "0206" + "005c" +
		"010006" + "020000000001" +
		"02000a" + "020000000001" + "c0000207" +
		"0a0004" + "0000012c" +
		"0b0002" + "6170" +
		"0c0005" + "5537504732" +
		"120004" + "00000002" +
		"130006" + "020000000001" +
		"150005" + "5537504732" +
		"16000b" + hex.EncodeToString([]byte("6.8.2.15592")) +
		"170004" + "00000001" +
		"1c0002" + "08ae"
	if got := hex.EncodeToString(p); got != want {
		t.Fatalf("packet\n got %s\nwant %s", got, want)
	}
	// the length field covers everything after the 4 byte header
	if int(p[2])<<8|int(p[3]) != len(p)-4 {
		t.Fatalf("length field %d, body %d", int(p[2])<<8|int(p[3]), len(p)-4)
	}
	// walk the TLVs: each one must end inside the packet
	seen := map[byte]bool{}
	for b := p[4:]; len(b) > 0; {
		if len(b) < 3 || len(b) < 3+int(b[1])<<8+int(b[2]) {
			t.Fatalf("truncated TLV %x", b)
		}
		seen[b[0]] = true
		b = b[3+int(b[1])<<8+int(b[2]):]
	}
	for _, need := range []byte{0x01, 0x02, 0x12, 0x13, 0x15, 0x17, 0x1C} {
		if !seen[need] {
			t.Errorf("TLV %#x missing", need)
		}
	}
}

func TestPacketRefusesIncomplete(t *testing.T) {
	for name, edit := range map[string]func(*Announcement){
		"no sequence number": func(a *Announcement) { a.Seq = 0 },
		"no port":            func(a *Announcement) { a.SSHPort = 0 },
		"port too high":      func(a *Announcement) { a.SSHPort = 70000 },
		"no model":           func(a *Announcement) { a.Model = "" },
		"IPv6 address":       func(a *Announcement) { a.IP = net.ParseIP("2001:db8::1") },
		"short MAC":          func(a *Announcement) { a.MAC = a.MAC[:5] },
	} {
		a := testAnnouncement()
		edit(&a)
		if p, err := a.Packet(); err == nil {
			t.Errorf("%s: packet %x", name, p)
		}
	}
	a := testAnnouncement()
	a.Hostname, a.Version = "", ""
	p, err := a.Packet()
	if err != nil || bytes.Contains(p, []byte{0x0B, 0, 0}) || bytes.Contains(p, []byte{0x16, 0, 0}) {
		t.Errorf("empty hostname or version: %x, %v", p, err)
	}
}

func TestAllowed(t *testing.T) {
	_, own, _ := net.ParseCIDR("192.0.2.0/24")
	for _, tc := range []struct {
		host, from string
		want       bool
	}{
		{"192.0.2.10", "", true},
		{"198.51.100.1", "", false}, // outside the AP's subnet
		{"192.0.2.10", "192.0.2.1", false},
		{"192.0.2.1", "192.0.2.1", true},
		{"198.51.100.9", "192.0.2.1, 198.51.100.0/24", true},
		{"192.0.2.10", "198.51.100.0/24", false}, // a list replaces the subnet rule
		{"not an address", "", false},
		{"", "", false},
		{"192.0.2.10", "nonsense", false}, // a list with nothing usable admits nobody
	} {
		if got := Allowed(tc.host, tc.from, own); got != tc.want {
			t.Errorf("Allowed(%q, %q) = %v", tc.host, tc.from, got)
		}
	}
	if Allowed("192.0.2.10", "", nil) {
		t.Error("allowed without a known subnet")
	}
	if CheckFrom("192.0.2.1 198.51.100.0/24") != nil || CheckFrom("") != nil || CheckFrom("192.0.2.1,nonsense") == nil {
		t.Error("CheckFrom")
	}
}

func TestSenderLoopback(t *testing.T) {
	s, err := NewSender(net.ParseIP("127.0.0.1"))
	if err != nil {
		t.Skip(err)
	}
	defer s.Close()
	if _, err := NewSender(net.ParseIP("2001:db8::1")); err == nil {
		t.Error("IPv6 sender")
	}
}
