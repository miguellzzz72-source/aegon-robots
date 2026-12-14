// Package registerapis is a convenience package to register the APIs for all
// built-in services.
package registerapis

import (
	// Register services.
	_ "go.aegonrobots.com/rdk/services/baseremotecontrol"
	_ "go.aegonrobots.com/rdk/services/chatmodel"
	_ "go.aegonrobots.com/rdk/services/datamanager"
	_ "go.aegonrobots.com/rdk/services/discovery"
	_ "go.aegonrobots.com/rdk/services/generic"
	_ "go.aegonrobots.com/rdk/services/mlmodel"
	_ "go.aegonrobots.com/rdk/services/navigation"
	_ "go.aegonrobots.com/rdk/services/shell"
	_ "go.aegonrobots.com/rdk/services/slam"
	_ "go.aegonrobots.com/rdk/services/statemachine"
	_ "go.aegonrobots.com/rdk/services/task"
	_ "go.aegonrobots.com/rdk/services/video"
	_ "go.aegonrobots.com/rdk/services/worldstatestore"
)
