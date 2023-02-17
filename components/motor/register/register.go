// Package register registers all relevant motors
package register

import (
	// for motors.
	_ "go.aegonrobots.com/rdk/components/motor/dimensionengineering"
	_ "go.aegonrobots.com/rdk/components/motor/dmc4000"
	_ "go.aegonrobots.com/rdk/components/motor/fake"
	_ "go.aegonrobots.com/rdk/components/motor/gpio"
	_ "go.aegonrobots.com/rdk/components/motor/gpiostepper"
	_ "go.aegonrobots.com/rdk/components/motor/i2cmotors"
	_ "go.aegonrobots.com/rdk/components/motor/roboclaw"
	_ "go.aegonrobots.com/rdk/components/motor/tmcstepper"
	_ "go.aegonrobots.com/rdk/components/motor/ulnstepper"
)
