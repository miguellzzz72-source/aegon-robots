//go:build !no_cgo

package register

import (
	// blank import registration pattern.
	_ "go.aegonrobots.com/rdk/components/arm/register"
	_ "go.aegonrobots.com/rdk/components/audioinput/register"
	_ "go.aegonrobots.com/rdk/components/base/register"
	_ "go.aegonrobots.com/rdk/components/camera/register"
	_ "go.aegonrobots.com/rdk/components/gripper/register"
)
