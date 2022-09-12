// Package register registers all relevant MovementSensors
package register

import (
	// Load all movementsensors.
	_ "go.aegonrobots.com/rdk/components/movementsensor/fake"
	_ "go.aegonrobots.com/rdk/components/movementsensor/imuwit"
	_ "go.aegonrobots.com/rdk/components/movementsensor/nmea"
	_ "go.aegonrobots.com/rdk/components/movementsensor/rtk"
)
