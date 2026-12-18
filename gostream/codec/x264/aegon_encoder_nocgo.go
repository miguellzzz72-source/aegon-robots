//go:build no_cgo

package x264

import (
	"errors"

	ourcodec "go.aegonrobots.com/rdk/gostream/codec"
	"go.aegonrobots.com/rdk/logging"
)

// NewEncoder returns an error when x264 is unavailable in a no_cgo build.
func NewEncoder(width, height, keyFrameInterval int, logger logging.Logger) (ourcodec.VideoEncoder, error) {
	return nil, errors.New("x264 encoder unavailable in no_cgo builds")
}
