//go:build (darwin || arm || android) && !no_cgo

package server

import (
	"go.aegonrobots.com/rdk/gostream"
	"go.aegonrobots.com/rdk/gostream/codec/opus"
	"go.aegonrobots.com/rdk/gostream/codec/x264"
)

func makeStreamConfig() gostream.StreamConfig {
	var streamConfig gostream.StreamConfig
	streamConfig.AudioEncoderFactory = opus.NewEncoderFactory()
	streamConfig.VideoEncoderFactory = x264.NewEncoderFactory()
	return streamConfig
}
