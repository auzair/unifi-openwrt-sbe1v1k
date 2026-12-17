// SPDX-License-Identifier: GPL-2.0-or-later

// owplan prints the UCI changes that would make an OpenWrt AP match the
// controller's system_cfg. Read-only: it never applies anything.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"

	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/models"
	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/openwrt"
	"github.com/auzair/unifi-openwrt-sbe1v1k/internal/translate"
)

func main() {
	addr := flag.String("addr", "192.168.1.2:22", "AP ssh address")
	user := flag.String("user", "root", "ssh user")
	key := flag.String("key", "ap_ed25519", "ssh private key for the AP")
	kh := flag.String("known-hosts", "ap_known_hosts", "known_hosts file with the AP's host key")
	pwFile := flag.String("ap-password-file", "", "log in with the password in this file instead of the key")
	cfgPath := flag.String("cfg", "system_cfg.txt", "system_cfg from the controller (saved by the daemon in its state directory)")
	modelCode := flag.String("model", "U7PG2", "UniFi model code for port numbering")
	uplinkName := flag.String("uplink-port", "", "explicit uplink port (e.g. wan); empty = auto-detect")
	flag.Parse()
	model, ok := models.Lookup(*modelCode)
	if !ok {
		log.Fatalf("unknown UniFi model %q", *modelCode)
	}
	cfg, err := os.ReadFile(*cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	t, err := openwrt.NewTarget(*addr, *user, *key, *kh, *pwFile)
	if err != nil {
		log.Fatal(err)
	}
	cl := openwrt.NewClient(t)
	defer cl.Close()
	out, err := cl.Run("uci show wireless; uci show system; uci show network")
	if err != nil {
		log.Fatal(err)
	}
	f := cl.Features()
	f.APAddr, _, _ = net.SplitHostPort(*addr)
	f.UplinkPort = *uplinkName
	if snap, err := cl.Collect(); err == nil {
		snap.UplinkName, snap.RearUplink = *uplinkName, model.RearUplinkPort()
		if snap.SwitchJack(*uplinkName) {
			f.UplinkPort = "" // a swconfig jack is not a network device
		}
		f.SwitchUplink = snap.UplinkPortName()
		f.SwitchPorts = snap.DownlinkPorts()
	}
	fmt.Printf("AP hostapd features: %+v\n", f)
	r := translate.Plan(translate.ParseCfg(string(cfg)), translate.ParseUCI(string(out)), f)
	fmt.Printf("%d change(s):\n", len(r.Ops))
	for _, op := range r.Ops {
		fmt.Println("  " + op.String())
	}
	fmt.Println("notes:")
	for _, n := range r.Notes {
		fmt.Println("  " + n)
	}
	fmt.Printf("not translated (yet): %v\n", r.Skipped)
}
