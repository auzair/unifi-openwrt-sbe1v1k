#!/bin/sh
# SPDX-License-Identifier: GPL-2.0-or-later
# Package the Askey ARM64 binary with apk-tools v3 on Linux.
# Run tools/build.sh first. Set APK to the path of a host apk with mkpkg.
set -e
cd "$(dirname "$0")/.."
top=$(pwd)
pkg=unifi-openwrt-sbe1v1k
mk=packaging/openwrt/$pkg/Makefile

die() { echo "mkapk: $*" >&2; exit 1; }
[ "${1-}" != --get-apk ] || { sh tools/get-apk.sh; exit; }
APK=${APK:-$HOME/.local/opt/apk-tools/bin/apk}
[ -x "$APK" ] || APK=$(command -v apk || true)
[ -n "$APK" ] && [ -x "$APK" ] || die "set APK to a host apk-tools 3 executable"
[ "$#" -eq 0 ] || die "this script builds only for aarch64_cortex-a53"
[ -f "$mk" ] || die "missing $mk"
mkvar() { sed -n "s/^$1:=//p" "$mk"; }
VERSION=${VERSION:-$(mkvar PKG_VERSION)-r$(mkvar PKG_RELEASE)}
OUT=${OUT:-dist/apk}
mkdir -p "$OUT"; OUT=$(cd "$OUT" && pwd)

# the Makefile's postinst/postrm blocks, with make's $$ turned back into $
mkblock() { sed -n "/^define Package\/$pkg\/$1\$/,/^endef\$/p" "$mk" | sed '1d;$d;/^#!/d;s/\$\$/$/g'; }

arch=aarch64_cortex-a53
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
umask 022

# apk records owner names, resolved through <root>/etc/passwd: map our
# uid/gid to root so the packaged files are root:root without fakeroot
mkdir -p "$work/ids/etc"
echo "root:x:$(id -u):$(id -g)::/root:/bin/sh" > "$work/ids/etc/passwd"
echo "root:x:$(id -g):" > "$work/ids/etc/group"

# Variables in the generated scripts expand on OpenWrt at installation time.
# shellcheck disable=SC2016
hdr='[ -s ${IPKG_INSTROOT}/lib/functions.sh ] || exit 0
. ${IPKG_INSTROOT}/lib/functions.sh
export root="${IPKG_INSTROOT}"
export pkgname="'$pkg'"'
# shellcheck disable=SC2016
{ echo '#!/bin/sh'; echo '[ "${IPKG_NO_SCRIPT}" = "1" ] && exit 0'; echo "$hdr"
  echo add_group_and_user; echo default_postinst; mkblock postinst; } > "$work/post-install"
{ echo '#!/bin/sh'; echo 'export PKG_UPGRADE=1'; sed 1d "$work/post-install"; } > "$work/post-upgrade"
{ echo '#!/bin/sh'; echo "$hdr"; echo default_prerm; } > "$work/pre-deinstall"
{ echo '#!/bin/sh'; mkblock postrm; } > "$work/post-deinstall"
{ echo '#!/bin/sh'; mkblock preinst; } > "$work/pre-install"
cp "$work/pre-install" "$work/pre-upgrade"
for s in pre-install pre-upgrade post-install post-upgrade pre-deinstall post-deinstall; do sh -n "$work/$s" || die "bad $s script"; done

# Include only the disabled example configuration and the telemetry service.
r=$work/root
mkdir -p "$r/usr/libexec" "$r/usr/bin" "$r/etc/init.d" "$r/etc/config" "$r/lib/upgrade/keep.d" "$r/lib/apk/packages"
install -m 755 packaging/files/etc/init.d/unifi-openwrt "$r/etc/init.d/unifi-openwrt"
install -m 755 packaging/files/etc/init.d/unifi-openwrt-recover "$r/etc/init.d/unifi-openwrt-recover"
install -m 755 packaging/files/usr/libexec/uow-rollback "$r/usr/libexec/uow-rollback"
install -m 600 packaging/files/etc/config/unifi-openwrt "$r/etc/config/unifi-openwrt"
# conffiles the package does not ship go to sysupgrade's keep list
echo /etc/unifi-openwrt/ > "$r/lib/upgrade/keep.d/$pkg"
echo /etc/config/unifi-openwrt > "$work/conffiles"
desc=$(sed -n "/^define Package\/$pkg\/description\$/,/^endef\$/p" "$mk" | sed '1d;$d' | tr -s ' \t\n' ' ' | sed 's/^ //;s/ $//')

bin=dist/openwrt/bin/uow-aarch64
[ -f "$bin" ] || die "missing $bin; run tools/build.sh"
install -m 755 "$bin" "$r/usr/bin/uow"
p=$r/lib/apk/packages
rm -f "$p/$pkg.list" "$p/$pkg.conffiles" "$p/$pkg.conffiles_static"
(cd "$r" && find . \( -type f -o -type l \) | sed 's|^\.||' | sort) > "$work/list"
mv "$work/list" "$p/$pkg.list"
cp "$work/conffiles" "$p/$pkg.conffiles"
while read -r f; do
	[ -f "$r$f" ] && echo "$f $(sha256sum < "$r$f" | cut -d' ' -f1)"
done < "$work/conffiles" > "$p/$pkg.conffiles_static"
chmod 644 "$p"/*
[ -z "$SOURCE_DATE_EPOCH" ] || find "$r" -exec touch -h -d "@$SOURCE_DATE_EPOCH" {} +
f=$OUT/${pkg}_${VERSION}_$arch.apk
"$APK" --root "$work/ids" mkpkg \
	--info "name:$pkg" \
	--info "version:$VERSION" \
	--info "description:$desc" \
	--info "arch:$arch" \
	--info "license:$(mkvar PKG_LICENSE)" \
	--info "origin:$pkg" \
	--info "depends:lldpd ethtool rpcd-mod-iwinfo jsonfilter iw !unifi-openwrt" \
	--script "pre-install:$work/pre-install" \
	--script "pre-upgrade:$work/pre-upgrade" \
	--script "post-install:$work/post-install" \
	--script "post-upgrade:$work/post-upgrade" \
	--script "pre-deinstall:$work/pre-deinstall" \
	--script "post-deinstall:$work/post-deinstall" \
	--files "$r" \
	--output "$f"
echo "built ${f#"$top"/}"
