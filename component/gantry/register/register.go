// Package register registers all relevant gantries and also subtype specific functions
package register

import (
	"context"

	"github.com/edaniels/golog"
	"go.aegonrobots.com/utils/rpc"

	"go.aegonrobots.com/rdk/component/gantry"

	// for gantries.
	_ "go.aegonrobots.com/rdk/component/gantry/fake"
	_ "go.aegonrobots.com/rdk/component/gantry/simple"
	componentpb "go.aegonrobots.com/rdk/proto/api/component/v1"
	"go.aegonrobots.com/rdk/registry"
	"go.aegonrobots.com/rdk/subtype"
)

func init() {
	registry.RegisterResourceSubtype(gantry.Subtype, registry.ResourceSubtype{
		Reconfigurable: gantry.WrapWithReconfigurable,
		RegisterRPCService: func(ctx context.Context, rpcServer rpc.Server, subtypeSvc subtype.Service) error {
			return rpcServer.RegisterServiceServer(
				ctx,
				&componentpb.GantryService_ServiceDesc,
				gantry.NewServer(subtypeSvc),
				componentpb.RegisterGantryServiceHandlerFromEndpoint,
			)
		},
		RPCClient: func(ctx context.Context, conn rpc.ClientConn, name string, logger golog.Logger) interface{} {
			return gantry.NewClientFromConn(ctx, conn, name, logger)
		},
	})
}
