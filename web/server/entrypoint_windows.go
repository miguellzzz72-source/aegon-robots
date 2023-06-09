//go:build windows

package server

import (
	"github.com/aegonrobotics/gostream"
	"github.com/aegonrobotics/gostream/codec/opus"
)

func makeStreamConfig() gostream.StreamConfig {
	var streamConfig gostream.StreamConfig
	// TODO(RSDK-1771): support video on windows
	streamConfig.AudioEncoderFactory = opus.NewEncoderFactory()
	return streamConfig
}
