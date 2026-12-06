package main

import (
	"fmt"
	"os"

	"sparkd/unit"
)

// desktopCandidates are the standard locations sparkd probes for the
// gone-desktop binary when no unit file has been installed yet.
var desktopCandidates = []string{
	"/bin/gone-desktop",
	"/usr/bin/gone-desktop",
	"/usr/local/bin/gone-desktop",
	"/sbin/gone-desktop",
}

// ensureDesktop makes the graphical session part of the boot sequence. If an
// explicit unit already exists in /etc/sparkd it is respected as-is;
// otherwise a unit is synthesized for whichever binary is present.
func ensureDesktop(svcs []unit.Service) []unit.Service {
	for _, svc := range svcs {
		if svc.Name == "gone-desktop" {
			return svcs
		}
	}
	for _, path := range desktopCandidates {
		info, err := os.Stat(path)
		if err != nil || info.IsDir() || info.Mode()&0o111 == 0 {
			continue
		}
		fmt.Printf("sparkd: auto-loading gone-desktop from %s\n", path)
		return append(svcs, unit.Service{
			Name:    "gone-desktop",
			Cmd:     path,
			Enable:  true,
			Restart: true,
		})
	}
	return svcs
}
