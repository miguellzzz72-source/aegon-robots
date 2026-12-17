//go:build !no_cgo || android

// Package webstream provides controls for streaming from the web server.
package webstream

import (
	"context"

	"go.aegonrobots.com/rdk/gostream"
	"go.aegonrobots.com/rdk/logging"
)

// streamVideoSource starts a stream from a video source with a throttled error handler.
func streamVideoSource(
	ctx context.Context,
	source gostream.VideoSource,
	stream gostream.Stream,
	backoffOpts *BackoffTuningOptions,
	logger logging.Logger,
) error {
	return gostream.StreamVideoSourceWithErrorHandler(ctx, source, stream, backoffOpts.getErrorThrottledHandler(logger, stream.Name()), logger)
}
