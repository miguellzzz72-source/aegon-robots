package discovery

import (
	"context"

	apppb "go.aegonrobots.com/api/app/v1"
	commonpb "go.aegonrobots.com/api/common/v1"
	pb "go.aegonrobots.com/api/service/discovery/v1"
	"go.aegonrobots.com/utils/trace"

	"go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/protoutils"
	"go.aegonrobots.com/rdk/resource"
)

// serviceServer implements the DiscoveryService from the discovery proto.
type serviceServer struct {
	pb.UnimplementedDiscoveryServiceServer
	coll resource.APIResourceGetter[Service]
}

// NewRPCServiceServer constructs a the discovery gRPC service server.
// It is intentionally untyped to prevent use outside of tests.
func NewRPCServiceServer(coll resource.APIResourceGetter[Service], logger logging.Logger) interface{} {
	return &serviceServer{coll: coll}
}

// DiscoverResources returns a list of components discovered by a discovery service.
func (server *serviceServer) DiscoverResources(ctx context.Context, req *pb.DiscoverResourcesRequest) (
	*pb.DiscoverResourcesResponse, error,
) {
	ctx, span := trace.StartSpan(ctx, "discovery::server::DiscoverResources")
	defer span.End()

	svc, err := server.coll.Resource(req.Name)
	if err != nil {
		return nil, err
	}

	configs, err := svc.DiscoverResources(ctx, req.GetExtra().AsMap())
	if err != nil {
		return nil, err
	}

	protoConfigs := []*apppb.ComponentConfig{}
	for _, cfg := range configs {
		proto, err := config.ComponentConfigToProto(&cfg)
		if err != nil {
			return nil, err
		}
		protoConfigs = append(protoConfigs, proto)
	}

	return &pb.DiscoverResourcesResponse{Discoveries: protoConfigs}, nil
}

// DoCommand receives arbitrary commands.
func (server *serviceServer) DoCommand(ctx context.Context,
	req *commonpb.DoCommandRequest,
) (*commonpb.DoCommandResponse, error) {
	ctx, span := trace.StartSpan(ctx, "discovery::server::DoCommand")
	defer span.End()

	svc, err := server.coll.Resource(req.Name)
	if err != nil {
		return nil, err
	}
	return protoutils.DoFromResourceServer(ctx, svc, req)
}

// GetStatus returns the status of the discovery service.
func (server *serviceServer) GetStatus(ctx context.Context, req *commonpb.GetStatusRequest) (*commonpb.GetStatusResponse, error) {
	res, err := server.coll.Resource(req.GetName())
	if err != nil {
		return nil, err
	}
	return protoutils.GetStatusFromResourceServer(ctx, res, req)
}
