//go:build cgo && !android

package server

import (
	"go.aegonrobots.com/rdk/gostream"
	"go.aegonrobots.com/rdk/gostream/codec/h264"
	"go.aegonrobots.com/rdk/gostream/codec/opus"
	"go.aegonrobots.com/rdk/gostream/codec/x264"
	"go.aegonrobots.com/rdk/gostream/ffmpeg/avcodec"
)

func makeStreamConfig() gostream.StreamConfig {
	var streamConfig gostream.StreamConfig
	if avcodec.EncoderIsAvailable(h264.V4l2m2m) {
		streamConfig.VideoEncoderFactory = h264.NewEncoderFactory()
	} else {
		streamConfig.VideoEncoderFactory = x264.NewEncoderFactory()
	}
	streamConfig.AudioEncoderFactory = opus.NewEncoderFactory()
	return streamConfig
}
