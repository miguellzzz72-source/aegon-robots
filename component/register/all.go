// Package register registers all components
package register

import (
	// register components.
	_ "go.aegonrobots.com/rdk/component/arm/register"
	_ "go.aegonrobots.com/rdk/component/audioinput/register"
	_ "go.aegonrobots.com/rdk/component/base/register"
	_ "go.aegonrobots.com/rdk/component/board/register"
	_ "go.aegonrobots.com/rdk/component/camera/register"
	_ "go.aegonrobots.com/rdk/component/gantry/register"
	_ "go.aegonrobots.com/rdk/component/generic/register"
	_ "go.aegonrobots.com/rdk/component/gripper/register"
	_ "go.aegonrobots.com/rdk/component/input/register"
	_ "go.aegonrobots.com/rdk/component/motor/register"
	_ "go.aegonrobots.com/rdk/component/movementsensor/register"
	// register subtypes without implementations directly.
	_ "go.aegonrobots.com/rdk/component/posetracker"
	_ "go.aegonrobots.com/rdk/component/sensor/register"
	_ "go.aegonrobots.com/rdk/component/servo/register"
)
