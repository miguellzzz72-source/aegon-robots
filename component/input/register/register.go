// Package register registers all relevant inputs
package register

import (

	// for inputs.
	_ "go.aegonrobots.com/rdk/component/input/fake"
	_ "go.aegonrobots.com/rdk/component/input/gamepad"
	_ "go.aegonrobots.com/rdk/component/input/gpio"
	_ "go.aegonrobots.com/rdk/component/input/mux"
	_ "go.aegonrobots.com/rdk/component/input/webgamepad"
)
