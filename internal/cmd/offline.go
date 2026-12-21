package cmd

import "io"

// RunOfflineCheckConfig shares the server's read-only checker and log isolation
// with the fork's offline command dispatcher.
func RunOfflineCheckConfig(configPath string, stdout, stderr io.Writer) int {
	return runCheckConfig(configPath, stdout, stderr)
}
