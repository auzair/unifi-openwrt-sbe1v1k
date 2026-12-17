# Historical test record for the unmodified and two-patch builds

**17 December 2026 · [`49d13c1`](https://github.com/auzair/unifi-openwrt-sbe1v1k/tree/49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb) · Before integration. Extended suite failed. See the [current results](results.md).**

[Audit](../shared10-heavy-audit.md) · [Run the checks](README.md) · [Build spec](../BUILD-SPEC.md)

The [runner](replay-baseline.sh) returned **exit 1** on two complete attempts. Both builds passed the repository checks. The separate 6 GHz test failed on both builds. The first attempt tested three symptoms. The final run added a mixed-band survey and reproduced all four. No AP, controller or radio was contacted.

| Test | Pinned source | With both review patches |
|---|---|---|
| Linux repository suite | 231 top-level Go tests passed, 5 skipped | 232 passed, 5 skipped |
| Module verification, format, vet, race run | Passed | Passed |
| Mode, fake service, mocked install and update | Passed | Passed |
| Extra adopted packet | Failed as expected on the unpatched input | Passed |
| Additional scan and neighbor regression | **Failed on 6 GHz**, 5 GHz passed | **Failed on 6 GHz**, 5 GHz passed |
| LuCI contract and RPC | Passed | Passed |
| Extra browser test | Failed on row replacement | Passed |
| ARM64 build, argument checks, unsigned package integrity | Passed | Passed |

The extra tests are reported separately. The second repository suite includes `TestShared10Inform`. The scan probe ran outside each standard suite. Eight packages contained tests. Three had no test files.

## Six GHz failure

The final run produced the same four diagnostics on the clean and patched copies of `49d13c1`. A separate comparison reproduced all four on `1c614f2`. The [probe](runtime_test.go.in#L86-L138) uses a 5180 MHz control and a 6535 MHz target. All values below are synthetic.

```text
shared10_test.go:103: scan channel=0 want 117
    shared10_test.go:107: spectrum rows=0 want channel 117
    shared10_test.go:119: shared survey 6e centers=[5180] want [6535]
    shared10_test.go:134: neighbor frequency=2992 want 6535 (class=81 channel=117 PHY=7)
    --- PASS: TestShared10SixGHz/na (0.00s)
    --- FAIL: TestShared10SixGHz/6e (0.00s)
```

With no scan results the neighbor mock received no write. A completed scan with no matching siblings produced a request containing only the local entry, dropping the externally supplied peer from the request. This confirms the requested list contents only.

## Packet and preview results

The unmodified packet produced these expected negative controls. The following test lines are from the patched copy.

```text
shared10_test.go:75: partial collector leaked radio_table
    shared10_test.go:115: 6e ht=20
    shared10_test.go:121: radio_table na cu=2 want 25
    shared10_test.go:121: radio_table 6e cu=0 want 10
    shared10_test.go:121: radio_table_stats na cu=2 want 25
    shared10_test.go:121: radio_table_stats 6e cu=0 want 10
    shared10_test.go:131: cross-channel delta
== patched adopted packet ==
=== RUN   TestAdoptedPayloadStats
--- PASS: TestAdoptedPayloadStats (0.00s)
=== RUN   TestShared10Inform
--- PASS: TestShared10Inform (0.00s)
PASS
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/device	0.009s
```

Both builds passed the isolated preview and command tests. The mocked daemon proposed one change, issued no UCI mutation, requested a disconnect and tried a 90-second fallback block. The extra decoder test inspected the action list only. The service fixture with an obsolete `telemetry_only=1` setting emitted the same arguments as the default. The installer refused an old init script without replacing the mock files.

## Artifact hashes

Go 1.27.4 on Linux amd64 targeted Linux ARM64. Git 2.55.0, apk-tools 3.0.12-r0 and QEMU 11.0.3 were used. The build and tests ran in a disposable Linux environment with only loopback networking. Go module downloads were disabled. Both binaries embedded `49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb`. The clean binary had `vcs.modified=false`, the review build had `true`. Independent builds reproduced each binary digest.

| Variant | Filename | Bytes | SHA-256 |
|---|---|---:|---|
| Clean | `uow-aarch64` | 9,175,200 | `548209e9922473014d5220bd9dfbdffae1c920c20c98020adcb2e506f16fb983` |
| Clean | `unifi-openwrt-sbe1v1k_0.3.1-r1_aarch64_cortex-a53.apk` | 3,653,033 | `abdd901872767acc87caa40ce70c37862b743804744ad9813a2eda858920f821` |
| Clean | `luci-app-unifi-openwrt_0.1.2-r1_noarch.apk` | 9,147 | `3b877d90d754bcb17e0445d8f074999db224eb8cc1242352f7e5a471fa2a2bb0` |
| Review | `uow-aarch64` | 9,175,200 | `e656a8bec790f66b4ad7c4d8d5c4299894d0084b6911b1e752de64c7f4b9b42c` |
| Review | `unifi-openwrt-sbe1v1k_0.3.1-r1_aarch64_cortex-a53.apk` | 3,653,808 | `cca3f49ad0b495ce55e805305f84b58e9023c0e050d847985828e0f86bfe6505` |
| Review | `luci-app-unifi-openwrt_0.1.2-r1_noarch.apk` | 9,421 | `c51360cc8fc41a8e0453bf2ca5fa834b5b102ba85874e75c4c6e286c9916fa02` |

The APKs are unsigned local test outputs. Archive verification allowed unsigned inputs. Extracted daemon and service files matched their sources. The binary mode was `0755`, configuration mode `0600`, `enabled=0`, `apply=0` and the keep list included `/etc/unifi-openwrt/`. LuCI files matched the source for each variant. No release signing, SDK build, package installation, live adoption or performance measurement was performed.

Both binaries returned `{"management_build":false}` in QEMU, accepted `-models -ap local -apply=0` and rejected `-apply=1` and the removed `-telemetry-only` flag. These are early-exit CLI checks.

## Skips and scope

- `TestInteropRead` and `TestInteropWrite` skipped by default. In a separate run each fork revision decoded CBC and GCM fixtures from the other using the test file naming convention. The peers were `1c614f2` and `49d13c1`. This was a cross-revision codec check only.
- `TestGuestDump` skipped by default. The separate text export produced a nonempty file. No firewall rules were loaded.
- `TestPlumbing` and `TestPlumbingBridgeVLAN` require privileged, isolated interfaces. Both remained skipped. FT relay was never enabled.
- The browser blocked all requests and used local mocks. The additional scan probe supplied text and counters directly. No conclusion about actual channel dwell, peer removal, roaming or controller presentation follows.

## Run transcripts

The Linux and Chromium outputs below are from this audit. The CLI error messages and scan failures are preserved.

<details>
<summary>Complete final runner output</summary>

```text
unifi-openwrt-sbe1v1k 49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb go version go1.27.4 linux/amd64
== pinned source ==
all modules verified
?   	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/owplan	[no test files]
?   	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/owprobe	[no test files]
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/uow	0.206s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/device	1.560s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/discovery	0.014s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/ftrelay	0.615s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/inform	0.043s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/models	0.011s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/openwrt	0.662s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/translate	0.012s
?   	github.com/auzair/unifi-openwrt-sbe1v1k/internal/unifiapi	[no test files]
Main mode checks passed
SBE1V1K main service checks passed
Offline install and update checks passed
Built dist/openwrt/bin/uow-aarch64
9175200 dist/openwrt/bin/uow-aarch64
548209e9922473014d5220bd9dfbdffae1c920c20c98020adcb2e506f16fb983  dist/openwrt/bin/uow-aarch64
	build	vcs.revision=49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb
	build	vcs.modified=false
	build	GOOS=linux
	build	GOARCH=arm64
	build	CGO_ENABLED=0
== pinned source runtime and scan probes ==
=== RUN   TestProvisioningBoundary
--- PASS: TestProvisioningBoundary (0.00s)
=== RUN   TestLostUplinkClearsPreviousPortPlan
--- PASS: TestLostUplinkClearsPreviousPortPlan (0.00s)
=== RUN   TestRuntimeCommandsAndPreview
2026/12/17 10:19:10 KICK: disconnecting 02:00:00:00:00:01 (Reconnect from the controller)
2026/12/17 10:19:10 BLOCK: 1 client(s) blocked: [02:00:00:00:00:02]
2026/12/17 10:19:10 USERS (log-only): would keep device logins []
2026/12/17 10:19:10 PLAN (log-only, not applied): 1 change(s)
2026/12/17 10:19:10 LIMITS (log-only): []
2026/12/17 10:19:10 BANDSTEERING (log-only): mode "" on []
2026/12/17 10:19:10 GUEST (log-only): guest interfaces []
--- PASS: TestRuntimeCommandsAndPreview (0.04s)
=== RUN   TestShared10PreviewReplies
=== RUN   TestShared10PreviewReplies/restart
=== RUN   TestShared10PreviewReplies/scan
=== RUN   TestShared10PreviewReplies/spectrum-scan
=== RUN   TestShared10PreviewReplies/locate
=== RUN   TestShared10PreviewReplies/upgrade
=== RUN   TestShared10PreviewReplies/setdefault
--- PASS: TestShared10PreviewReplies (0.00s)
    --- PASS: TestShared10PreviewReplies/restart (0.00s)
    --- PASS: TestShared10PreviewReplies/scan (0.00s)
    --- PASS: TestShared10PreviewReplies/spectrum-scan (0.00s)
    --- PASS: TestShared10PreviewReplies/locate (0.00s)
    --- PASS: TestShared10PreviewReplies/upgrade (0.00s)
    --- PASS: TestShared10PreviewReplies/setdefault (0.00s)
=== RUN   TestShared10NeighborReplacement
2026/12/17 10:19:10 802.11k: test (Example) neighbour list: 0 BSS
    shared10_test.go:82: no results: no write, empty completed scan: request omitted the existing peer
--- PASS: TestShared10NeighborReplacement (0.00s)
PASS
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/uow	0.047s
=== RUN   TestShared10SixGHz
=== RUN   TestShared10SixGHz/na
=== RUN   TestShared10SixGHz/6e
    shared10_test.go:103: scan channel=0 want 117
    shared10_test.go:107: spectrum rows=0 want channel 117
    shared10_test.go:119: shared survey 6e centers=[5180] want [6535]
    shared10_test.go:134: neighbor frequency=2992 want 6535 (class=81 channel=117 PHY=7)
--- FAIL: TestShared10SixGHz (0.00s)
    --- PASS: TestShared10SixGHz/na (0.00s)
    --- FAIL: TestShared10SixGHz/6e (0.00s)
FAIL
FAIL	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/uow	0.004s
FAIL
FAIL pinned source scan and neighbor regression
== unpatched packet negative control ==
    shared10_test.go:75: partial collector leaked radio_table
    shared10_test.go:115: 6e ht=20
    shared10_test.go:121: radio_table na cu=2 want 25
    shared10_test.go:121: radio_table 6e cu=0 want 10
    shared10_test.go:121: radio_table_stats na cu=2 want 25
    shared10_test.go:121: radio_table_stats 6e cu=0 want 10
    shared10_test.go:131: cross-channel delta
== patched adopted packet ==
=== RUN   TestAdoptedPayloadStats
--- PASS: TestAdoptedPayloadStats (0.00s)
=== RUN   TestShared10Inform
--- PASS: TestShared10Inform (0.00s)
PASS
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/device	0.009s
== review patches and packet fixture ==
all modules verified
?   	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/owplan	[no test files]
?   	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/owprobe	[no test files]
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/uow	0.050s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/device	1.270s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/discovery	0.003s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/ftrelay	0.605s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/inform	0.011s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/models	0.004s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/openwrt	0.664s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/translate	0.012s
?   	github.com/auzair/unifi-openwrt-sbe1v1k/internal/unifiapi	[no test files]
Main mode checks passed
SBE1V1K main service checks passed
Offline install and update checks passed
Built dist/openwrt/bin/uow-aarch64
9175200 dist/openwrt/bin/uow-aarch64
e656a8bec790f66b4ad7c4d8d5c4299894d0084b6911b1e752de64c7f4b9b42c  dist/openwrt/bin/uow-aarch64
	build	vcs.revision=49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb
	build	vcs.modified=true
	build	GOOS=linux
	build	GOARCH=arm64
	build	CGO_ENABLED=0
== review patches runtime and scan probes ==
=== RUN   TestProvisioningBoundary
--- PASS: TestProvisioningBoundary (0.00s)
=== RUN   TestLostUplinkClearsPreviousPortPlan
--- PASS: TestLostUplinkClearsPreviousPortPlan (0.00s)
=== RUN   TestRuntimeCommandsAndPreview
2026/12/17 10:19:20 KICK: disconnecting 02:00:00:00:00:01 (Reconnect from the controller)
2026/12/17 10:19:20 BLOCK: 1 client(s) blocked: [02:00:00:00:00:02]
2026/12/17 10:19:20 USERS (log-only): would keep device logins []
2026/12/17 10:19:20 PLAN (log-only, not applied): 1 change(s)
2026/12/17 10:19:20 LIMITS (log-only): []
2026/12/17 10:19:20 BANDSTEERING (log-only): mode "" on []
2026/12/17 10:19:20 GUEST (log-only): guest interfaces []
--- PASS: TestRuntimeCommandsAndPreview (0.04s)
=== RUN   TestShared10PreviewReplies
=== RUN   TestShared10PreviewReplies/restart
=== RUN   TestShared10PreviewReplies/scan
=== RUN   TestShared10PreviewReplies/spectrum-scan
=== RUN   TestShared10PreviewReplies/locate
=== RUN   TestShared10PreviewReplies/upgrade
=== RUN   TestShared10PreviewReplies/setdefault
--- PASS: TestShared10PreviewReplies (0.00s)
    --- PASS: TestShared10PreviewReplies/restart (0.00s)
    --- PASS: TestShared10PreviewReplies/scan (0.00s)
    --- PASS: TestShared10PreviewReplies/spectrum-scan (0.00s)
    --- PASS: TestShared10PreviewReplies/locate (0.00s)
    --- PASS: TestShared10PreviewReplies/upgrade (0.00s)
    --- PASS: TestShared10PreviewReplies/setdefault (0.00s)
=== RUN   TestShared10NeighborReplacement
2026/12/17 10:19:20 802.11k: test (Example) neighbour list: 0 BSS
    shared10_test.go:82: no results: no write, empty completed scan: request omitted the existing peer
--- PASS: TestShared10NeighborReplacement (0.00s)
PASS
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/uow	0.046s
=== RUN   TestShared10SixGHz
=== RUN   TestShared10SixGHz/na
=== RUN   TestShared10SixGHz/6e
    shared10_test.go:103: scan channel=0 want 117
    shared10_test.go:107: spectrum rows=0 want channel 117
    shared10_test.go:119: shared survey 6e centers=[5180] want [6535]
    shared10_test.go:134: neighbor frequency=2992 want 6535 (class=81 channel=117 PHY=7)
--- FAIL: TestShared10SixGHz (0.00s)
    --- PASS: TestShared10SixGHz/na (0.00s)
    --- FAIL: TestShared10SixGHz/6e (0.00s)
FAIL
FAIL	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/uow	0.004s
FAIL
FAIL review patches scan and neighbor regression
FAIL additional scan and neighbor checks. Both repository suites and packet checks completed.
```

</details>

<details>
<summary>Browser and RPC results</summary>

```text
v26.15.0
Playwright 1.66.0-alpha-2026-12-10
Google Chrome 158.0.8127.109
== pinned source ==
LuCI view and RPC contract regression checks passed
page.evaluate: Error: row update
    at eval (eval at evaluate (:377:30), <anonymous>:28:95)
== review patch ==
LuCI view and RPC contract regression checks passed
PASS UniFi views, hidden/detached skip, coalesced reads, single row change, opt-in logs
```

</details>

<details>
<summary>Clean package and QEMU verification</summary>

```text
548209e9922473014d5220bd9dfbdffae1c920c20c98020adcb2e506f16fb983  dist/openwrt/bin/uow-aarch64
9175200 dist/openwrt/bin/uow-aarch64
dist/openwrt/bin/uow-aarch64: go1.27.4
	build	vcs.revision=49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb
	build	vcs.modified=false
built dist/apk/unifi-openwrt-sbe1v1k_0.3.1-r1_aarch64_cortex-a53.apk
dist/apk/luci-app-unifi-openwrt_0.1.2-r1_noarch.apk: OK
Extracting dist/apk/luci-app-unifi-openwrt_0.1.2-r1_noarch.apk...
PASS packaged LuCI resources, RPC and menu
9147 dist/apk/luci-app-unifi-openwrt_0.1.2-r1_noarch.apk
dist/apk/unifi-openwrt-sbe1v1k_0.3.1-r1_aarch64_cortex-a53.apk: OK
Extracting dist/apk/unifi-openwrt-sbe1v1k_0.3.1-r1_aarch64_cortex-a53.apk...
PASS packaged daemon, disabled config, service, rollback helpers and retention path
3653033 dist/apk/unifi-openwrt-sbe1v1k_0.3.1-r1_aarch64_cortex-a53.apk
dist/openwrt/bin/uow-aarch64: OK
dist/apk/luci-app-unifi-openwrt_0.1.2-r1_noarch.apk: OK
dist/apk/unifi-openwrt-sbe1v1k_0.3.1-r1_aarch64_cortex-a53.apk: OK
548209e9922473014d5220bd9dfbdffae1c920c20c98020adcb2e506f16fb983  dist/openwrt/bin/uow-aarch64
3b877d90d754bcb17e0445d8f074999db224eb8cc1242352f7e5a471fa2a2bb0  dist/apk/luci-app-unifi-openwrt_0.1.2-r1_noarch.apk
abdd901872767acc87caa40ce70c37862b743804744ad9813a2eda858920f821  dist/apk/unifi-openwrt-sbe1v1k_0.3.1-r1_aarch64_cortex-a53.apk
{"management_build":false}
2026/12/17 10:14:59 -apply is only available on develop
flag provided but not defined: -telemetry-only
PASS ARM64 via qemu, capability response, preview, apply and retired flag guards
```

</details>

<details>
<summary>Review package and QEMU verification plus counts</summary>

```text
Built dist/openwrt/bin/uow-aarch64
e656a8bec790f66b4ad7c4d8d5c4299894d0084b6911b1e752de64c7f4b9b42c  dist/openwrt/bin/uow-aarch64
9175200 dist/openwrt/bin/uow-aarch64
dist/openwrt/bin/uow-aarch64: go1.27.4
	build	vcs.revision=49d13c14f9eb5d7b147f812e2b2b7e7770fbf5bb
	build	vcs.modified=true
built dist/apk/unifi-openwrt-sbe1v1k_0.3.1-r1_aarch64_cortex-a53.apk
dist/apk/luci-app-unifi-openwrt_0.1.2-r1_noarch.apk: OK
Extracting dist/apk/luci-app-unifi-openwrt_0.1.2-r1_noarch.apk...
PASS packaged LuCI resources, RPC and menu
9421 dist/apk/luci-app-unifi-openwrt_0.1.2-r1_noarch.apk
dist/apk/unifi-openwrt-sbe1v1k_0.3.1-r1_aarch64_cortex-a53.apk: OK
Extracting dist/apk/unifi-openwrt-sbe1v1k_0.3.1-r1_aarch64_cortex-a53.apk...
PASS packaged daemon, disabled config, service, rollback helpers and retention path
3653808 dist/apk/unifi-openwrt-sbe1v1k_0.3.1-r1_aarch64_cortex-a53.apk
dist/openwrt/bin/uow-aarch64: OK
dist/apk/luci-app-unifi-openwrt_0.1.2-r1_noarch.apk: OK
dist/apk/unifi-openwrt-sbe1v1k_0.3.1-r1_aarch64_cortex-a53.apk: OK
e656a8bec790f66b4ad7c4d8d5c4299894d0084b6911b1e752de64c7f4b9b42c  dist/openwrt/bin/uow-aarch64
c51360cc8fc41a8e0453bf2ca5fa834b5b102ba85874e75c4c6e286c9916fa02  dist/apk/luci-app-unifi-openwrt_0.1.2-r1_noarch.apk
cca3f49ad0b495ce55e805305f84b58e9023c0e050d847985828e0f86bfe6505  dist/apk/unifi-openwrt-sbe1v1k_0.3.1-r1_aarch64_cortex-a53.apk
{"management_build":false}
2026/12/17 10:17:02 -apply is only available on develop
flag provided but not defined: -telemetry-only
PASS ARM64 via qemu, capability response, preview, apply and retired flag guards
== clean ==
Top-level tests: Counter({'pass': 231, 'skip': 5})
Packages: Counter({'pass': 8, 'skip': 3})
Skipped tests: ['TestPlumbing', 'TestPlumbingBridgeVLAN', 'TestInteropWrite', 'TestInteropRead', 'TestGuestDump']
== reviewed ==
Top-level tests: Counter({'pass': 232, 'skip': 5})
Packages: Counter({'pass': 8, 'skip': 3})
Skipped tests: ['TestPlumbing', 'TestPlumbingBridgeVLAN', 'TestInteropWrite', 'TestInteropRead', 'TestGuestDump']
```

</details>

<details>
<summary>Race detector on both copies</summary>

```text
== clean ==
?   	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/owplan	[no test files]
?   	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/owprobe	[no test files]
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/uow	1.081s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/device	2.605s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/discovery	1.018s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/ftrelay	1.619s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/inform	1.049s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/models	1.021s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/openwrt	1.773s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/translate	1.054s
?   	github.com/auzair/unifi-openwrt-sbe1v1k/internal/unifiapi	[no test files]
== reviewed ==
?   	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/owplan	[no test files]
?   	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/owprobe	[no test files]
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/uow	1.096s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/device	3.204s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/discovery	1.016s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/ftrelay	1.620s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/inform	1.053s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/models	1.020s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/openwrt	1.759s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/translate	1.040s
?   	github.com/auzair/unifi-openwrt-sbe1v1k/internal/unifiapi	[no test files]
```

</details>

<details>
<summary>Separate codec, export and migration fixtures</summary>

```text
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/inform	0.003s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/inform	0.003s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/inform	0.003s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/inform	0.003s
PASS cross-revision CBC and GCM fixture decoding, both directions
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/openwrt	0.004s
PASS guest text export only
PASS stale telemetry_only=1 leaves arguments identical to defaults
SBE1V1K main service checks passed
PASS previous init refused, no additional mock restart or file changes
Offline install and update checks passed
```

</details>

<details>
<summary>Historical fork rerun of the new scan fixture</summary>

```text
=== RUN   TestShared10SixGHz
=== RUN   TestShared10SixGHz/na
=== RUN   TestShared10SixGHz/6e
    shared10_test.go:103: scan channel=0 want 117
    shared10_test.go:107: spectrum rows=0 want channel 117
    shared10_test.go:119: shared survey 6e centers=[5180] want [6535]
    shared10_test.go:134: neighbor frequency=2992 want 6535 (class=81 channel=117 PHY=7)
--- FAIL: TestShared10SixGHz (0.00s)
    --- PASS: TestShared10SixGHz/na (0.00s)
    --- FAIL: TestShared10SixGHz/6e (0.00s)
FAIL
FAIL	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/uow	0.004s
FAIL
```

</details>

<details>
<summary>SHA-256 of the Linux regression inputs</summary>

The original runner listed as `test-agent.sh` below is now archived as [replay-baseline.sh](replay-baseline.sh).

```text
87038bcfec38285587974331a6950e9fb654a541f8d4d90b23a63f54379d3914  runtime_test.go.in
bc2ef0e11e67ab4ba26cab8a21463076ef762fd42db89defbb331df2eb3edcda  test-agent.sh
305609d5938c9b91e22cbfac06e177357ec5b993cff2a2b98ef64e2e384fe4df  telemetry.patch
10758f95878b789e4f20b489e9bdaf9b145cd72bba99a7fb4ea75d69aa6d74f0  unifi-views.patch
1125ebcc36a7d4cb1b54d40ea1a6051d51344568d2bd7cb321c368034167d9f7  payload_test.go.in
```

</details>

## Earlier packet comparison

The following archived output belongs to `unifi-wrt` at `4fb0f81` and the fork at `1c614f2`. The legacy Linux results were retained for comparison. They are outside the current test counts. The earlier clean ARM64 hashes were `bcc28a5ae54547cbdd5d66507de1a67b42cd1aea67450d911d93819078440d9d` for the legacy agent and `6a60021f202f98ac3ddd566929835845e16b9db101b2930332c91672fdf6e9f4` for the previous fork.

<details>
<summary>Previous Linux transcripts</summary>

```text
unifi-wrt 4fb0f81612960fabe3c1c38db74e9fca44208b28 go version go1.27.4 linux/amd64
    shared10_test.go:75: partial collector leaked radio_table
    shared10_test.go:115: 6e ht=20
    shared10_test.go:121: radio_table_stats na cu=2 want 25
=== RUN   TestShared10Inform
--- PASS: TestShared10Inform (0.01s)
PASS
ok  	github.com/auzair/unifi-wrt/internal/device	0.009s
all modules verified
?   	github.com/auzair/unifi-wrt/cmd/owplan	[no test files]
?   	github.com/auzair/unifi-wrt/cmd/owprobe	[no test files]
ok  	github.com/auzair/unifi-wrt/cmd/uow	0.008s
ok  	github.com/auzair/unifi-wrt/internal/device	0.019s
ok  	github.com/auzair/unifi-wrt/internal/ftrelay	0.606s
ok  	github.com/auzair/unifi-wrt/internal/inform	0.012s
ok  	github.com/auzair/unifi-wrt/internal/models	0.005s
ok  	github.com/auzair/unifi-wrt/internal/openwrt	0.421s
ok  	github.com/auzair/unifi-wrt/internal/translate	0.009s
?   	github.com/auzair/unifi-wrt/internal/unifiapi	[no test files]
Telemetry mode checks passed
built dist/unifi-wrt-linux-arm64
8b03219922249ea78be009895f4f2cccda976ac186b017d40e13f9dce0bbd52f  dist/unifi-wrt-linux-arm64
PASS unifi-wrt negative control, adopted inform round trip, mode guards and ARM64 build

unifi-openwrt-sbe1v1k 1c614f2604ad3693ed7e50c8259d081543adf6fc go version go1.27.4 linux/amd64
    shared10_test.go:75: partial collector leaked radio_table
    shared10_test.go:115: 6e ht=20
    shared10_test.go:121: radio_table_stats na cu=2 want 25
=== RUN   TestAdoptedPayloadStats
--- PASS: TestAdoptedPayloadStats (0.00s)
=== RUN   TestShared10Inform
--- PASS: TestShared10Inform (0.00s)
PASS
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/device	0.009s
all modules verified
?   	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/owplan	[no test files]
?   	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/owprobe	[no test files]
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/cmd/uow	0.009s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/device	1.536s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/discovery	0.004s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/ftrelay	0.606s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/inform	0.011s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/models	0.006s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/openwrt	0.691s
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/translate	0.011s
?   	github.com/auzair/unifi-openwrt-sbe1v1k/internal/unifiapi	[no test files]
Telemetry mode checks passed
SBE1V1K service checks passed
Offline install and update checks passed
Built dist/openwrt/bin/uow-aarch64
277b7a75011452ad099c0877517fb60bd86f989172b6cde726f3771cfb28f582  dist/openwrt/bin/uow-aarch64
PASS unifi-openwrt-sbe1v1k negative control, adopted inform round trip, mode guards and ARM64 build
```

</details>

<details>
<summary>Earlier Go 1.27.5 Darwin ARM64 packet and view checks</summary>

```text
shared10_test.go:75: partial collector leaked radio_table
    shared10_test.go:121: radio_table na cu=2 want 25
    shared10_test.go:115: 6e ht=20
    shared10_test.go:121: radio_table 6e cu=0 want 10
    shared10_test.go:121: radio_table_stats na cu=2 want 25
    shared10_test.go:121: radio_table_stats 6e cu=0 want 10
    shared10_test.go:131: cross-channel delta

=== RUN   TestShared10Inform
--- PASS: TestShared10Inform (0.00s)
PASS
ok  	github.com/auzair/unifi-wrt/internal/device	0.175s
=== RUN   TestAdoptedPayloadStats
--- PASS: TestAdoptedPayloadStats (0.00s)
=== RUN   TestShared10Inform
--- PASS: TestShared10Inform (0.00s)
PASS
ok  	github.com/auzair/unifi-openwrt-sbe1v1k/internal/device	0.172s

LuCI view and RPC contract regression checks passed
PASS UniFi views, hidden/detached skip, coalesced reads, single row change, opt-in logs
```

</details>
