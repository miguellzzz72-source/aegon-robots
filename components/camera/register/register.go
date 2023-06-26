// Package register registers all relevant cameras and also API specific functions
package register

import (
	// for cameras.
	_ "go.aegonrobots.com/rdk/components/camera/align"
	_ "go.aegonrobots.com/rdk/components/camera/fake"
	_ "go.aegonrobots.com/rdk/components/camera/ffmpeg"
	_ "go.aegonrobots.com/rdk/components/camera/replaypcd"
	_ "go.aegonrobots.com/rdk/components/camera/rtsp"
	_ "go.aegonrobots.com/rdk/components/camera/transformpipeline"
	_ "go.aegonrobots.com/rdk/components/camera/ultrasonic"
	_ "go.aegonrobots.com/rdk/components/camera/velodyne"
	_ "go.aegonrobots.com/rdk/components/camera/videosource"
)
