// Package register registers all relevant Boards and also API specific functions
package register

import (
	// for boards.
	_ "go.aegonrobots.com/rdk/components/board/beaglebone"
	_ "go.aegonrobots.com/rdk/components/board/customlinux"
	_ "go.aegonrobots.com/rdk/components/board/esp32"
	_ "go.aegonrobots.com/rdk/components/board/fake"
	_ "go.aegonrobots.com/rdk/components/board/hat/pca9685"
	_ "go.aegonrobots.com/rdk/components/board/jetson"
	_ "go.aegonrobots.com/rdk/components/board/numato"
	_ "go.aegonrobots.com/rdk/components/board/odroid"
	_ "go.aegonrobots.com/rdk/components/board/orangepi"
	_ "go.aegonrobots.com/rdk/components/board/pi5"
	_ "go.aegonrobots.com/rdk/components/board/ti"
	_ "go.aegonrobots.com/rdk/components/board/upboard"
)
