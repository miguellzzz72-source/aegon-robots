// Package register registers all services
package register

import (
	// register services.
	_ "go.aegonrobots.com/rdk/services/armremotecontrol/register"
	_ "go.aegonrobots.com/rdk/services/baseremotecontrol/register"
	_ "go.aegonrobots.com/rdk/services/datamanager/register"
	_ "go.aegonrobots.com/rdk/services/motion/register"
	_ "go.aegonrobots.com/rdk/services/navigation/register"
	_ "go.aegonrobots.com/rdk/services/sensors/register"
	_ "go.aegonrobots.com/rdk/services/shell/register"
	_ "go.aegonrobots.com/rdk/services/slam/register"
	_ "go.aegonrobots.com/rdk/services/vision/register"
)
