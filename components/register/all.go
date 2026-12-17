// Package register registers all components
package register

import (
	// register components.
	_ "go.aegonrobots.com/rdk/components/audioin/register"
	_ "go.aegonrobots.com/rdk/components/audioout/register"
	_ "go.aegonrobots.com/rdk/components/base/register"
	_ "go.aegonrobots.com/rdk/components/board/register"
	_ "go.aegonrobots.com/rdk/components/button/register"
	_ "go.aegonrobots.com/rdk/components/camera/register"
	_ "go.aegonrobots.com/rdk/components/encoder/register"
	_ "go.aegonrobots.com/rdk/components/gantry/register"
	_ "go.aegonrobots.com/rdk/components/generic/register"
	_ "go.aegonrobots.com/rdk/components/gripper/register"
	_ "go.aegonrobots.com/rdk/components/input/register"
	_ "go.aegonrobots.com/rdk/components/motor/register"
	_ "go.aegonrobots.com/rdk/components/movementsensor/register"
	// register APIs without implementations directly.
	_ "go.aegonrobots.com/rdk/components/posetracker"
	_ "go.aegonrobots.com/rdk/components/powersensor/register"
	_ "go.aegonrobots.com/rdk/components/sensor/register"
	_ "go.aegonrobots.com/rdk/components/servo/register"
	_ "go.aegonrobots.com/rdk/components/switch/register"
)
