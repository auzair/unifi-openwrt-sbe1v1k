> Imported reference from mucnet/unifi-openwrt at 441bd106. Hardware results and branch/release names below belong to that fork. See [our integration record](../fork-integration.md) for this project.

<!-- Opened as https://github.com/antoniocosta/unifi-openwrt/pull/30 (draft). mucnet:contrib-switch-monitor (de2736d, a0f505d) -> antoniocosta/unifi-openwrt:main (0134660)
     Open as draft. -->

# openwrt: Report physical ports on legacy swconfig switches

Thank you for unifi-openwrt. Adopting a plain OpenWrt AP into a UniFi controller, without touching the controller, is exactly what I was looking for, and the code made it easy to follow how the collect script, the inform loop and the translator fit together. I have been running a fork on a TP-Link Archer C7 v5 and would like to bring back what is useful upstream, one small topic at a time. This is the first one: monitoring only, nothing is written to the switch.

**What was wrong**

On boards with a legacy swconfig switch (for example the Archer C7 v5 with an AR8337), Linux sees only the CPU-facing Ethernet device. The controller therefore got one port: no link, speed or counters per jack, no wired clients per jack, and no way to tie an LLDP neighbour to a physical jack.

**What changed**

- The collect script reads `@.switch` from `/etc/board.json` and a filtered `swconfig dev <sw> show` (link, pvid, VLAN membership, `RxGoodByte`/`TxByte`, `arl_table`) when `swconfig` exists. It does not write to the switch.
- `withLegacySwitches` replaces the CPU-facing device with the external LAN/WAN jacks from board metadata. CPU and internal ports are not reported. If board metadata or live port readings are incomplete, the Linux interface list stays as before.
- A jack's `mac_table` comes from the ARL, and only once the uplink jack is known. The ARL has no VLAN per address: on a jack with a single untagged VLAN every address gets that VLAN. On a trunk an address gets the VLAN of the Linux bridge port `<cpu>.<vid>` it was learned on, if the jack is a member of that VLAN. For this, swconfig boards also read the members and forwarding databases of all bridges. An address no bridge has learned is left out rather than given a guessed VLAN.
- The gateway's jack is looked up in the ARL before the bridge FDB.
- An LLDP neighbour on the shared CPU interface is assigned to a jack only when its chassis MAC is learned on that one jack alone.
- `-dump` keeps only `device` and `role` from `switchmeta`. MAC addresses in the swconfig section and in the bridge FDB sections are replaced like in the other sections.
- `docs/internals.md` describes this.

Boards without `swconfig` (DSA, single-port APs) take the unchanged path. This does not restart Wi-Fi and does not change what an AP does after an upgrade.

This is monitoring only and complements #25. Switch writes and per-port VLANs stay with the parsing boundary agreed there.

**Tested**

- Device and OpenWrt version: TP-Link Archer C7 v5 (AR8337), OpenWrt 25.12.6 (r33311-981c978eff)
- Adopted as (UniFi model) and Network version, console: UniFi HD In-Wall (`UHDIW`), Network 11.1.61 on a UDM SE (UniFi OS 6.1.7)
- What I ran: a probe built from this branch alone (CI artifact, SHA-256 `c95c8d80…c15679c`) ran the collect script twice on the Archer, 3 s apart, and printed the fields the daemon would send. Nothing was written to the switch or the controller. `lan1` is a trunk there (untagged PVID 90, tagged 1, 10, 80 and three more VLANs). Result: `port_table` held exactly the five physical jacks (`wan`, `lan1`–`lan4`) and no CPU port. Link, speed, duplex and byte counters matched the cabling: `wan` and `lan1` up at 1000 full duplex, `lan2`–`lan4` down. `wan` was the only jack with `is_uplink: true`. The one LLDP neighbour, a USW-Enterprise-24-PoE (`Port 17`), was attributed to `wan`. The wired device on `lan1` was listed in its `mac_table` with VLAN 90; with the first commit alone that list was empty. On GitHub's Ubuntu runner with Go 1.26.0, this branch alone on `0134660` passed `gofmt -l .`, `go vet ./...`, `go test ./...` and `tools/build.sh`. New tests: `TestLegacySwitchMonitoring` (raw and scrubbed fixture), `TestLegacySwitchConservativeFallback`, `TestLegacySwitchUncertainUplink`, `TestLegacySwitchSharedLLDP`, `TestLegacySwitchTrunkClients`.
- Not shown on hardware: a wired client on a tagged VLAN of a trunk (only the untagged VLAN 90 device was present), and clients on a VLAN the AP does not bridge (left out by design).
- Not tested: a second legacy chipset or a different port layout, and a DSA or single-port AP running this exact branch. ARL output from drivers other than AR8337 may differ.
