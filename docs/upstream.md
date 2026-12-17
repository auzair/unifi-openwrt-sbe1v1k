# Reviewing upstream changes

The original SBE1V1K work used [antoniocosta/unifi-openwrt at 0134660](https://github.com/antoniocosta/unifi-openwrt/tree/0134660334713bc78a339292cc9210cb031c2b6f) as its baseline. The [original README](https://github.com/antoniocosta/unifi-openwrt/blob/0134660334713bc78a339292cc9210cb031c2b6f/README.md) describes that revision. See the [integration record](fork-integration.md) for later imports.

Compare from a clean checkout. These commands fetch the upstream branch into a local review ref and leave the working tree unchanged.

```sh
base=0134660334713bc78a339292cc9210cb031c2b6f
git fetch --no-tags https://github.com/antoniocosta/unifi-openwrt.git refs/heads/main:refs/remotes/review/main
git log --oneline "$base"..refs/remotes/review/main
git diff --stat "$base" HEAD
git diff refs/remotes/review/main HEAD -- cmd/uow internal/device internal/openwrt packaging/files deploy
```

Review changes to the following behaviors before importing a patch.

- **Mode selection.** Check the CLI, service and LuCI together. Keep `main` telemetry-only and require explicit opt-in for management on `develop`. Preserve rollback and firmware-upgrade refusals.
- **Adopted reports.** Compare measured system and radio data through serialization. Simulator values must stay confined to simulated reports.
- **Wireless.** Check disabled and idle radios, WLAN IDs, 6 GHz power limits and EHT capability against the [field map](field-map.md).
- **Ethernet.** Keep physical port numbering stable when the uplink changes. Check supported speeds, bridge learning and the LLDP gateway filter independently.
- **Deployment.** Check state compatibility, service defaults and the [legacy SSH handoff](legacy-migration.md). Do not replace existing OpenWrt settings to test a reporting change.

Run `sh tools/check.sh` on Linux and `node tools/test-luci.js` before publishing. Record hardware observations separately from synthetic tests.
