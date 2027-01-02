//go:build !darwin && !android

package main

import (
	"os"
	"strings"
)

func newPlatformBTDriver(cb BTCallbacks) BTDriver {
	waiting := !isDemoModeEnabled() || strings.EqualFold(strings.TrimSpace(os.Getenv("BOSE_DEMO")), "waiting")
	return *newDemoBTDriver(cb, waiting)
}
