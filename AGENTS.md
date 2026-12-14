# Instructions for coding agents

You are helping someone contribute to unifi-openwrt, a daemon that lets a
UniFi controller manage an OpenWrt access point. The rules for people are in
[CONTRIBUTING.md](CONTRIBUTING.md). Read it first. This file adds what an
agent tends to get wrong.

## Before you propose a commit

- Run `gofmt -l .`, `go vet ./...` and `go test ./...`. All three must be clean.
- Keep the change to the one topic you were asked for. No drive-by refactors,
  no reformatting of lines you did not change, no new dependencies.
- Rebase on `main`. Do not merge `main` into the branch.
- Do not change the version number. Releases are made by the maintainer.

## Text you write

- Commit message: `area: What changed` (areas: `openwrt`, `translate`, `uow`,
  `inform`, `packaging`, `README`, `docs`), then a short body that says what
  was wrong and what the change does.
- Pull request: Follow "How to write it up" in CONTRIBUTING.md and fill in the
  template. No summary of the diff file by file.
- State only what was run. If your user tested it on a device, ask which
  device, OpenWrt version and controller version, and write that down. If
  nothing ran on real hardware, say so in those words.
- A new row in the README's "Tested devices" table needs all six cells. Ask
  your user for the ones you do not know. Do not guess a version.

## Never

- Never put real MAC or IP addresses, SSIDs, passphrases, keys or host names
  into code, tests, logs or dumps. Use `02:00:00:00:00:xx` and `192.0.2.x`.
- Never weaken a safety check to make a test pass: The rollback timer, the
  health check after an apply, and the refusal of firmware upgrades are there
  to keep an AP reachable.
- Never write to a UniFi controller from a test or a tool. The daemon talks
  to it as a device only.

## Fork development and device acceptance

- Maintain feature status in [What works](README.md#what-works) and device evidence in [Tested devices](README.md#tested-devices). Follow the [hardware test guide](docs/hardware-testing.md) and the reporting instructions in CONTRIBUTING.md. Mark branch-only features and keep earlier device results tied to the build that was exercised.
- Keep hardware-switch VLAN indices, physical jack labels and UniFi port indices distinct. Check native PVID and tagged membership, especially on the management uplink. Do not rely on Linux bridge counters to see traffic switched entirely in hardware.
- Test Mesh Parent and Mesh Connect independently. Keep the parent wired and check association, management DHCP, native-LAN client traffic and controller topology. Require separate evidence for tagged VLANs.
- On small devices, distinguish available system memory from daemon RSS. Background scan, provisioning and APK installation have independent guards. Check behavior after a failed upgrade preflight and preserve rollback and protected configuration backups.
- Build the daemon for the target architecture and LuCI as a separate noarch package. Run the LuCI regression tests, verify the APKs, and check the archive checksums and install script together. Cite only the tests that ran and record environment-blocked tests.
- Before opening upstream PRs, compare existing issues and changes, especially per-port VLAN support. Keep the fork release branch and upstream topic branches separate.
