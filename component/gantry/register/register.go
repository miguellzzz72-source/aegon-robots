// Package register registers all relevant gantries and also subtype specific functions
package register

import (
	"context"

	"github.com/edaniels/golog"
	"go.aegonrobots.com/utils/rpc/dialer"
	rpcserver "go.aegonrobots.com/utils/rpc/server"

	"go.aegonrobots.com/core/component/gantry"
	componentpb "go.aegonrobots.com/core/proto/api/component/v1"
	"go.aegonrobots.com/core/registry"
	"go.aegonrobots.com/core/resource"
	"go.aegonrobots.com/core/subtype"

	_ "go.aegonrobots.com/core/component/gantry/fake"   // for gantry
	_ "go.aegonrobots.com/core/component/gantry/simple" // for gantry
)

func init() {
	registry.RegisterResourceSubtype(gantry.Subtype, registry.ResourceSubtype{
		Reconfigurable: func(r interface{}) (resource.Reconfigurable, error) {
			return gantry.WrapWithReconfigurable(r)
		},
		RegisterRPCService: func(ctx context.Context, rpcServer rpcserver.Server, subtypeSvc subtype.Service) error {
			return rpcServer.RegisterServiceServer(
				ctx,
				&componentpb.GantryService_ServiceDesc,
				gantry.NewServer(subtypeSvc),
				componentpb.RegisterGantryServiceHandlerFromEndpoint,
			)
		},
		RPCClient: func(conn dialer.ClientConn, name string, logger golog.Logger) interface{} {
			return gantry.NewClientFromConn(conn, name, logger)
		},
	})
}
