// Package register registers all relevant arms and also subtype specific functions
package register

import (
	"context"

	"github.com/edaniels/golog"
	"go.aegonrobots.com/utils/rpc/dialer"
	rpcserver "go.aegonrobots.com/utils/rpc/server"

	"go.aegonrobots.com/core/component/arm"
	componentpb "go.aegonrobots.com/core/proto/api/component/v1"
	"go.aegonrobots.com/core/registry"
	"go.aegonrobots.com/core/resource"
	"go.aegonrobots.com/core/subtype"
)

func init() {
	registry.RegisterResourceSubtype(arm.Subtype, registry.ResourceSubtype{
		Reconfigurable: func(r interface{}) (resource.Reconfigurable, error) {
			return arm.WrapWithReconfigurable(r)
		},
		RegisterRPCService: func(ctx context.Context, rpcServer rpcserver.Server, subtypeSvc subtype.Service) error {
			return rpcServer.RegisterServiceServer(
				ctx,
				&componentpb.ArmService_ServiceDesc,
				arm.NewServer(subtypeSvc),
				componentpb.RegisterArmServiceHandlerFromEndpoint,
			)
		},
		RPCClient: func(conn dialer.ClientConn, name string, logger golog.Logger) interface{} {
			return arm.NewClientFromConn(conn, name, logger)
		},
	})

}
