//go:build !windows

package main

import "os"

// prepareConsole reports whether stdout is a terminal. macOS and Linux already
// accept ANSI and UTF-8, so no console mode change is required.
func prepareConsole() bool {
	info, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
