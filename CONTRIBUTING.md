# Contributing to the SBE1V1K fork

Keep runtime commands and configuration preview available with `apply=0` on both branches. Only `develop` may accept `apply=1`. Run `sh tools/check.sh` on Linux. Include a synthetic regression test for changes to the report, port mapping or service behavior. The following general guidance comes from the upstream project.

Issues and pull requests are welcome. The project has been tested on a few
devices only, so a report from another device helps as much as code.

## Before you send code

- Run `gofmt -l .` (no output), `go vet ./...` and `go test ./...`.
- One topic per pull request, rebased on `main`, no merge commits.
- Add a test for what you fix. Most of the code is tested with text captured
  from a real AP, so a new case is usually a few lines.
- No secrets and no personal data in code, tests, logs or dumps: No real MAC
  or IP addresses, SSIDs, passphrases or keys.
- Change `docs/internals.md` when the behaviour it describes changes.

## How to write it up

Short and factual, in the commit message and in the pull request:

1. What was wrong and why it matters, in one or two sentences.
2. What changed, one fact per bullet, with the exact option, key or function.
3. How it was tested: Which device, OpenWrt version and controller version,
   and what you did. Say what you did not test.

If a change restarts the Wi-Fi or changes what an AP does after an upgrade,
say so. It goes into the release notes.

## Reporting a device

For hardware reports, include the board revision and these six details.

```md
| Device and OpenWrt link | SoC, driver and Wi-Fi generation | OpenWrt version | UniFi model code | Network version and console | Tester and results |
```

- **Adopted as** means the model you set with `-model` (UCI `model`). This fork defaults to `U7PRO`.
- **UniFi**: The Network application's version and the console it runs on,
  for example "Network 10.6.109 on a UCG Ultra".
- **Tested**: Only what you ran yourself, and what did not work.

For a new result on a known board, extend its existing [Tested devices](README.md#tested-devices) row. Include the daemon build (and LuCI build for a UI test), switch backend or Wi-Fi driver when relevant, and the observed outcome. Record missing version information as unknown. Use the [hardware test guide](docs/hardware-testing.md) to reproduce the result on a different board.

Update [What works](README.md#what-works) when a feature gains support or a test reveals a limit. Use the existing Works / Partial / Not built legend. Explain whether a partial result comes from a missing implementation, a driver limitation or a pending live test. Mark fork-only changes explicitly until merged upstream.

## Reporting a problem

Say which device, OpenWrt version, model (`-model`) and controller version,
and describe any relevant messages from `logread -e unifi-openwrt`. Remove identifying details and secrets first.

A dump of what the daemon reads from your AP helps even more, because it
becomes a test case for your device:

```sh
uow -dump /tmp/uow-dump.txt
```

MAC and IP addresses, SSIDs and the hostname are replaced by made-up ones,
and Wi-Fi passwords and every text field the daemon does not know are left
out. Read the file before you attach it.
