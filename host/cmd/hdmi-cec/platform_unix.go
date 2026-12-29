//go:build darwin || linux

package main

import (
	"strings"

	"hdmi-cec-host/internal/unixhost"
)

func platformCommand(args []string) error {
	switch strings.ToLower(args[0]) {
	case "service":
		if len(args) == 1 || (len(args) == 2 && args[1] == "--dry-run") {
			return runHost(len(args) == 2, defaultConsoleConfig(), unixhost.Run)
		}
	case "install", "uninstall":
		if len(args) == 1 {
			return unixhost.Configure(strings.EqualFold(args[0], "install"))
		}
	}
	return usage()
}
