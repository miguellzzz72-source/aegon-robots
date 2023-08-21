// Package register registers all relevant motors
package register

import (
	// register all powersensors.
	_ "go.aegonrobots.com/rdk/components/powersensor/fake"
	_ "go.aegonrobots.com/rdk/components/powersensor/ina"
	_ "go.aegonrobots.com/rdk/components/powersensor/renogy"
)
