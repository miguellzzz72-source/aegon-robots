// Package register registers all relevant Sensors
package register

import (
	// for Sensors.
	_ "go.aegonrobots.com/rdk/component/sensor/charge"
	_ "go.aegonrobots.com/rdk/component/sensor/ds18b20"
	_ "go.aegonrobots.com/rdk/component/sensor/fake"
	_ "go.aegonrobots.com/rdk/component/sensor/ultrasonic"
)
