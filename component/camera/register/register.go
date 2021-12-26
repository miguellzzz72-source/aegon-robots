// Package register registers all relevant cameras and also subtype specific functions
package register

import (
	"context"

	"github.com/edaniels/golog"
	"go.aegonrobots.com/utils/rpc"

	"go.aegonrobots.com/rdk/component/camera"

	// for camera.
	_ "go.aegonrobots.com/rdk/component/camera/fake"

	// for camera.
	_ "go.aegonrobots.com/rdk/component/camera/gopro"

	// for camera.
	_ "go.aegonrobots.com/rdk/component/camera/imagesource"

	// for camera.
	_ "go.aegonrobots.com/rdk/component/camera/velodyne"
	pb "go.aegonrobots.com/rdk/proto/api/component/v1"
	"go.aegonrobots.com/rdk/registry"
	"go.aegonrobots.com/rdk/subtype"
)

func init() {
	registry.RegisterResourceSubtype(camera.Subtype, registry.ResourceSubtype{
		Reconfigurable: camera.WrapWithReconfigurable,
		RegisterRPCService: func(ctx context.Context, rpcServer rpc.Server, subtypeSvc subtype.Service) error {
			return rpcServer.RegisterServiceServer(
				ctx,
				&pb.CameraService_ServiceDesc,
				camera.NewServer(subtypeSvc),
				pb.RegisterCameraServiceHandlerFromEndpoint,
			)
		},
		RPCClient: func(conn rpc.ClientConn, name string, logger golog.Logger) interface{} {
			return camera.NewClientFromConn(conn, name, logger)
		},
	})
}
