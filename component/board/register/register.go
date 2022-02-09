// Package register registers all relevant Boards and also subtype specific functions
package register

import (

	// for boards.
	_ "go.aegonrobots.com/rdk/component/board/arduino"
	_ "go.aegonrobots.com/rdk/component/board/fake"
	_ "go.aegonrobots.com/rdk/component/board/jetson"
	_ "go.aegonrobots.com/rdk/component/board/numato"

	// detect pi.
	_ "go.aegonrobots.com/rdk/platformdetector/pi"
)
