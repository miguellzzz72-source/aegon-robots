// Package register registers all services
package register

import (
	// register services.
	_ "go.aegonrobots.com/rdk/services/baseremotecontrol/register"
	_ "go.aegonrobots.com/rdk/services/chatmodel/register"
	_ "go.aegonrobots.com/rdk/services/datamanager/register"
	_ "go.aegonrobots.com/rdk/services/discovery/register"
	_ "go.aegonrobots.com/rdk/services/generic/register"
	_ "go.aegonrobots.com/rdk/services/shell/register"
	_ "go.aegonrobots.com/rdk/services/slam/register"
	_ "go.aegonrobots.com/rdk/services/statemachine/register"
	_ "go.aegonrobots.com/rdk/services/task/register"
	_ "go.aegonrobots.com/rdk/services/video/register"
	_ "go.aegonrobots.com/rdk/services/vision/register"
	_ "go.aegonrobots.com/rdk/services/worldstatestore/register"
)
