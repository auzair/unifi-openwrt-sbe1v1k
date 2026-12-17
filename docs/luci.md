> Imported reference from mucnet/unifi-openwrt at 441bd106. Hardware results and branch/release names below belong to that fork. See [our integration record](fork-integration.md) for this project.

# Optional LuCI package

## Shared10 changes on main

In **Services → UniFi OpenWrt → Settings → Wireless**, keep **Publish 802.11k neighbours to hostapd** off when usteer manages roaming. The default `manage_neighbors=0` still reports scans to UniFi. Periodic scans and controller requests have separate controls. An older core or init script may lack this option. Use the matching package set.

**Last AP reading** records when collection succeeded. LuCI marks a cached sample after a collection error, independently of the last successful inform. Status and opt-in log polls skip hidden or disconnected views. Status updates replace only changed rows when the layout is stable. Log filtering survives refresh. The [browser fixture](shared10/browser.cjs) uses local, simulated RPC responses.

## Package reference

The core remains usable without LuCI. The small `luci-app-unifi-openwrt`
package requires the core and LuCI base and contains native JavaScript
views, menu registration and a narrowly scoped rpcd service. This service
exposes only fixed read-only status, model catalogue, diagnostics and bounded
log methods; it rejects browser-supplied commands and paths and does not
expose raw controller configuration or adoption state.

Install the matching core package first. Then install the local noarch APK
with `apk add --allow-untrusted /tmp/luci-app-unifi-openwrt_0.1.2-r1_noarch.apk`.
Reload rpcd and sign in again if the menu does not appear. Open **Services →
UniFi OpenWrt**. Status refreshes every ten seconds while the page is visible
and shows the local Inform URL from Settings, with credentials and query
parameters omitted. The controller can override the runtime destination.
Settings controls local UCI values and obtains the model catalogue directly
from the installed core. Both builds expose scanning, LED and preview settings.
UniFi runtime commands remain active when Apply is off. Only a `develop` core
enables Apply and its provisioning options. Diagnostics runs the existing read-only doctor and
preflight and shows installed wireless packages (including wpad). Logs reads
at most 100 matching lines or 16 KiB from OpenWrt's existing log buffer and
offers text filtering and optional automatic refresh. Never enable Apply until the CLI preflight
has been reviewed and the administrator has local recovery access.

To build the standalone test APK run `sh tools/mkluci-apk.sh` with apk-tools
v3. To use the LuCI SDK, place the contents of `packaging/luci` at
`applications/luci-app-unifi-openwrt` in the LuCI feed.

Acceptance: check menu, permissions, status with daemon stopped and running,
invalid URL/mapping input, Save/Apply, persisted configuration after reboot,
and removal without affecting the core or adoption. The Archer C7 v5 user
completed a visual LuCI smoke test on OpenWrt 25.12.6 with LuCI 0.1.2-r1.
Settings changes and UniFi provisioning still need hardware verification.
