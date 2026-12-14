// SPDX-License-Identifier: GPL-2.0-or-later
package openwrt

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestPersistentRollback(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"etc/config", "tmp"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(name, value string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, name), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	run := func(want bool, args ...string) {
		t.Helper()
		c := exec.Command("sh", append([]string{"../../packaging/files/usr/libexec/uow-rollback"}, args...)...)
		c.Env = append(os.Environ(), "UOW_ROLLBACK_ROOT="+root)
		b, err := c.CombinedOutput()
		if (err == nil) != want {
			t.Fatalf("%v: %v %s", args, err, b)
		}
	}
	write("etc/config/network", "old-network")
	write("etc/config/wireless", "old-wireless")
	run(true, "prepare", "ID1", "network", "wireless")
	run(false, "prepare", "ID2", "network")
	write("etc/config/network", "new-network")
	write("etc/config/wireless", "new-wireless")
	run(false, "confirm", "ID2")
	run(true, "boot")
	if read("etc/config/network") != "old-network" || read("etc/config/wireless") != "old-wireless" {
		t.Fatal("boot did not restore both files")
	}
	run(true, "prepare", "ID3", "network")
	write("etc/config/network", "confirmed")
	run(true, "confirm", "ID3")
	run(true, "boot")
	if read("etc/config/network") != "confirmed" {
		t.Fatal("confirmed config rolled back")
	}
	run(true, "prepare", "ID4", "network", "wireless")
	if err := os.Remove(filepath.Join(root, "etc/config/wireless.pre-unifi-ID4")); err != nil {
		t.Fatal(err)
	}
	write("etc/config/network", "pending")
	run(false, "boot")
	if read("etc/config/network") != "pending" {
		t.Fatal("partial restore")
	}
	if _, err := os.Stat(filepath.Join(root, "etc/unifi-openwrt/rollback/pending")); err != nil {
		t.Fatal("journal lost")
	}
}
