# Reviewing upstream changes

The original SBE1V1K work used [antoniocosta/unifi-openwrt at 0134660](https://github.com/antoniocosta/unifi-openwrt/tree/0134660334713bc78a339292cc9210cb031c2b6f) as its baseline. The [original README](https://github.com/antoniocosta/unifi-openwrt/blob/0134660334713bc78a339292cc9210cb031c2b6f/README.md) describes that revision. See the [integration record](fork-integration.md) for later imports.

## December 2026 sync

Both maintained branches incorporate [upstream through 1b9c925](https://github.com/antoniocosta/unifi-openwrt/compare/0134660...1b9c925). Upstream merged the [Askey test report](https://github.com/antoniocosta/unifi-openwrt/pull/34), [adopted device statistics](https://github.com/antoniocosta/unifi-openwrt/pull/35) and [6 GHz power fix](https://github.com/antoniocosta/unifi-openwrt/pull/36). The earlier hardware results still refer to the builds listed in the README.

The sync adds optional LAN discovery, IPv6 controller support, a smaller default Go heap target and VLAN handling for user-filtered bridges. It keeps Askey port numbering, persistent rollback, the fork's package identity and the existing branch policies. Only develop can hand SNMP service control to UniFi, after management opt-in. Upstream's package version is independent of this fork.

## Reviewing the next update

Compare from a clean checkout. These commands fetch the upstream branch into a local review ref and leave the working tree unchanged.

```sh
base=1b9c925eeea65000ea4c51ddd0f5bea718890848
git fetch --no-tags https://github.com/antoniocosta/unifi-openwrt.git refs/heads/main:refs/remotes/review/main
git log --oneline "$base"..refs/remotes/review/main
git diff --stat "$base" HEAD
git diff refs/remotes/review/main HEAD -- cmd/uow internal/device internal/openwrt packaging/files deploy
```

Review changes to the following behaviors before importing a patch.

- **Mode selection.** Check the CLI, service and LuCI together. Check that `apply=0` previews provisioning and accepts runtime commands on both branches. Only `develop` can enable `apply=1`. Preserve rollback and firmware-upgrade refusals.
- **Adopted reports.** Compare measured system and radio data through serialization. Simulator values must stay confined to simulated reports.
- **Wireless.** Check disabled and idle radios, WLAN IDs, 6 GHz power limits and EHT capability against the [field map](field-map.md).
- **Ethernet.** Keep physical port numbering stable when the uplink changes. Check supported speeds, bridge learning and the LLDP gateway filter independently.
- **Deployment.** Check state compatibility, service defaults and the [legacy SSH handoff](legacy-migration.md). Do not replace existing OpenWrt settings to test a reporting change.

Run `sh tools/check.sh` on Linux and `node tools/test-luci.js` before publishing. Record hardware observations separately from synthetic tests.
