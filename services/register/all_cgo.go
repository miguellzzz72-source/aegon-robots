//go:build !no_cgo

package register

import (
	// blank import registration pattern.
	_ "go.aegonrobots.com/rdk/services/motion/register"
	_ "go.aegonrobots.com/rdk/services/navigation/register"
	_ "go.aegonrobots.com/rdk/services/vision/register"
)
