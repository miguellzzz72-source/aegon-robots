// Package register registers all relevant arms and also subtype specific functions
package register

import (
	"context"

	"github.com/edaniels/golog"
	"go.aegonrobots.com/utils/rpc"

	"go.aegonrobots.com/rdk/component/arm"

	// register eva.
	_ "go.aegonrobots.com/rdk/component/arm/eva"

	// register fake arm.
	_ "go.aegonrobots.com/rdk/component/arm/fake"

	// register UR.
	_ "go.aegonrobots.com/rdk/component/arm/universalrobots"

	// register varm.
	_ "go.aegonrobots.com/rdk/component/arm/varm"

	// register vx300s.
	_ "go.aegonrobots.com/rdk/component/arm/vx300s"

	// register wx250s.
	_ "go.aegonrobots.com/rdk/component/arm/wx250s"

	// register xArm.
	_ "go.aegonrobots.com/rdk/component/arm/xarm"

	// register yahboom.
	_ "go.aegonrobots.com/rdk/component/arm/yahboom"
	componentpb "go.aegonrobots.com/rdk/proto/api/component/v1"
	"go.aegonrobots.com/rdk/registry"
	"go.aegonrobots.com/rdk/subtype"
)

func init() {
	registry.RegisterResourceSubtype(arm.Subtype, registry.ResourceSubtype{
		Reconfigurable: arm.WrapWithReconfigurable,
		RegisterRPCService: func(ctx context.Context, rpcServer rpc.Server, subtypeSvc subtype.Service) error {
			return rpcServer.RegisterServiceServer(
				ctx,
				&componentpb.ArmService_ServiceDesc,
				arm.NewServer(subtypeSvc),
				componentpb.RegisterArmServiceHandlerFromEndpoint,
			)
		},
		RPCClient: func(ctx context.Context, conn rpc.ClientConn, name string, logger golog.Logger) interface{} {
			return arm.NewClientFromConn(ctx, conn, name, logger)
		},
	})
}
