// Package register registers all relevant ForceMatrix's and
// also subtype specific functions
package register

import (
	"context"

	"github.com/edaniels/golog"
	"go.aegonrobots.com/utils/rpc"

	"go.aegonrobots.com/rdk/component/forcematrix"

	// register various implementations of ForceMatrix.
	_ "go.aegonrobots.com/rdk/component/forcematrix/fake"
	_ "go.aegonrobots.com/rdk/component/forcematrix/vforcematrixtraditional"
	_ "go.aegonrobots.com/rdk/component/forcematrix/vforcematrixwithmux"
	componentpb "go.aegonrobots.com/rdk/proto/api/component/v1"
	"go.aegonrobots.com/rdk/registry"
	"go.aegonrobots.com/rdk/subtype"
)

func init() {
	registry.RegisterResourceSubtype(forcematrix.Subtype, registry.ResourceSubtype{
		Reconfigurable: forcematrix.WrapWithReconfigurable,
		RegisterRPCService: func(ctx context.Context, rpcServer rpc.Server, subtypeSvc subtype.Service) error {
			return rpcServer.RegisterServiceServer(
				ctx,
				&componentpb.ForceMatrixService_ServiceDesc,
				forcematrix.NewServer(subtypeSvc),
				componentpb.RegisterForceMatrixServiceHandlerFromEndpoint,
			)
		},
		RPCClient: func(ctx context.Context, conn rpc.ClientConn, name string, logger golog.Logger) interface{} {
			return forcematrix.NewClientFromConn(ctx, conn, name, logger)
		},
	})
}
