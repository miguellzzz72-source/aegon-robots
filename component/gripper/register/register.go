// Package register registers all relevant grippers and also subtype specific functions
package register

import (
	"context"

	"github.com/edaniels/golog"
	"go.aegonrobots.com/utils/rpc"

	"go.aegonrobots.com/rdk/component/gripper"

	// for grippers.
	_ "go.aegonrobots.com/rdk/component/gripper/fake"
	_ "go.aegonrobots.com/rdk/component/gripper/robotiq"
	_ "go.aegonrobots.com/rdk/component/gripper/softrobotics"
	_ "go.aegonrobots.com/rdk/component/gripper/vgripper/v1"
	_ "go.aegonrobots.com/rdk/component/gripper/vgripper/v2"
	_ "go.aegonrobots.com/rdk/component/gripper/vx300s"
	_ "go.aegonrobots.com/rdk/component/gripper/wx250s"
	_ "go.aegonrobots.com/rdk/component/gripper/yahboom"
	componentpb "go.aegonrobots.com/rdk/proto/api/component/v1"
	"go.aegonrobots.com/rdk/registry"
	"go.aegonrobots.com/rdk/subtype"
)

func init() {
	registry.RegisterResourceSubtype(gripper.Subtype, registry.ResourceSubtype{
		Reconfigurable: gripper.WrapWithReconfigurable,
		RegisterRPCService: func(ctx context.Context, rpcServer rpc.Server, subtypeSvc subtype.Service) error {
			return rpcServer.RegisterServiceServer(
				ctx,
				&componentpb.GripperService_ServiceDesc,
				gripper.NewServer(subtypeSvc),
				componentpb.RegisterGripperServiceHandlerFromEndpoint,
			)
		},
		RPCClient: func(ctx context.Context, conn rpc.ClientConn, name string, logger golog.Logger) interface{} {
			return gripper.NewClientFromConn(ctx, conn, name, logger)
		},
	})
}
