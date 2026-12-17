# Packaging the SBE1V1K UniFi service

The [SSH installer](../README.md#build-and-install-one-ap) is the simplest path. The package option below is for users who build their own OpenWrt packages. It uses the same [disabled configuration](../packaging/files/etc/config/unifi-openwrt) and [procd service](../packaging/files/etc/init.d/unifi-openwrt). The package conflicts with upstream `unifi-openwrt` because both own the same paths. Do not install it over a manual installation.

## Build an APK on Linux

Use Go 1.26 or newer and a Linux host with an apk-tools 3 executable supporting `mkpkg`, such as the host tool from an OpenWrt build tree. Run from the repository root.

```sh
sh tools/build.sh
APK=/path/to/openwrt/staging_dir/host/bin/apk sh tools/mkapk.sh
```

The result is an unsigned `dist/apk/unifi-openwrt-sbe1v1k_*_aarch64_cortex-a53.apk`. On the AP, check `cat /etc/apk/arch` and `cat /tmp/sysinfo/board_name` first. The expected values are `aarch64_cortex-a53` and `askey,sbe1v1k`. Use your normal trusted package distribution process. Keep the AP's existing Wi-Fi configuration and full wpad package.

The shipped service starts disabled. Set `inform_url`, `hostname`, `wlan_ids` if needed, and `enabled '1'` in `/etc/config/unifi-openwrt`. Keep `uplink_port 'wan'`. Then run the following on the AP.

```sh
/etc/init.d/unifi-openwrt enable
/etc/init.d/unifi-openwrt start
```

The package marks the service configuration for preservation and includes `/etc/unifi-openwrt/` in the upgrade keep list. Treat backups of this directory as sensitive. Upgrades reset `apply` to `0`, remove the legacy mode option and restart an enabled daemon. Review saved controller settings before upgrading. Runtime commands, including reboots and client blocks, are active in preview.

## Build with an OpenWrt SDK

The [package recipe](../packaging/openwrt/unifi-openwrt-sbe1v1k/Makefile) targets `qualcommbe/ipq95xx`. Use the matching SDK with the packages feed and its Go toolchain. Point `UOW_SRC_DIR` at this checkout if the feed symlink does not resolve to the source root.

The host APK build was checked with apk-tools 3.0.5. A full SDK build, package installation, migration and firmware upgrade remain unverified.
