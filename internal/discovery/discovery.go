// SPDX-License-Identifier: GPL-2.0-or-later

// Package discovery announces an unadopted AP on its LAN, the way a factory
// new UniFi device does, so the controller lists it as pending without being
// told the controller's address first.
//
// The announcement is a UDP packet to port 10001, sent to the broadcast
// address and to 233.89.188.1:
//
//	02 06 <length, 2 bytes> then TLVs: <type, 1 byte> <length, 2 bytes> <value>
//
// Version 2, command 6. UniFi Network lists a device only for command 0x06
// or 0x80, and a version 2 packet also needs the sequence number (0x12, 1 or
// more, rising) and the source MAC (0x13). Integers are big-endian. The
// controller logs in on the port in TLV 0x1C to adopt, and on 22 only when
// that TLV is missing (docs/internals.md).
package discovery

import (
	"encoding/binary"
	"fmt"
	"net"
	"syscall"
)

const (
	Port      = 10001
	Multicast = "233.89.188.1"
)

// Announcement is what one packet says about the AP.
type Announcement struct {
	MAC      net.HardwareAddr
	IP       net.IP // IPv4
	Hostname string
	Model    string // UniFi model code, e.g. U7PG2
	Version  string // firmware version the model reports, e.g. 6.8.2.15592
	Uptime   uint32 // seconds
	Seq      uint32 // 1 or more, higher in every packet
	SSHPort  int    // the adoption responder's port
}

// Packet encodes the announcement.
func (a Announcement) Packet() ([]byte, error) {
	ip := a.IP.To4()
	if len(a.MAC) != 6 || ip == nil {
		return nil, fmt.Errorf("discovery: needs a 6 byte MAC and an IPv4 address")
	}
	if a.Seq == 0 || a.SSHPort <= 0 || a.SSHPort > 65535 || a.Model == "" {
		return nil, fmt.Errorf("discovery: needs a sequence number, a model and the adoption port")
	}
	var b []byte
	tlv := func(t byte, v []byte) {
		b = append(b, t, byte(len(v)>>8), byte(len(v)))
		b = append(b, v...)
	}
	u32 := func(n uint32) []byte { return binary.BigEndian.AppendUint32(nil, n) }
	tlv(0x01, a.MAC)
	tlv(0x02, append(append([]byte{}, a.MAC...), ip...))
	tlv(0x0A, u32(a.Uptime))
	if a.Hostname != "" {
		tlv(0x0B, []byte(a.Hostname))
	}
	tlv(0x0C, []byte(a.Model)) // platform
	tlv(0x12, u32(a.Seq))
	tlv(0x13, a.MAC) // source MAC
	tlv(0x15, []byte(a.Model))
	if a.Version != "" {
		tlv(0x16, []byte(a.Version))
	}
	tlv(0x17, u32(1)) // factory state: not adopted
	tlv(0x1C, binary.BigEndian.AppendUint16(nil, uint16(a.SSHPort)))
	if len(b) > 0xffff {
		return nil, fmt.Errorf("discovery: packet too long")
	}
	return append([]byte{0x02, 0x06, byte(len(b) >> 8), byte(len(b))}, b...), nil
}

// Sender sends announcements out of the interface that holds one address.
type Sender struct {
	conn *net.UDPConn
}

// NewSender opens the socket on the AP's own IPv4 address, so broadcast and
// multicast both leave through that interface. The source port is 10001 like
// a UniFi device's, or any free port when another program holds it.
func NewSender(ip net.IP) (*Sender, error) {
	ip4 := ip.To4()
	if ip4 == nil {
		return nil, fmt.Errorf("discovery: needs the AP's IPv4 address")
	}
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: ip4, Port: Port})
	if err != nil {
		if conn, err = net.ListenUDP("udp4", &net.UDPAddr{IP: ip4}); err != nil {
			return nil, err
		}
	}
	rc, err := conn.SyscallConn()
	if err == nil {
		var a [4]byte
		copy(a[:], ip4)
		rc.Control(func(fd uintptr) {
			syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_BROADCAST, 1)
			syscall.SetsockoptInet4Addr(int(fd), syscall.IPPROTO_IP, syscall.IP_MULTICAST_IF, a)
			syscall.SetsockoptInt(int(fd), syscall.IPPROTO_IP, syscall.IP_MULTICAST_TTL, 1)
		})
	}
	return &Sender{conn: conn}, nil
}

// Send sends one announcement to the broadcast and the multicast address.
// It reports an error only when neither could be sent.
func (s *Sender) Send(a Announcement) error {
	p, err := a.Packet()
	if err != nil {
		return err
	}
	var last error
	sent := false
	for _, dst := range []net.IP{net.IPv4bcast, net.ParseIP(Multicast)} {
		if _, err := s.conn.WriteToUDP(p, &net.UDPAddr{IP: dst, Port: Port}); err != nil {
			last = err
		} else {
			sent = true
		}
	}
	if sent {
		return nil
	}
	return last
}

func (s *Sender) Close() { s.conn.Close() }

// Allowed reports whether a host may adopt the AP while it announces itself:
// one of the addresses or networks in from (comma or space separated, "" =
// none given), else any host in the AP's own subnet.
func Allowed(host, from string, own *net.IPNet) bool {
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	any := false
	for _, f := range splitList(from) {
		any = true
		if _, n, err := net.ParseCIDR(f); err == nil {
			if n.Contains(ip) {
				return true
			}
		} else if a := net.ParseIP(f); a != nil && a.Equal(ip) {
			return true
		}
	}
	if any {
		return false
	}
	return own != nil && own.Contains(ip)
}

// CheckFrom reports the first entry of from that is neither an address nor a
// network.
func CheckFrom(from string) error {
	for _, f := range splitList(from) {
		if _, _, err := net.ParseCIDR(f); err != nil && net.ParseIP(f) == nil {
			return fmt.Errorf("discovery: %q is not an address or a network (192.0.2.10 or 192.0.2.0/24)", f)
		}
	}
	return nil
}

func splitList(s string) []string {
	var out []string
	start := -1
	for i, r := range s + " " {
		if r == ',' || r == ' ' || r == '\t' {
			if start >= 0 {
				out = append(out, s[start:i])
				start = -1
			}
		} else if start < 0 {
			start = i
		}
	}
	return out
}
