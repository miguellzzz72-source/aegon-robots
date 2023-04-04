// Package register registers all relevant Boards and also subtype specific functions
package register

import (
	// for boards.
	_ "go.aegonrobots.com/rdk/components/board/arduino"
	_ "go.aegonrobots.com/rdk/components/board/beaglebone"
	_ "go.aegonrobots.com/rdk/components/board/fake"
	_ "go.aegonrobots.com/rdk/components/board/hat/pca9685"
	_ "go.aegonrobots.com/rdk/components/board/jetson"
	_ "go.aegonrobots.com/rdk/components/board/nanopi"
	_ "go.aegonrobots.com/rdk/components/board/numato"
	_ "go.aegonrobots.com/rdk/components/board/pi"
	_ "go.aegonrobots.com/rdk/components/board/ti"
)
