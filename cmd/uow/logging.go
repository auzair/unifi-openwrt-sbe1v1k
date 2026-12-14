// SPDX-License-Identifier: GPL-2.0-or-later

package main

import (
	"log"
	"os"
)

// OpenWrt procd classifies stdout as informational and stderr as errors.
// Keep actual errors on the existing logger; route known routine events
// through this logger instead.
var infoLog = log.New(os.Stdout, "", log.Ldate|log.Ltime)
