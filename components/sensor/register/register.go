// Package register registers all relevant Sensors
package register

import (
	// for Sensors.
	_ "go.aegonrobots.com/rdk/components/sensor/bme280"
	_ "go.aegonrobots.com/rdk/components/sensor/charge"
	_ "go.aegonrobots.com/rdk/components/sensor/ds18b20"
	_ "go.aegonrobots.com/rdk/components/sensor/fake"
	_ "go.aegonrobots.com/rdk/components/sensor/power_ina219"
	_ "go.aegonrobots.com/rdk/components/sensor/sht3xd"
	_ "go.aegonrobots.com/rdk/components/sensor/ultrasonic"
)
