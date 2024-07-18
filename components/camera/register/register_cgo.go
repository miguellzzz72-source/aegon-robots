//go:build !no_cgo

// Package register registers all relevant cameras and also API specific functions
package register

import (
	// for cameras.
	_ "go.aegonrobots.com/rdk/components/camera/ffmpeg"
	_ "go.aegonrobots.com/rdk/components/camera/replaypcd"
	_ "go.aegonrobots.com/rdk/components/camera/videosource"
)
