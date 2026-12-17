# Released UniFi agents

Follow the [project rules](../AGENTS.md). Describe only behavior present in the specific `unifi-openwrt` or `unifi-wrt` release being documented. Verify the source revision and its bundled service before attributing a fix to a release.

## Architecture and patch boundaries

- `cmd/uow/main.go` runs the agent. `internal/openwrt` collects measurements and maps them to UniFi fields. `internal/device` assembles the adopted payload. `internal/inform` handles the device protocol.
- The standalone service uses `/usr/bin/uow` and defaults to `/etc/unifi-openwrt/state`. The legacy service uses `/usr/bin/unifi-wrt` and defaults to `/root/uow-telemetry-state`. Preserve the configured directory, identity and adoption keys. Never run both services for one identity.
- Preserve the adopted payload fix that protects collected statistics from simulator defaults. Check decoded informs after changes to UniFi fields. Verify the release’s mode guards in both the daemon and its service. Keep optional UniFi status and log views in `packaging/luci` separate from the daemon.

## Build and test

Run commands from a disposable copy of the relevant release with cached Go modules. Use the scripts bundled with that revision.

| Command | Purpose |
|---|---|
| `sh tools/build.sh` | Build the Linux ARM64 daemon. The standalone output is `dist/openwrt/bin/uow-aarch64` and the legacy output is `dist/unifi-wrt-linux-arm64`. |
| `sh tools/check.sh` | Run the Linux checks for formatting, dependencies, vet, Go tests, mode guards and the build. The standalone suite also checks the service and offline installer. |
| `node tools/test-luci.js` | Check the standalone UniFi views and RPC contracts when the release includes the optional package. |

## Safety

Use `-telemetry-only` only on releases that support it. Treat provisioning and runtime commands separately. Check the bundled CLI, init script and LuCI capabilities together. On builds that support runtime commands, `apply=0` can still allow reboots, client actions, scans and hostapd neighbor updates. A saved `telemetry_only` option alone establishes no restriction. Keep all tests offline, with provisioning and FT relay disabled. Preserve the adoption responder’s access restrictions. Use synthetic identifiers and local fixtures. Keep credentials, controller replies and adoption state private. Do not contact APs or a controller, deploy, change versions or publish from a documentation task.
