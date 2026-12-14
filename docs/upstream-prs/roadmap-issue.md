> Imported reference from mucnet/unifi-openwrt at 441bd106. Hardware results and branch/release names below belong to that fork. See [our integration record](../fork-integration.md) for this project.

<!-- Draft issue for antoniocosta/unifi-openwrt. Open after (or together with) the first PR.
     Purpose: let the maintainer choose which fork features he wants upstream, and in which form,
     before we open more PRs. -->

# Fork features I'd like to contribute back: which ones do you want, and how?

Thank you for unifi-openwrt. It runs my OpenWrt APs in a UniFi site with nothing changed on the controller, and the code base is a pleasure to work in: small, readable and well tested.

Over the last weeks I built a number of features in a fork ([mucnet/unifi-openwrt](https://github.com/mucnet/unifi-openwrt); [everything compared with your `main`](https://github.com/antoniocosta/unifi-openwrt/compare/main...mucnet:unifi-openwrt:main)), mostly on a TP-Link Archer C7 v5 (AR8337 legacy switch, ath9k/ath10k, OpenWrt 25.12.6) adopted as a UHDIW under Network 11.1.61. I don't want to drop a big branch on you. I'd rather send small, independent PRs, each with tests and hardware evidence, in an order you are comfortable with. The first one is open: #30 (read-only monitoring of legacy swconfig ports).

Below is what exists. Could you tell me which of these you would like upstream, which you'd rather not have, and where you'd prefer a different shape?

**Monitoring and diagnostics (read-only)**
- Legacy swconfig switches: physical jacks, counters, wired clients per jack (VLAN from the bridge FDBs on trunks), LLDP per jack. *PR open.*
- `uow -doctor`: optional tools and their versions (full/basic wpad, lldpd, …), idle radio capabilities, hwmon/thermal temperatures.
- Inform timing: stable cadence during config changes, bounded retry, an optional timing trace and shorter plan logs.

**Behaviour on the AP**
- LED control: mapping of the controller's LED setting, blackout, Locate, and restoring the native activity triggers afterwards.
- State and resource use: atomic config/history writes with retention, parse caching, volatile runtime status, a memory threshold for background scans on small devices.
- Rollback and upgrade safety: persistent recovery journal, boot service, safe reinstall, upgrade preflight and backup.
- SNMP: opt-in, bound to the management address, literal community.

**Network configuration from the controller**
- WLAN identity across radios with tagged bridge membership, then guest filtering and rate limits.
- Legacy switch writes: opt-in CPU/uplink trunks and per-port native/tagged VLAN profiles. This overlaps with #25, so I'd follow the boundary agreed there and offer tests rather than a competing implementation.
- Mesh Parent (native-LAN WDS downlink), kept separate from the Mesh Connect work in #23.

**Optional extras**
- A LuCI app (separate noarch package): status, settings, model catalogue, diagnostics. Would you want this in this repository, as a separate package, or not at all?
- Release CI: tests plus unsigned APKs per target and a SHA-256 manifest on a hosted runner. Tags and signing would stay entirely with you.

Questions:
1. Which of these are welcome, and which should stay in my fork?
2. Do you have a preferred order, or a limit on how many PRs should be open at once?
3. For #25 and #23: should I contribute tests and hardware results there instead of separate PRs?

Thanks again for the project. I'm happy to adapt any of this to how you want it.
