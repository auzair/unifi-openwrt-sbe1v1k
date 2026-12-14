#!/bin/sh
# SPDX-License-Identifier: GPL-2.0-or-later
# Verified host apk-tools bootstrap, adapted from mucnet.
set -eu
APK_STATIC_VER=${APK_STATIC_VER:-}
APK_STATIC_DIR=$HOME/.local/opt/apk-tools/bin

die() { echo "mkapk: $*" >&2; exit 1; }

# Alpine's apk-tools-static (x86_64 hosts). The download goes into its own
# new directory and is checked against the index before anything is used.
get_apk() {
	[ "$(uname -m)" = x86_64 ] || die "--get-apk knows x86_64 hosts only; build apk-tools 3 from source"
	base=https://dl-cdn.alpinelinux.org/alpine/edge/main/x86_64
	dl=$(mktemp -d); trap 'rm -rf "$dl"' EXIT
	mkdir "$dl/index" "$dl/pkg" "$dl/x"
	curl -fsS -o "$dl/index/APKINDEX.tar.gz" "$base/APKINDEX.tar.gz"
	tar -xzf "$dl/index/APKINDEX.tar.gz" -C "$dl/index" APKINDEX 2>/dev/null
	if [ -z "$APK_STATIC_VER" ]; then
        APK_STATIC_VER=$(awk -v RS= '$0 ~ "\nP:apk-tools-static\n"' "$dl/index/APKINDEX" | sed -n 's/^V://p')
    fi
    case "$APK_STATIC_VER" in 3.*) ;; *) die "expected apk-tools 3 in the host index";; esac
    want=$(awk -v RS= -v v="$APK_STATIC_VER" '$0 ~ "\nP:apk-tools-static\n" && $0 ~ "\nV:" v "\n"' "$dl/index/APKINDEX" | sed -n 's/^C://p')
	[ -n "$want" ] || die "apk-tools-static $APK_STATIC_VER is no longer in Alpine edge; set APK_STATIC_VER"
	curl -fsS -o "$dl/pkg/p.apk" "$base/apk-tools-static-$APK_STATIC_VER.apk"
	# an apk v2 file is three gzip streams: signature, control, data; the
	# index holds the SHA-1 of the control stream, which holds the data's SHA-256
	got=$(python3 -I -c '
import sys, zlib, hashlib, base64
b = open(sys.argv[1], "rb").read(); segs = []; off = 0
while off < len(b):
    d = zlib.decompressobj(31); d.decompress(b[off:])
    n = len(b) - off - len(d.unused_data); segs.append(b[off:off + n]); off += n
print("Q1" + base64.b64encode(hashlib.sha1(segs[1]).digest()).decode(), hashlib.sha256(segs[2]).hexdigest())
' "$dl/pkg/p.apk")
	[ "${got%% *}" = "$want" ] || die "control checksum mismatch"
	tar -xzf "$dl/pkg/p.apk" -C "$dl/x" .PKGINFO sbin/apk.static 2>/dev/null
	[ "$(sed -n 's/^datahash = //p' "$dl/x/.PKGINFO")" = "${got#* }" ] || die "data checksum mismatch"
	mkdir -p "$APK_STATIC_DIR"
	install -m 755 "$dl/x/sbin/apk.static" "$APK_STATIC_DIR/apk"
	"$APK_STATIC_DIR/apk" --version
}

get_apk
