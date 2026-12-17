// SPDX-License-Identifier: GPL-2.0-or-later

package main

import (
	"net"
	"testing"
	"time"
)

func TestDiscoveryWindow(t *testing.T) {
	lan := lanAddr("no such interface", "192.0.2.7", "255.255.255.0")
	if ip, own := lan(); ip.String() != "192.0.2.7" || own.String() != "192.0.2.0/24" {
		t.Fatalf("lanAddr = %v %v", ip, own)
	}
	var none *discoverer
	if none.open() || none.Admit("192.0.2.9") {
		t.Fatal("discovery off must admit nobody")
	}
	none.observe(false) // must not panic

	d := newDiscoverer("", lan, false)
	if !d.open() || !d.Admit("192.0.2.9") || d.Admit("198.51.100.9") {
		t.Fatal("open window: own subnet only")
	}
	// the first set-adopt closes the window, before the main loop knows
	if !d.Claim() {
		t.Fatal("first set-adopt refused")
	}
	if d.open() || d.Admit("192.0.2.9") || d.Claim() {
		t.Fatal("window open after a set-adopt")
	}
	d.observe(false) // the main loop has not applied it yet: still closed
	if d.open() {
		t.Fatal("window reopened while the adoption is being applied")
	}
	d.observe(true)
	if d.open() || d.Claim() {
		t.Fatal("adopted AP still open")
	}
	// removed in the UniFi: a new window, long after the first one
	d.opened = time.Now().Add(-time.Hour)
	d.observe(false)
	if !d.open() || !d.Admit("192.0.2.9") {
		t.Fatal("no new window after the adoption was lost")
	}
	// the window runs out
	d.opened = time.Now().Add(-discoveryWindow - time.Second)
	if d.open() || d.Admit("192.0.2.9") || d.Claim() {
		t.Fatal("window still open after its time")
	}
	// staying unadopted does not reopen it
	d.observe(false)
	if d.open() {
		t.Fatal("window reopened without an adoption in between")
	}

	// an adopted AP at start never announces
	if newDiscoverer("", lan, true).open() {
		t.Fatal("adopted at start")
	}
	// -discovery-from replaces the subnet rule
	f := newDiscoverer("192.0.2.1", lan, false)
	if !f.Admit("192.0.2.1") || f.Admit("192.0.2.9") {
		t.Fatal("-discovery-from")
	}
	// no address yet: nobody is admitted
	if newDiscoverer("", func() (net.IP, *net.IPNet) { return nil, nil }, false).Admit("192.0.2.9") {
		t.Fatal("admitted without a subnet")
	}
}

// The window is measured on the monotonic clock: A step of the wall clock
// (no RTC, NTP after boot) neither closes nor extends it.
func TestDiscoveryWindowMonotonic(t *testing.T) {
	d := newDiscoverer("", lanAddr("no such interface", "192.0.2.7", "255.255.255.0"), false)
	if d.opened.Round(0).Equal(d.opened) && d.opened.String() == d.opened.Round(0).String() {
		t.Fatal("window start has no monotonic reading")
	}
}
