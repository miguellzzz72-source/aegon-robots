// Package register registers all relevant motors
package register

import (

	// for motors.
	_ "go.aegonrobots.com/rdk/component/motor/dmc4000"
	_ "go.aegonrobots.com/rdk/component/motor/ezopmp"
	_ "go.aegonrobots.com/rdk/component/motor/fake"
	_ "go.aegonrobots.com/rdk/component/motor/gpio"
	_ "go.aegonrobots.com/rdk/component/motor/gpiostepper"
	_ "go.aegonrobots.com/rdk/component/motor/roboclaw"
	_ "go.aegonrobots.com/rdk/component/motor/tmcstepper"
)
