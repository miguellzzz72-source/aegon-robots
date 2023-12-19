//go:build cgo && !(arm || android)

package server

import (
	"go.aegonrobots.com/rdk/gostream"
	"go.aegonrobots.com/rdk/gostream/codec/opus"
	"go.aegonrobots.com/rdk/gostream/codec/x264"
)

func makeStreamConfig() gostream.StreamConfig {
	var streamConfig gostream.StreamConfig
	// TODO(RSDK-5916): support v4l2m2m codec on arm64/rpi
	streamConfig.VideoEncoderFactory = x264.NewEncoderFactory()
	streamConfig.AudioEncoderFactory = opus.NewEncoderFactory()
	return streamConfig
}
