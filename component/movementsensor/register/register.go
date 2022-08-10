// Package register registers all relevant MovementSensors
package register

import (
	// Load all movementsensors.
	_ "go.aegonrobots.com/rdk/component/movementsensor/fake"
	_ "go.aegonrobots.com/rdk/component/movementsensor/imuwit"
	_ "go.aegonrobots.com/rdk/component/movementsensor/nmea"
	_ "go.aegonrobots.com/rdk/component/movementsensor/rtk"
)
