// Package register registers all relevant IMUs
package register

import (

	// for IMUs.
	_ "go.aegonrobots.com/rdk/component/imu/fake"
	_ "go.aegonrobots.com/rdk/component/imu/vectornav"
	_ "go.aegonrobots.com/rdk/component/imu/wit"
)
