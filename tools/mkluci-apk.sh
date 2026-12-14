#!/bin/sh
# SPDX-License-Identifier: GPL-2.0-or-later
set -eu
cd "$(dirname "$0")/.."
APK=${APK:-$HOME/.local/opt/apk-tools/bin/apk}
VERSION=${VERSION:-0.1.2-r1}
OUT=${OUT:-dist/apk}
pkg=luci-app-unifi-openwrt
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/root" "$work/ids/etc" "$OUT"
cp -R packaging/luci/root/. "$work/root/"
chmod 755 "$work/root/usr/libexec/rpcd/luci.unifi-openwrt"
cp -R packaging/luci/htdocs "$work/root/htdocs"
mv "$work/root/htdocs" "$work/root/www"
mkdir -p "$work/root/lib/apk/packages"
(cd "$work/root" && find . -type f | sed 's|^\.||' | sort) > "$work/root/lib/apk/packages/$pkg.list"
printf 'root:x:%s:%s::/root:/bin/sh\n' "$(id -u)" "$(id -g)" > "$work/ids/etc/passwd"
printf 'root:x:%s:\n' "$(id -g)" > "$work/ids/etc/group"
printf '%s\n' '#!/bin/sh' '[ -z "${IPKG_INSTROOT}" ] || exit 0' '[ -x /etc/init.d/rpcd ] && /etc/init.d/rpcd reload >/dev/null 2>&1 || true' > "$work/post-install"
sh -n "$work/post-install"
"$APK" --root "$work/ids" mkpkg --info "name:$pkg" --info "version:$VERSION" \
	--info 'description:Optional LuCI settings and status for UniFi OpenWrt' \
	--info 'arch:noarch' --info 'license:GPL-2.0-or-later' --info "origin:$pkg" \
	--info 'depends:luci-base unifi-openwrt-sbe1v1k' --script "post-install:$work/post-install" --script "post-upgrade:$work/post-install" --files "$work/root" \
	--output "$OUT/${pkg}_${VERSION}_noarch.apk"
