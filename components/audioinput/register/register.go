//go:build !no_cgo

// Package register registers all relevant audio inputs and also API specific functions
package register

import (
	// for audio inputs.
	_ "go.aegonrobots.com/rdk/components/audioinput/fake"
	_ "go.aegonrobots.com/rdk/components/audioinput/microphone"
)
