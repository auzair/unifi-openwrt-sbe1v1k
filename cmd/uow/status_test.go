// SPDX-License-Identifier: GPL-2.0-or-later

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAvailableMemoryKiB(t *testing.T) {
	if got := availableMemoryKiB("MemTotal: 128000 kB\nMemAvailable: 8192 kB\n"); got != 8192 {
		t.Fatal(got)
	}
	if got := availableMemoryKiB("MemFree: 1 kB\n"); got != -1 {
		t.Fatal(got)
	}
}

func TestRuntimeStatusMissingAndStale(t *testing.T) {
	p := filepath.Join(t.TempDir(), "status.json")
	s, err := readRuntimeStatus(p)
	if err != nil || s.Running || s.Phase != "unavailable" {
		t.Fatalf("%+v %v", s, err)
	}
	if err := os.WriteFile(p, []byte(`{"pid":0,"running":true,"provisioning":"preview"}`), 0600); err != nil {
		t.Fatal(err)
	}
	s, err = readRuntimeStatus(p)
	if err != nil || s.Running || s.Phase != "preview" {
		t.Fatalf("%+v %v", s, err)
	}
}
