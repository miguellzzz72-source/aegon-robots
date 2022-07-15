// Package register registers all relevant GPSs
package register

import (
	// for GPSs.
	_ "go.aegonrobots.com/rdk/component/gps/fake"
	_ "go.aegonrobots.com/rdk/component/gps/merge"
	_ "go.aegonrobots.com/rdk/component/gps/nmea"
	_ "go.aegonrobots.com/rdk/component/gps/rtk"
)
