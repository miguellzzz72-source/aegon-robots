// Package register registers all relevant Boards and also subtype specific functions
package register

import (
	// for boards.
	_ "go.aegonrobots.com/rdk/component/board/arduino"
	_ "go.aegonrobots.com/rdk/component/board/beaglebone"
	_ "go.aegonrobots.com/rdk/component/board/fake"
	_ "go.aegonrobots.com/rdk/component/board/hat/pca9685"
	_ "go.aegonrobots.com/rdk/component/board/jetson"
	_ "go.aegonrobots.com/rdk/component/board/numato"
	_ "go.aegonrobots.com/rdk/component/board/pi"
	_ "go.aegonrobots.com/rdk/component/board/ti"
)
