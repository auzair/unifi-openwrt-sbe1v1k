# Moving an existing unifi-wrt installation to this fork

This guide covers an adopted, telemetry-only **manual SSH installation** on an Askey SBE1V1K. Changing the Git repository has no effect on a running AP. Schedule the service change separately. Nothing in this procedure requires forgetting the AP or applying controller settings.

| Component | Earlier installation | Current SSH installation |
| --- | --- | --- |
| Agent | `/usr/bin/unifi-wrt` | `/usr/bin/uow` |
| Service and UCI config | `/etc/init.d/unifi-openwrt` and `/etc/config/unifi-openwrt` | Same paths, different service script |
| Default state directory | `/root/uow-telemetry-state` | `/etc/unifi-openwrt/state` |

The two agents use the same [saved state format](../internal/device/session.go). An explicit `state_dir` overrides either default. The new installer refuses to overwrite an existing service. Its `--binary-only` option requires the new executable path and a matching init script.

The same procedure applies to an earlier manual `uow` installation with an incompatible init script. Keep its existing state path. The new daemon handles runtime commands even with `apply=0`, including reboots, client blocks, LED changes and RF scans. Review saved controller settings before starting it.

## Plan the handoff

1. Use wired management and start with one AP. Check which executable the service runs and whether a package manager owns it. Stop here for package-managed installs, pending recovery, an active management configuration or an unknown state directory.
2. Record the current service enablement, model, WLAN mappings, uplink, controller URL and effective `state_dir` privately. Verify that the directory contains the adopted unit’s `state.json`. Save configuration checksums and a protected off-device backup of the binary, init script, UCI configuration and complete state directory. Keep each AP’s backup separate.
3. Build the `main` branch. Prepare a private, mode-600 `*.local.config` from the [example](../packaging/files/etc/config/unifi-openwrt). Preserve the original settings and set `state_dir` explicitly to the existing location. Keep `enabled=1`, `uplink_port=wan`, `apply=0` and all provisioning options off. Remove the obsolete `telemetry_only` setting. Check that the state directory is covered by your firmware backup policy.
4. During the maintenance window, stop the old service and confirm the process has exited. Refresh the state backup while the agent is stopped. Disable the old service and move its binary, init script and UCI file into a protected rollback directory outside their active paths. Leave the state directory in place. Do not run both agents together.
5. Follow the [SSH installation instructions](../README.md#build-and-install-one-ap) with the prepared configuration. Skip new-device adoption. Confirm that the existing record receives a fresh inform, `uow -status` reports `"apply":false` and the [live readings](lab-validation.md) match. Compare unrelated UCI files with the saved checksums.

## If verification fails

Stop and disable the new service before restoring the old files. Retain a private copy of the failed state. Restore the original binary, service, configuration and matching state snapshot for that AP, including ownership and permissions. Restore the previous enablement, start the original service and check for a fresh inform. Investigate a duplicate or pending adoption before any further attempt.

The [offline installer test](../tools/check-install.sh) checks refusal and file preservation with a disposable fixture. This handoff has not been tested on live hardware.
