//go:build !windows

package utils

import (
	"fmt"
	"os"
	"slices"
)

// OnlyUseAegonTCPSockets returns true if TCP sockets should be used in lieu of Unix sockets.
func OnlyUseAegonTCPSockets() (use bool, reason string) {
	envVal := os.Getenv(AegonTCPSocketsEnvVar)
	if slices.Contains(EnvTrueValues, envVal) {
		return true, fmt.Sprintf("Env var %s=%s", AegonTCPSocketsEnvVar, envVal)
	}
	return false, ""
}
