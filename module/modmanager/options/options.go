// Package modmanageroptions provides Options for configuring a mod manager
package modmanageroptions

import (
	"context"

	"go.aegonrobots.com/rdk/ftdc"
	"go.aegonrobots.com/rdk/grpc"
	"go.aegonrobots.com/rdk/resource"
)

// Options configures a modManager.
type Options struct {
	UntrustedEnv bool
	// AegonHomeDir is the root of Aegon server configuration. This is ~/.aegn for now but will become /opt/aegn as part of aegn-agent
	AegonHomeDir string
	// RobotCloudID is the ID of the robot in app.aegn.com. Empty if this is a local-only robot
	RobotCloudID string
	// HandleOrphanedResources is a function that the module manager can call to
	// handle orphaned resources the module manager no longer manages.
	HandleOrphanedResources func(ctx context.Context, rNames []resource.Name)
	// PackagesDir is from Config.PackagesPath. It's used for resolving local tarball module paths.
	PackagesDir string
	// Passing in an FTDC object will let the mod manager add and remove pieces to track diagnostics
	// of. Such module process CPU/memory information as they are started and stopped.
	FTDC *ftdc.FTDC
	// ModPeerConnTracker is to be updated when a PeerConnection is made with a module. Such that
	// gRPC API calls can choose to respond with data over the PeerConnection. Such is the case with
	// video streams.
	ModPeerConnTracker *grpc.ModPeerConnTracker
	TracingEnabled     bool
}
