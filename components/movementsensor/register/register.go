// Package register registers all relevant MovementSensors
package register

import (
	// Load all movementsensors.
	_ "go.aegonrobots.com/rdk/components/movementsensor/adxl345"
	_ "go.aegonrobots.com/rdk/components/movementsensor/dualgps"
	_ "go.aegonrobots.com/rdk/components/movementsensor/fake"
	_ "go.aegonrobots.com/rdk/components/movementsensor/gpsnmea"
	_ "go.aegonrobots.com/rdk/components/movementsensor/gpsrtkpmtk"
	_ "go.aegonrobots.com/rdk/components/movementsensor/gpsrtkserial"
	_ "go.aegonrobots.com/rdk/components/movementsensor/imuvectornav"
	_ "go.aegonrobots.com/rdk/components/movementsensor/imuwit"
	_ "go.aegonrobots.com/rdk/components/movementsensor/merged"
	_ "go.aegonrobots.com/rdk/components/movementsensor/mpu6050"
	_ "go.aegonrobots.com/rdk/components/movementsensor/replay"
	_ "go.aegonrobots.com/rdk/components/movementsensor/wheeledodometry"
)
