// SPDX-License-Identifier: GPL-2.0-or-later

package main

import (
	"log"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/discovery"
)

// Discovery (-discovery, off by default): while the AP is not adopted it
// announces itself on the LAN, and the adoption responder also takes one
// set-adopt from a host of the AP's own subnet (or of -discovery-from). An AP
// that announces itself does not know its controller yet, so any of those
// hosts could adopt it. That is why the window is short: discoveryWindow
// after the service starts or after the AP is removed in the UniFi. It closes
// at the first set-adopt (device.GuestGate).
const (
	discoveryWindow = 15 * time.Minute
	discoveryEvery  = 10 * time.Second
)

type discoverer struct {
	from string                      // -discovery-from
	lan  func() (net.IP, *net.IPNet) // the AP's address and subnet, now

	mu      sync.Mutex
	adopted bool
	claimed bool      // a set-adopt arrived in this window
	opened  time.Time // start of the window (with its monotonic reading)
}

func newDiscoverer(from string, lan func() (net.IP, *net.IPNet), adopted bool) *discoverer {
	return &discoverer{from: from, lan: lan, adopted: adopted, opened: time.Now()}
}

func (d *discoverer) openLocked() bool {
	return !d.adopted && !d.claimed && time.Since(d.opened) < discoveryWindow
}

// open: the AP announces itself and takes an adoption from the LAN.
func (d *discoverer) open() bool {
	if d == nil {
		return false
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.openLocked()
}

// observe is told the session's state by the main loop. Losing the adoption
// (Remove in the UniFi) opens a new window.
func (d *discoverer) observe(adopted bool) {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.adopted && !adopted {
		d.opened, d.claimed = time.Now(), false
		log.Printf("discovery: the AP is no longer adopted: announcing again for %s", discoveryWindow)
	}
	d.adopted = adopted
}

// Admit: host may connect to the adoption responder because of discovery
// (device.GuestGate).
func (d *discoverer) Admit(host string) bool {
	if !d.open() {
		return false
	}
	_, own := d.lan()
	if !discovery.Allowed(host, d.from, own) {
		return false
	}
	log.Printf("discovery: connection from %s accepted (the AP is announcing itself)", host)
	return true
}

// Claim closes the window at a set-adopt and reports whether it was open
// (device.GuestGate).
func (d *discoverer) Claim() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	open := d.openLocked()
	d.claimed = true
	return open
}

func (d *discoverer) who() string {
	if d.from != "" {
		return d.from
	}
	if _, own := d.lan(); own != nil {
		return own.String()
	}
	return "nobody"
}

// run announces every discoveryEvery while the window is open.
func (d *discoverer) run(a discovery.Announcement) {
	var s *discovery.Sender
	var bound net.IP
	announcing, lastErr := false, ""
	fail := func(err string) { // one line per kind of failure, not one every 10 s
		if err != lastErr {
			log.Printf("discovery: %s", err)
			lastErr = err
		}
	}
	for ; ; time.Sleep(discoveryEvery) {
		ip, _ := d.lan()
		if s != nil && (!d.open() || !ip.Equal(bound)) {
			s.Close()
			s = nil
		}
		if !d.open() {
			if announcing {
				announcing = false
				log.Printf("discovery: announcements stopped (adopted, or %s are over; they start again when the service restarts)", discoveryWindow)
			}
			continue
		}
		if ip == nil {
			fail("waiting for an IPv4 address on the LAN")
			continue
		}
		if s == nil {
			var err error
			if s, err = discovery.NewSender(ip); err != nil {
				fail(err.Error())
				continue
			}
			bound = ip
		}
		a.IP = ip
		a.Seq++
		a.Uptime = uptime()
		if err := s.Send(a); err != nil {
			fail(err.Error())
			continue
		}
		lastErr = ""
		if !announcing {
			announcing = true
			log.Printf("discovery: announcing this AP as %s on the LAN for %s, adoption port %d open to %s", a.Model, discoveryWindow, a.SSHPort, d.who())
		}
	}
}

// lanAddr: the first IPv4 address of an interface and its subnet, read each
// time (a DHCP lease can come late or change). Without one, the address the
// daemon read at its start.
func lanAddr(ifname, ip, mask string) func() (net.IP, *net.IPNet) {
	return func() (net.IP, *net.IPNet) {
		if ifc, err := net.InterfaceByName(ifname); err == nil {
			addrs, _ := ifc.Addrs()
			for _, a := range addrs {
				if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil {
					return n.IP.To4(), &net.IPNet{IP: n.IP.Mask(n.Mask), Mask: n.Mask}
				}
			}
		}
		i, m := net.ParseIP(ip).To4(), net.ParseIP(mask).To4()
		if i == nil || m == nil {
			return i, nil
		}
		return i, &net.IPNet{IP: i.Mask(net.IPMask(m)), Mask: net.IPMask(m)}
	}
}

func uptime() uint32 {
	b, _ := os.ReadFile("/proc/uptime")
	f, _ := strconv.ParseFloat(strings.Fields(string(b) + " 0")[0], 64)
	return uint32(f)
}
