// Package register registers all relevant inputs
package register

import (
	// for inputs.
	_ "go.aegonrobots.com/rdk/components/input/fake"
	_ "go.aegonrobots.com/rdk/components/input/gamepad"
	_ "go.aegonrobots.com/rdk/components/input/gpio"
	_ "go.aegonrobots.com/rdk/components/input/mux"
	_ "go.aegonrobots.com/rdk/components/input/webgamepad"
)
