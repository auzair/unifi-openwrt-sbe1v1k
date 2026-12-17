# Shared10 UniFi build specification

**Base** · [`49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb`](https://github.com/auzair/unifi-openwrt-sbe1v1k/tree/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb) plus the fixes in [`34baa0f`](https://github.com/auzair/unifi-openwrt-sbe1v1k/commit/34baa0fb10f6b930acd8e77dbf2ce97c01b2155b). The [source manifest](shared10/source.sha256) matches the 20 changed inputs at that commit. The [offline results](shared10/results.md) record binaries built before the commit, with the base revision embedded. A clean rebuild embeds different Git metadata and can produce different hashes.

## Inputs and boundaries

- Build the updated checkout with cached modules. The telemetry and LuCI fixes are integrated into the source. Do not apply the archived patches again.
- Use a disposable Linux amd64 build environment with loopback only. The recorded run used Go 1.27.4, apk-tools 3.0.12-r0, QEMU user-mode and the pin’s commit timestamp for `SOURCE_DATE_EPOCH`. Keep the daemon and optional LuCI APKs separate.
- Keep the service disabled in the package, `apply=0`, discovery off and `manage_neighbors=0`. The daemon still processes runtime commands if enabled. An older `telemetry_only` setting provides no protection here.
- For usteer sites, leave the publisher disabled. Only a standalone site with a single writer can opt into hostapd updates. The [local UCI file](../packaging/files/etc/config/unifi-openwrt), [init script](../packaging/files/etc/init.d/unifi-openwrt), [CLI](../cmd/uow/main.go) and LuCI expose the same default.
- Keep the daemon and bundled init script together. An older init script blocks a binary-only update. Preserve the existing identity and state directory. No migration, release or device changes are part of this build.

## Verification

| Gate | Required evidence |
|---|---|
| Source | Check the [manifest](shared10/source.sha256) from the project root. The archived [coverage table](shared10/coverage.tsv) describes the earlier committed inputs only. |
| Report | Decode the adopted inform. Require actual memory, no synthetic inventory on missing collection, EHT160/EHT320, 25%/10% survey deltas and no cross-channel subtraction. |
| Scan | Verify 5180 MHz maps to 36 and 6535 MHz to 117. Isolate shared cache and survey rows. Validate 5935 MHz and the 6 GHz range, center frequencies and the report bytes. |
| Ownership | Default scans still report to UniFi. No writes with usteer, missing data, changed state, an unknown peer or conflicting attributes. Check a successful standalone addition as a positive control. |
| UI | Check LuCI form defaults, restricted RPC methods, cached reading state and browser polling in visible, hidden and detached views. |
| Service | Run the Linux checks and race suite. Confirm the main CLI refuses provisioning and FT relay options. Verify the installer using only a local fake target. |
| Packaging | Verify Linux ARM64 metadata and CLI behavior under QEMU. Extract both unsigned APKs and compare contents, executable modes and private configuration permissions. Record byte counts and hashes. |
| Isolated FT | Run the two explicitly privileged tests in disposable namespaces. Require a separate PASS for each. Keep the deployed relay disabled and FT-over-MLO deferred. |

See [reproduction commands](shared10/README.md), [artifact hashes](shared10/results.md#artifact-hashes) and [remaining limits](shared10-heavy-audit.md#upgrade-compatibility). These checks establish offline behavior. Nothing ran on real AP hardware.
