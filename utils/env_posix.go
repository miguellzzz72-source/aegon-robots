//go:build !windows

package utils

import (
	"os"
	"slices"
)

// AegonTCPSockets returns true if an env is set or if the platform requires it.
func AegonTCPSockets() bool {
	return slices.Contains(EnvTrueValues, os.Getenv("AEGN_TCP_SOCKETS"))
}
