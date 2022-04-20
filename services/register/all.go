// Package register registers all services
package register

import (

	// register services.
	_ "go.aegonrobots.com/rdk/services/baseremotecontrol"
	_ "go.aegonrobots.com/rdk/services/datamanager"
	_ "go.aegonrobots.com/rdk/services/framesystem"
	_ "go.aegonrobots.com/rdk/services/metadata"
	_ "go.aegonrobots.com/rdk/services/motion"
	_ "go.aegonrobots.com/rdk/services/navigation"
	_ "go.aegonrobots.com/rdk/services/objectdetection"
	_ "go.aegonrobots.com/rdk/services/objectsegmentation"
	_ "go.aegonrobots.com/rdk/services/sensors"
	_ "go.aegonrobots.com/rdk/services/web"
)
