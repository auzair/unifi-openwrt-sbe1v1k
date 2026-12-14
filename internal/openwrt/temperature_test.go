// SPDX-License-Identifier: GPL-2.0-or-later

package openwrt

import (
	"strings"
	"testing"
)

func TestTemperatures(t *testing.T) {
	got := parseTemperatures("hwmon/hwmon0/temp1_input\tath10k_hwmon\t\t29000\nthermal/thermal_zone0\tcpu\t\t42000\nhwmon/hwmon1/temp2_input\tsensor\tambient\t-1500\ninvalid\tchip\t\tbad\n")
	if len(got) != 3 || got[0].Celsius != 29 || got[1].Celsius != 42 || got[2].Celsius != -1.5 || got[2].Label != "ambient" {
		t.Fatalf("temperatures = %+v", got)
	}
	if !strings.Contains(temperatureReport(got), "29.0 C") {
		t.Fatal("doctor report did not convert units")
	}
	if len(parseTemperatures("")) != 0 {
		t.Fatal("invented a sensor")
	}
}
