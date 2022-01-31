// Package register registers all relevant ForceMatrix sensors
package register

import (

	// for ForceMatrix sensors.
	_ "go.aegonrobots.com/rdk/component/forcematrix/fake"
	_ "go.aegonrobots.com/rdk/component/forcematrix/vforcematrixtraditional"
	_ "go.aegonrobots.com/rdk/component/forcematrix/vforcematrixwithmux"
)
