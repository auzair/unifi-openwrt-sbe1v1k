// SPDX-License-Identifier: GPL-2.0-or-later

package device

import (
	"path/filepath"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

type testGate struct {
	mu   sync.Mutex
	open bool
}

func (g *testGate) Admit(string) bool { g.mu.Lock(); defer g.mu.Unlock(); return g.open }
func (g *testGate) Claim() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	was := g.open
	g.open = false
	return was
}

func guestServer(t *testing.T, allow []string) (*SSHAdopt, *testGate, string) {
	t.Helper()
	g := &testGate{open: true}
	s := &SSHAdopt{Listen: "127.0.0.1:0", AllowFrom: allow, Guests: g,
		HostKey: filepath.Join(t.TempDir(), "host.pem"), Requests: make(chan AdoptRequest, 8)}
	if err := s.Start(); err != nil {
		t.Skip(err)
	}
	t.Cleanup(s.Close)
	return s, g, s.ln.Addr().String()
}

func dialAdopt(t *testing.T, addr string) *ssh.Client {
	t.Helper()
	c, err := ssh.Dial("tcp", addr, &ssh.ClientConfig{User: "ubnt", Auth: []ssh.AuthMethod{ssh.Password("ubnt")},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

func run(t *testing.T, c *ssh.Client, cmd string) {
	t.Helper()
	se, err := c.NewSession()
	if err != nil {
		t.Fatalf("session: %v", err)
	}
	defer se.Close()
	se.Run(cmd)
}

func got(s *SSHAdopt) *AdoptRequest {
	select {
	case r := <-s.Requests:
		return &r
	case <-time.After(300 * time.Millisecond):
		return nil
	}
}

const (
	keyA = "0123456789abcdef0123456789abcdef"
	keyB = "fedcba9876543210fedcba9876543210"
)

// A LAN host connects while the AP announces itself and holds the connection
// open. The controller then adopts. The held connection must not be able to
// replace that adoption, and no new guest gets in.
func TestGuestHeldConnectionCannotReplaceAdoption(t *testing.T) {
	s, _, addr := guestServer(t, nil)
	held := dialAdopt(t, addr)       // the other host, waiting
	controller := dialAdopt(t, addr) // the controller, also a guest here
	run(t, controller, "/usr/bin/syswrapper.sh set-adopt http://192.0.2.1:8080/inform "+keyA)
	if r := got(s); r == nil || r.Key != keyA {
		t.Fatalf("the controller's set-adopt was not taken: %+v", r)
	}
	run(t, held, "/usr/bin/syswrapper.sh set-adopt http://203.0.113.9:8080/inform "+keyB)
	if r := got(s); r != nil {
		t.Fatalf("a held connection replaced the adoption: %+v", r)
	}
	if _, err := ssh.Dial("tcp", addr, &ssh.ClientConfig{User: "ubnt", Auth: []ssh.AuthMethod{ssh.Password("x")},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 2 * time.Second}); err == nil {
		t.Fatal("a new guest connected after the adoption")
	}
}

// A set-adopt from the known controller closes the guests' window too.
func TestKnownControllerClosesGuestWindow(t *testing.T) {
	s, g, addr := guestServer(t, nil)
	held := dialAdopt(t, addr)
	s.command("syswrapper.sh set-adopt http://192.0.2.1:8080/inform "+keyA, "192.0.2.1", false)
	if r := got(s); r == nil || r.Key != keyA {
		t.Fatalf("the controller's set-adopt was not taken: %+v", r)
	}
	if g.Admit("") {
		t.Fatal("window open after the controller's set-adopt")
	}
	run(t, held, "syswrapper.sh set-adopt http://203.0.113.9:8080/inform "+keyB)
	if r := got(s); r != nil {
		t.Fatalf("a held connection replaced the adoption: %+v", r)
	}
}

// A guest can adopt, and nothing else: set-inform would make it the inform
// host for good.
func TestGuestSetInformRefused(t *testing.T) {
	s, g, addr := guestServer(t, nil)
	c := dialAdopt(t, addr)
	run(t, c, "syswrapper.sh set-inform http://203.0.113.9:8080/inform")
	if r := got(s); r != nil {
		t.Fatalf("set-inform from a guest taken: %+v", r)
	}
	if !g.Admit("") {
		t.Fatal("a refused set-inform closed the window")
	}
}

func TestGuestConnectionLimit(t *testing.T) {
	_, _, addr := guestServer(t, nil)
	for i := 0; i < maxGuests; i++ {
		dialAdopt(t, addr)
	}
	if _, err := ssh.Dial("tcp", addr, &ssh.ClientConfig{User: "ubnt", Auth: []ssh.AuthMethod{ssh.Password("x")},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 2 * time.Second}); err == nil {
		t.Fatalf("more than %d guest connections at once", maxGuests)
	}
}

// Without a gate nothing changes: A host that is not allowed is refused.
func TestNoGuestsWithoutGate(t *testing.T) {
	s := &SSHAdopt{Listen: "127.0.0.1:0", HostKey: filepath.Join(t.TempDir(), "host.pem"), Requests: make(chan AdoptRequest, 1)}
	if err := s.Start(); err != nil {
		t.Skip(err)
	}
	defer s.Close()
	if _, err := ssh.Dial("tcp", s.ln.Addr().String(), &ssh.ClientConfig{User: "ubnt", Auth: []ssh.AuthMethod{ssh.Password("x")},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(), Timeout: 2 * time.Second}); err == nil {
		t.Fatal("connected without being allowed")
	}
}
