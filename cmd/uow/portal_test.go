// SPDX-License-Identifier: GPL-2.0-or-later

package main

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/device"
)

func TestPortalRequestCommit(t *testing.T) {
	x := &device.Session{S: device.NewState("http://192.0.2.1:8080/inform")}
	x.S.GuestToken = "test-session"
	path := filepath.Join(t.TempDir(), "state.json")
	g := device.PortalGuest{MAC: "02:00:00:00:00:01", Expire: time.Now().Add(time.Hour).Unix()}
	req := portalRequest{guest: g, token: x.S.GuestToken}
	authorize := func(mac string, ttl time.Duration) error {
		if mac != g.MAC || ttl <= 0 || ttl > time.Hour {
			t.Fatal("unexpected guest grant")
		}
		return nil
	}
	if err := req.commit(x, path, authorize); err != nil {
		t.Fatal(err)
	}
	s, found, err := device.Load(path)
	if err != nil || !found || s.Guests[g.MAC] != g.Expire {
		t.Fatal("guest update was not persisted")
	}
	req.guest.MAC = "02:00:00:00:00:02"
	fail := func(string, time.Duration) error { return errors.New("test failure") }
	if req.commit(x, path, fail) == nil || len(x.S.Guests) != 1 {
		t.Fatal("failed guest update accepted")
	}
	x.S.GuestToken = "new-session"
	if req.commit(x, path, authorize) == nil {
		t.Fatal("previous session accepted")
	}
	req.token = x.S.GuestToken
	req.guest.Expire = 0
	if req.commit(x, path, authorize) == nil {
		t.Fatal("expired request accepted")
	}
}
