> Imported reference from mucnet/unifi-openwrt at 441bd106. Hardware results and branch/release names below belong to that fork. See [our integration record](fork-integration.md) for this project.

# Checking Client Activity and neighbours on a running AP

Run `INTERVAL=300 sh tools/check-link.sh switch switch0 1` for a five-minute
sample on a legacy switch (replace both identifiers with the actual uplink).
Use `netdev DEVICE` on a device with a dedicated Ethernet uplink. The script
runs on demand and writes no history. It reads LLDP and the hostapd neighbour
lists without starting a wireless scan.

Compare the two UTC timestamps with the controller interval. Ethernet port
bytes are cumulative hardware counters. The difference gives the volume
through that port during the sample. Station counters are for the current
association, from the AP's perspective. A disconnect or roam can change the
set of stations between samples. Wired local switching and traffic that
stays on the AP may bypass the uplink. Keep each measurement separate
when comparing volumes.
