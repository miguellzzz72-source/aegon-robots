// Package register registers all relevant IMUs and also subtype specific functions
package register

import (
	"context"

	"github.com/edaniels/golog"
	"go.aegonrobots.com/utils/rpc/dialer"
	rpcserver "go.aegonrobots.com/utils/rpc/server"

	"go.aegonrobots.com/core/component/imu"
	_ "go.aegonrobots.com/core/component/imu/fake" // for imu
	_ "go.aegonrobots.com/core/component/imu/wit"  // for imu
	componentpb "go.aegonrobots.com/core/proto/api/component/v1"
	"go.aegonrobots.com/core/registry"
	"go.aegonrobots.com/core/resource"
	"go.aegonrobots.com/core/subtype"
)

func init() {
	registry.RegisterResourceSubtype(imu.Subtype, registry.ResourceSubtype{
		Reconfigurable: func(r interface{}) (resource.Reconfigurable, error) {
			return imu.WrapWithReconfigurable(r)
		},
		RegisterRPCService: func(ctx context.Context, rpcServer rpcserver.Server, subtypeSvc subtype.Service) error {
			return rpcServer.RegisterServiceServer(
				ctx,
				&componentpb.IMUService_ServiceDesc,
				imu.NewServer(subtypeSvc),
				componentpb.RegisterIMUServiceHandlerFromEndpoint,
			)
		},
		RPCClient: func(conn dialer.ClientConn, name string, logger golog.Logger) interface{} {
			return imu.NewClientFromConn(conn, name, logger)
		},
	})
}
