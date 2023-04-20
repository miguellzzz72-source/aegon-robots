// Package register registers all relevant MovementSensors
package register

import (
	// Load all encoders.
	_ "go.aegonrobots.com/rdk/components/encoder/ams"
	_ "go.aegonrobots.com/rdk/components/encoder/incremental"
	_ "go.aegonrobots.com/rdk/components/encoder/single"
)
