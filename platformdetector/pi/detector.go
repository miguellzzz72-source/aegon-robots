//go:build linux && arm64

// Package pi ensures code for Raspberry Pi platforms can not be used
// on other platforms.
package pi

import (

	// Import the real pi code.
	_ "go.aegonrobots.com/rdk/component/board/pi"
)
