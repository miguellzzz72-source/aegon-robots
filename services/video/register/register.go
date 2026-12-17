// Package register registers the video service and its implementations.
package register

import (
	// register video.
	_ "go.aegonrobots.com/rdk/services/video"
	_ "go.aegonrobots.com/rdk/services/video/fake"
)
