// Package register registers all relevant grippers and also subtype specific functions
package register

import (
	// for grippers.
	_ "go.aegonrobots.com/rdk/components/gripper/fake"
	_ "go.aegonrobots.com/rdk/components/gripper/robotiq"
	_ "go.aegonrobots.com/rdk/components/gripper/softrobotics"
	_ "go.aegonrobots.com/rdk/components/gripper/trossen"
	_ "go.aegonrobots.com/rdk/components/gripper/vgripper/v1"
	_ "go.aegonrobots.com/rdk/components/gripper/yahboom"
)
