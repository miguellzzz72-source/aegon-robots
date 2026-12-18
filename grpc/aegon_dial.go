// Package grpc provides grpc utilities.
package grpc

import (
	"context"
	"strings"
	"time"

	"go.aegonrobots.com/utils/rpc"

	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/utils/contextutils"
)

// defaultDialTimeout is the default timeout for dialing a robot.
var defaultDialTimeout = 20 * time.Second

// Dial dials a gRPC server. `ctx` can be used to set a timeout/deadline for Dial. However, the signaling
// server may have other timeouts which may prevent the full timeout from being respected.
func Dial(ctx context.Context, address string, logger logging.Logger, opts ...rpc.DialOption) (rpc.ClientConn, error) {
	var webrtcOpts rpc.DialWebRTCOptions

	if signalingServerAddress, secure, ok := InferSignalingServerAddress(address); ok {
		webrtcOpts.AllowAutoDetectAuthOptions = true
		webrtcOpts.SignalingInsecure = !secure
		webrtcOpts.SignalingServerAddress = signalingServerAddress
	}

	optsCopy := make([]rpc.DialOption, len(opts)+2)
	optsCopy[0] = rpc.WithWebRTCOptions(webrtcOpts)
	optsCopy[1] = rpc.WithAllowInsecureDowngrade()
	copy(optsCopy[2:], opts)

	ctx, cancel := contextutils.ContextWithTimeoutIfNoDeadline(ctx, defaultDialTimeout)
	defer cancel()

	return rpc.Dial(ctx, address, logger, optsCopy...)
}

// InferSignalingServerAddress returns the appropriate WebRTC signaling server address
// if it can be detected. Returns the address, if the endpoint is secure, and if found.
// TODO(AEGON-235):
// remove hard coding of signaling server address and
// prefer SRV lookup instead.
func InferSignalingServerAddress(address string) (string, bool, bool) {
	switch {
	case strings.HasSuffix(address, ".aegonrobots.cloud"):
		return "app.aegonrobots.com:443", true, true
	case strings.HasSuffix(address, ".robot.aegoninternal"):
		return "app.aegoninternal:8089", true, true
	case strings.HasSuffix(address, ".aegonstg.cloud"):
		return "app.aegonrobots.dev:443", true, true
	}
	return "", false, false
}
