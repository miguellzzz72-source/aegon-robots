//go:build mmal

package mmal

import (
	"go.aegonrobots.com/rdk/gostream"
	"go.aegonrobots.com/rdk/gostream/codec"

	"go.aegonrobots.com/rdk/logging"
)

// DefaultStreamConfig configures MMAL as the encoder for a stream.
var DefaultStreamConfig gostream.StreamConfig

func init() {
	DefaultStreamConfig.VideoEncoderFactory = NewEncoderFactory()
}

// NewEncoderFactory returns an MMAL encoder factory.
func NewEncoderFactory() codec.VideoEncoderFactory {
	return &factory{}
}

type factory struct{}

func (f *factory) New(width, height, keyFrameInterval int, logger logging.Logger) (codec.VideoEncoder, error) {
	return NewEncoder(width, height, keyFrameInterval, logger)
}

func (f *factory) MIMEType() string {
	return "video/H264"
}
