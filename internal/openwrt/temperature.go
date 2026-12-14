// SPDX-License-Identifier: GPL-2.0-or-later

package openwrt

import (
	"fmt"
	"strconv"
	"strings"
)

// Linux hwmon and thermal zone inputs are expressed in millidegrees Celsius.
// Retain the source ID so two chips with the same name remain distinguishable.
const temperatureScript = `
for h in /sys/class/hwmon/hwmon*; do
  [ -r "$h/name" ] || continue
  name=$(cat "$h/name")
  for f in "$h"/temp*_input; do
    [ -r "$f" ] || continue
    value=$(cat "$f" 2>/dev/null) || continue
    label=$(cat "${f%_input}_label" 2>/dev/null)
    printf '%s\t%s\t%s\t%s\n' "hwmon/${h##*/}/${f##*/}" "$name" "$label" "$value"
  done
done
for z in /sys/class/thermal/thermal_zone*; do
  [ -r "$z/temp" ] || continue
  value=$(cat "$z/temp" 2>/dev/null) || continue
  name=$(cat "$z/type" 2>/dev/null)
  printf '%s\t%s\t%s\t%s\n' "thermal/${z##*/}" "$name" "" "$value"
done
true
`

type Temperature struct {
	ID      string  `json:"id"`
	Chip    string  `json:"chip"`
	Label   string  `json:"label,omitempty"`
	Celsius float64 `json:"celsius"`
}

func parseTemperatures(raw string) []Temperature {
	out := []Temperature{}
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 4 || f[0] == "" {
			continue
		}
		n, err := strconv.ParseInt(strings.TrimSpace(f[3]), 10, 64)
		if err != nil || n < -273150 || n > 1000000 {
			continue
		}
		out = append(out, Temperature{ID: f[0], Chip: f[1], Label: f[2], Celsius: float64(n) / 1000})
	}
	return out
}

// Temperatures reads available sensors once, without changing the AP.
func (cl *Client) Temperatures() ([]Temperature, error) {
	raw, err := cl.Run(temperatureScript)
	if err != nil {
		return nil, fmt.Errorf("temperature: %w", err)
	}
	return parseTemperatures(string(raw)), nil
}
