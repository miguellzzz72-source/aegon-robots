// Package register registers all relevant bases and also subtype specific functions
package register

import (
	"context"

	"github.com/edaniels/golog"
	"go.aegonrobots.com/utils/rpc"

	"go.aegonrobots.com/rdk/component/base"

	// register bases.
	_ "go.aegonrobots.com/rdk/component/base/fake"
	_ "go.aegonrobots.com/rdk/component/base/wheeled"
	componentpb "go.aegonrobots.com/rdk/proto/api/component/v1"
	"go.aegonrobots.com/rdk/registry"
	"go.aegonrobots.com/rdk/subtype"
)

func init() {
	registry.RegisterResourceSubtype(base.Subtype, registry.ResourceSubtype{
		Reconfigurable: base.WrapWithReconfigurable,
		RegisterRPCService: func(ctx context.Context, rpcServer rpc.Server, subtypeSvc subtype.Service) error {
			return rpcServer.RegisterServiceServer(
				ctx,
				&componentpb.BaseService_ServiceDesc,
				base.NewServer(subtypeSvc),
				componentpb.RegisterBaseServiceHandlerFromEndpoint,
			)
		},
		RPCClient: func(ctx context.Context, conn rpc.ClientConn, name string, logger golog.Logger) interface{} {
			return base.NewClientFromConn(ctx, conn, name, logger)
		},
	})
}
