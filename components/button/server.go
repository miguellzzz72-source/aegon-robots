// Package button contains a gRPC based button service server.
package button

import (
	"context"

	commonpb "go.aegonrobots.com/api/common/v1"
	pb "go.aegonrobots.com/api/component/button/v1"

	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/protoutils"
	"go.aegonrobots.com/rdk/resource"
)

// serviceServer implements the ButtonService from button.proto.
type serviceServer struct {
	pb.UnimplementedButtonServiceServer
	coll resource.APIResourceGetter[Button]
}

// NewRPCServiceServer constructs an gripper gRPC service server.
// It is intentionally untyped to prevent use outside of tests.
func NewRPCServiceServer(coll resource.APIResourceGetter[Button], logger logging.Logger) interface{} {
	return &serviceServer{coll: coll}
}

// Pushes a button.
func (s *serviceServer) Push(ctx context.Context, req *pb.PushRequest) (*pb.PushResponse, error) {
	button, err := s.coll.Resource(req.Name)
	if err != nil {
		return nil, err
	}
	return &pb.PushResponse{}, button.Push(ctx, req.Extra.AsMap())
}

// DoCommand receives arbitrary commands.
func (s *serviceServer) DoCommand(ctx context.Context,
	req *commonpb.DoCommandRequest,
) (*commonpb.DoCommandResponse, error) {
	button, err := s.coll.Resource(req.GetName())
	if err != nil {
		return nil, err
	}
	return protoutils.DoFromResourceServer(ctx, button, req)
}

// GetStatus returns the status of the button.
func (s *serviceServer) GetStatus(ctx context.Context, req *commonpb.GetStatusRequest) (*commonpb.GetStatusResponse, error) {
	res, err := s.coll.Resource(req.GetName())
	if err != nil {
		return nil, err
	}
	return protoutils.GetStatusFromResourceServer(ctx, res, req)
}
