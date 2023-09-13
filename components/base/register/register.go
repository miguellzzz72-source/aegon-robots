// Package register registers all relevant bases
package register

import (
	// register bases.
	_ "go.aegonrobots.com/rdk/components/base/agilex"
	_ "go.aegonrobots.com/rdk/components/base/fake"
	_ "go.aegonrobots.com/rdk/components/base/sensorcontrolled"
	_ "go.aegonrobots.com/rdk/components/base/wheeled"
)
