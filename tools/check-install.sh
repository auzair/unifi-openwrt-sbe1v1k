#!/bin/sh
# SPDX-License-Identifier: GPL-2.0-or-later
# Exercise the SSH installer offline with a native build and a disposable AP tree.
set -eu
binary=${1:?Native binary required}
cd "$(dirname "$0")/.."
fixture=$(mktemp -d)
trap 'rm -rf "$fixture"' EXIT
export fixture
mkdir -p "$fixture/bin" "$fixture/etc/config" "$fixture/etc/init.d" \
	"$fixture/usr/bin" "$fixture/usr/libexec" "$fixture/tmp/sysinfo"
touch "$fixture/etc/openwrt_release"
for tool in lldpd lldpctl ethtool iw ubus jsonfilter hexdump; do
	ln -s /bin/false "$fixture/bin/$tool"
done
cat > "$fixture/bin/uci" <<'SH'
#!/bin/sh
set -eu
test "$4" = get
awk -v option="${5##*.}" '$1 == "option" && $2 == option {print $3}' "$3/unifi-openwrt" | tr -d "'"
SH
cat > "$fixture/bin/ssh" <<'SH'
#!/bin/sh
set -eu
test "$1" = root@192.0.2.6
# Replace the three absolute path prefixes and service actions in the script
# sent to SSH. stdin is still the installer's real tar stream.
printf '%s\n' "$2" | sed \
	-e 's|/etc/|$fixture/etc/|g' -e 's|/usr/bin/|$fixture/usr/bin/|g' \
	-e 's|/usr/libexec/|$fixture/usr/libexec/|g' \
	-e 's|mkdir -p /usr/libexec|mkdir -p $fixture/usr/libexec|' \
	-e 's|/tmp/|$fixture/tmp/|g' \
	-e 's|$fixture/etc/init.d/unifi-openwrt-recover enable|echo recover-enable >> "$fixture/actions"|' \
	-e 's|"$init" enable$|echo enable >> "$fixture/actions"|' \
	-e 's|"$init" enabled$|grep -qx enable "$fixture/actions"|' \
	-e 's|"$init" restart$|echo restart >> "$fixture/actions"|' > "$fixture/remote"
sh "$fixture/remote"
SH
chmod 755 "$fixture/bin/uci" "$fixture/bin/ssh"
export PATH="$fixture/bin:$PATH"
example=packaging/files/etc/config/unifi-openwrt
sed "s/enabled '0'/enabled '1'/" "$example" > "$fixture/test.config"
install_agent() {
	sh deploy/install.sh 192.0.2.6 "$1" "$binary" > "$fixture/log" 2>&1
}
refuse() {
	if install_agent "$1"; then echo "Unexpected install of $1" >&2; exit 1; fi
	grep -Fq "$2" "$fixture/log" || { cat "$fixture/log" >&2; exit 1; }
}
echo wrong > "$fixture/tmp/sysinfo/board_name"
refuse "$fixture/test.config" 'Expected an Askey'
echo askey,sbe1v1k > "$fixture/tmp/sysinfo/board_name"
refuse "$example" 'Expected enabled=1'

sed "s/apply '0'/apply 'invalid'/" "$fixture/test.config" > "$fixture/invalid.config"
refuse "$fixture/invalid.config" 'Expected apply=0 or apply=1'
if ! "$binary" -capabilities | grep -q '"management_build":true'; then
	sed "s/apply '0'/apply '1'/" "$fixture/test.config" > "$fixture/apply.config"
	refuse "$fixture/apply.config" 'only available on develop'
fi

# Exercise both installer paths against a simulated legacy SSH installation.
legacy=$fixture/usr/bin/unifi-wrt
init=$fixture/etc/init.d/unifi-openwrt
conf=$fixture/etc/config/unifi-openwrt
mkdir "$fixture/state"
echo '{"adopted":true}' > "$fixture/state/state.json"
echo legacy > "$legacy"
chmod 755 "$legacy"
echo legacy-service > "$init"
sed "s|/etc/unifi-openwrt/state|$fixture/state|" "$fixture/test.config" > "$conf"
sha256sum "$legacy" "$init" "$conf" "$fixture/state/state.json" > "$fixture/original"
refuse "$fixture/test.config" 'Legacy unifi-wrt installation'
refuse --binary-only 'Legacy unifi-wrt installation'
sha256sum -c "$fixture/original" > /dev/null
test ! -e "$fixture/actions"
test ! -e "$fixture/usr/bin/uow"
mv "$init" "$fixture/old-service"
mv "$conf" "$fixture/test.config"
# A remaining legacy executable alone must still block setup.
refuse "$fixture/test.config" 'Legacy unifi-wrt installation'
mv "$legacy" "$fixture/old-agent"
test ! -e "$fixture/usr/bin/uow"
install_agent "$fixture/test.config" || { cat "$fixture/log" >&2; exit 1; }
refuse "$fixture/test.config" 'Existing service found'
cmp "$fixture/test.config" "$conf"
echo '{"adopted":true}' | cmp - "$fixture/state/state.json"
echo '# Local change' >> "$conf"
cp "$conf" "$fixture/before"
install_agent --binary-only || { cat "$fixture/log" >&2; exit 1; }
cmp "$fixture/before" "$conf"
cmp "$binary" "$fixture/usr/bin/uow"
test -x "$fixture/usr/libexec/uow-rollback"
test -x "$fixture/etc/init.d/unifi-openwrt-recover"
case "$("$binary" -capabilities)" in
    *'"management_build":true'*) test "$(grep -cx recover-enable "$fixture/actions")" = 2;;
    *) ! grep -qx recover-enable "$fixture/actions";;
esac
mkdir -p "$fixture/etc/unifi-openwrt/rollback"
touch "$fixture/etc/unifi-openwrt/rollback/pending"
refuse --binary-only 'Provisioning recovery pending'
cmp "$binary" "$fixture"/tmp/unifi-wrt-prev.*/agent
test "$(grep -cx restart "$fixture/actions")" = 2
echo 'Offline install and update checks passed'
