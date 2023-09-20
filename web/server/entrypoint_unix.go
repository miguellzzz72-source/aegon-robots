//go:build (linux || darwin) && !no_cgo

package server

import (
	"github.com/aegonrobotics/gostream"
	"github.com/aegonrobotics/gostream/codec/opus"
	"github.com/aegonrobotics/gostream/codec/x264"
)

func makeStreamConfig() gostream.StreamConfig {
	var streamConfig gostream.StreamConfig
	streamConfig.AudioEncoderFactory = opus.NewEncoderFactory()
	streamConfig.VideoEncoderFactory = x264.NewEncoderFactory()
	return streamConfig
}
