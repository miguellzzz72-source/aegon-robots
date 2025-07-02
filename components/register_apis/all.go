// Package registerapis is a convenience package to register the APIs for all
// built-in components.
package registerapis

import (
	// Register components.
	_ "go.aegonrobots.com/rdk/components/arm"
	_ "go.aegonrobots.com/rdk/components/audioinput"
	_ "go.aegonrobots.com/rdk/components/base"
	_ "go.aegonrobots.com/rdk/components/board"
	_ "go.aegonrobots.com/rdk/components/button"
	_ "go.aegonrobots.com/rdk/components/camera"
	_ "go.aegonrobots.com/rdk/components/encoder"
	_ "go.aegonrobots.com/rdk/components/gantry"
	_ "go.aegonrobots.com/rdk/components/generic"
	_ "go.aegonrobots.com/rdk/components/gripper"
	_ "go.aegonrobots.com/rdk/components/input"
	_ "go.aegonrobots.com/rdk/components/motor"
	_ "go.aegonrobots.com/rdk/components/movementsensor"
	_ "go.aegonrobots.com/rdk/components/posetracker"
	_ "go.aegonrobots.com/rdk/components/powersensor"
	_ "go.aegonrobots.com/rdk/components/sensor"
	_ "go.aegonrobots.com/rdk/components/servo"
	_ "go.aegonrobots.com/rdk/components/switch"
)
