// SPDX-License-Identifier: GPL-2.0-or-later

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Runtime-only, intentionally contains no controller URL, keys, SSIDs or MACs.
const runtimeStatusPath = "/var/run/unifi-openwrt.status.json"

type runtimeStatus struct {
	ManagementBuild     bool      `json:"management_build"`
	PID                 int       `json:"pid"`
	Running             bool      `json:"running"`
	Apply               bool      `json:"apply"`
	Adopted             bool      `json:"adopted"`
	Phase               string    `json:"provisioning"`
	Changes             int       `json:"proposed_changes"`
	LastSample          time.Time `json:"last_sample"`
	SampleCached        bool      `json:"sample_cached"`
	LastInform          time.Time `json:"last_successful_inform"`
	InformErrors        int       `json:"consecutive_inform_errors"`
	Updated             time.Time `json:"updated"`
	BootUptimeSeconds   int64     `json:"system_uptime_seconds"`
	MemAvailableKiB     int64     `json:"mem_available_kib"`
	RollbackPending     bool      `json:"rollback_pending"`
	RecoveryReady       bool      `json:"recovery_ready"`
	UnresolvedLimits    int       `json:"unresolved_rate_limits"`
	PortProfilesPending bool      `json:"port_profiles_pending"`
}

var currentStatus *runtimeStatus

func writeRuntimeStatus() {
	if currentStatus == nil {
		return
	}
	currentStatus.Updated = time.Now().UTC()
	if raw, err := os.ReadFile("/proc/uptime"); err == nil {
		if f := strings.Fields(string(raw)); len(f) > 0 {
			if n, err := strconv.ParseFloat(f[0], 64); err == nil {
				currentStatus.BootUptimeSeconds = int64(n)
			}
		}
	}
	if raw, err := os.ReadFile("/proc/meminfo"); err == nil {
		currentStatus.MemAvailableKiB = availableMemoryKiB(string(raw))
	}
	_, err := os.Stat("/etc/unifi-openwrt/rollback/pending")
	currentStatus.RollbackPending = err == nil
	_, helperErr := os.Stat("/usr/libexec/uow-rollback")
	_, bootErr := os.Stat("/etc/rc.d/S17unifi-openwrt-recover")
	currentStatus.RecoveryReady = helperErr == nil && bootErr == nil
	b, err := json.Marshal(currentStatus)
	if err != nil {
		return
	}
	f, err := os.CreateTemp(filepath.Dir(runtimeStatusPath), ".uow-status-")
	if err != nil {
		return
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(append(b, '\n')); err != nil {
		f.Close()
		return
	}
	if err = f.Close(); err == nil {
		_ = os.Rename(f.Name(), runtimeStatusPath)
	}
}

func provisionStatus(phase string, changes int) {
	if currentStatus == nil {
		return
	}
	currentStatus.Phase, currentStatus.Changes = phase, changes
	writeRuntimeStatus()
}

func readRuntimeStatus(path string) (runtimeStatus, error) {
	var s runtimeStatus
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return runtimeStatus{Phase: "unavailable"}, nil
	}
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return s, err
	}
	if s.PID <= 1 || syscall.Kill(s.PID, 0) != nil {
		s.Running = false
	}
	return s, nil
}

func showRuntimeStatus() error {
	s, err := readRuntimeStatus(runtimeStatusPath)
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err == nil {
		fmt.Println(string(b))
	}
	return err
}

func availableMemoryKiB(raw string) int64 {
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) == 3 && f[0] == "MemAvailable:" && f[2] == "kB" {
			n, err := strconv.ParseInt(f[1], 10, 64)
			if err == nil && n >= 0 {
				return n
			}
		}
	}
	return -1
}

// Apply is intentionally conservative on low-RAM targets. An unavailable
// kernel metric is not treated as zero RAM (older systems may lack it).
func lowMemory() bool {
	return belowAvailableMemory(16)
}

func belowAvailableMemory(minMiB uint) bool {
	if minMiB == 0 {
		return false
	}
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return false
	}
	n := availableMemoryKiB(string(b))
	return n >= 0 && uint(n/1024) < minMiB
}
