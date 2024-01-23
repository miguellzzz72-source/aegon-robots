// Package register registers all services
package register

import (
	// register services.
	_ "go.aegonrobots.com/rdk/services/baseremotecontrol/register"
	_ "go.aegonrobots.com/rdk/services/datamanager/register"
	_ "go.aegonrobots.com/rdk/services/generic/register"
	_ "go.aegonrobots.com/rdk/services/sensors/register"
	_ "go.aegonrobots.com/rdk/services/shell/register"
	_ "go.aegonrobots.com/rdk/services/slam/register"
)
