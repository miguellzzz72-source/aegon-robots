// Package register registers all relevant cameras and also subtype specific functions
package register

import (
	// for cameras.
	_ "go.aegonrobots.com/rdk/component/camera/fake"
	_ "go.aegonrobots.com/rdk/component/camera/ffmpeg"
	_ "go.aegonrobots.com/rdk/component/camera/transformpipeline"
	_ "go.aegonrobots.com/rdk/component/camera/velodyne"
	_ "go.aegonrobots.com/rdk/component/camera/videosource"
)
