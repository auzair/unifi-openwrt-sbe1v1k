# Shared10 UniFi offline tests

[Audit](../shared10-heavy-audit.md) · [Build specification](../BUILD-SPEC.md) · [Test results](results.md) · [Historical comparison](baseline-49d13c1.md)

Run these commands from the standalone UniFi project root. Use a disposable checkout containing the fixes in [`34baa0f`](https://github.com/auzair/unifi-openwrt-sbe1v1k/commit/34baa0fb10f6b930acd8e77dbf2ce97c01b2155b) and this test kit. A fresh checkout of `49d13c1` leaves out the fixes and new tests. No controller, real SSH target, adoption state or site credentials are needed.

## Ordinary Linux tests

Use a non-root Linux account with loopback as the only interface, cached Go modules and the repository’s build tools. The [runner](test-agent.sh) checks the namespace, disables Go downloads, clears opt-in test variables and runs the current source directly. It writes the ARM64 binary under `dist/`.

```sh
sha256sum -c docs/shared10/source.sha256
bash docs/shared10/test-agent.sh
```

This covers `sh tools/check.sh`, the race suite and focused [packet](../../internal/device/shared10_test.go), [scanner](../../cmd/uow/shared10_test.go) and [neighbor](../../internal/openwrt/shared10_test.go) tests. The service and installer suites use private fixtures. The scanner and publisher tests use private `iw` and `ubus` fixtures. No privileged networking test runs by default.

## LuCI

Run the Node contract test and the offline Chromium fixture with Playwright already installed. Set `CHROME` to the local browser path if needed. The browser fixture blocks requests and supplies its own RPC responses.

```sh
node tools/test-luci.js
node docs/shared10/browser.cjs packaging/luci/htdocs/luci-static/resources/view/unifi-openwrt
```

## Optional tests

### Inform compatibility and guest rules

Use a temporary directory inside the same offline Linux environment. The file extension simulates replies for a cross-build decoder check. No external implementation participates.

```bash
(
  set -euo pipefail
  export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOWORK=off
  tmp=$(mktemp -d)
  trap 'rm -rf -- "$tmp"' EXIT
  mkdir "$tmp/base" "$tmp/prior" "$tmp/new"
  git archive 49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb | tar xf - -C "$tmp/base"
  (cd "$tmp/base" && INFORM_INTEROP_OUT="$tmp/prior" go test -count=1 -run '^TestInteropWrite$' ./internal/inform)
  for f in "$tmp/prior"/*.bin; do mv "$f" "${f%.bin}.reply.bin"; done
  INFORM_INTEROP_IN="$tmp/prior" INFORM_INTEROP_OUT="$tmp/new" go test -count=1 -v -run '^TestInterop' ./internal/inform
  for f in "$tmp/new"/*.bin; do mv "$f" "${f%.bin}.reply.bin"; done
  (cd "$tmp/base" && INFORM_INTEROP_IN="$tmp/new" go test -count=1 -v -run '^TestInteropRead$' ./internal/inform)
  GUEST_NFT_OUT="$tmp/guest.rules" go test -count=1 -v -run '^TestGuestDump$' ./internal/openwrt
  test -s "$tmp/guest.rules"
)
```

### Privileged FT relay

On a trusted Linux test host with cached modules, `ip`, `unshare`, `setpriv` and permission to run noninteractive sudo, use the [isolated runner](test-ft-isolated.sh) as a non-root user. It compiles first. Each test starts in a new network, mount and PID namespace. The runner mounts a private sysfs, requires that only loopback is visible and limits the test process to network administration and raw socket capabilities. A skipped test or missing PASS fails the runner. Never set `UOW_FT_NETTEST` in the host namespace.

```sh
bash docs/shared10/test-ft-isolated.sh
```

The [test record](results.md#isolated-ft-relay-tests) explains the VLAN interface teardown message. These tests do not enable FT on any AP.

## Packages

Run in the same disposable Linux copy after the ordinary tests, with apk-tools 3 and QEMU user-mode.

```sh
(
  set -eu
  umask 022
  export SOURCE_DATE_EPOCH="$(git show -s --format=%ct HEAD)"
  export APK="$(command -v apk)"
  sh tools/mkapk.sh
  sh tools/mkluci-apk.sh
  for pkg in dist/apk/*.apk; do "$APK" --allow-untrusted verify "$pkg"; done
  wc -c dist/openwrt/bin/uow-aarch64 dist/apk/*.apk
  sha256sum dist/openwrt/bin/uow-aarch64 dist/apk/*.apk
  qemu-aarch64 dist/openwrt/bin/uow-aarch64 -capabilities
)
```

This checks unsigned integrity. The recorded build also extracted both APKs and compared their contents with the corresponding inputs. No APK was installed.

## Historical negative controls

[replay-baseline.sh](replay-baseline.sh) is the original pinned-source runner. Pass it the path to a separate local checkout whose HEAD is at the historical pin. It tests a disposable clone of that checkout and uses the archived [packet](payload_test.go.in) and [runtime](runtime_test.go.in) fixtures plus the old [telemetry](telemetry.patch) and [view](unifi-views.patch) patches. It deliberately omits the integrated scan and ownership changes. At `49d13c1` it should exit 1 with the [four earlier scan failures](baseline-49d13c1.md#six-ghz-failure). Use `test-agent.sh` for the current tree.
