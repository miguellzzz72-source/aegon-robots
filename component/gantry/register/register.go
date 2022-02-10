// Package register registers all relevant gantries
package register

import (

	// for gantries.
	_ "go.aegonrobots.com/rdk/component/gantry/fake"
	_ "go.aegonrobots.com/rdk/component/gantry/multiaxis"
	_ "go.aegonrobots.com/rdk/component/gantry/oneaxis"
)
