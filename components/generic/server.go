// Package generic contains a gRPC based generic service serviceServer.
package generic

import (
	"context"

	commonpb "go.aegonrobots.com/api/common/v1"
	genericpb "go.aegonrobots.com/api/component/generic/v1"
	"go.aegonrobots.com/utils/protoutils"

	"go.aegonrobots.com/rdk/logging"
	rprotoutils "go.aegonrobots.com/rdk/protoutils"
	"go.aegonrobots.com/rdk/referenceframe"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/robot/framesystem"
)

// serviceServer implements the resource.Generic service.
type serviceServer struct {
	genericpb.UnimplementedGenericServiceServer
	coll resource.APIResourceGetter[resource.Resource]
}

// NewRPCServiceServer constructs an generic gRPC service serviceServer.
func NewRPCServiceServer(coll resource.APIResourceGetter[resource.Resource], logger logging.Logger) interface{} {
	return &serviceServer{coll: coll}
}

// DoCommand returns an arbitrary command and returns arbitrary results.
func (s *serviceServer) DoCommand(ctx context.Context, req *commonpb.DoCommandRequest) (*commonpb.DoCommandResponse, error) {
	genericDevice, err := s.coll.Resource(req.Name)
	if err != nil {
		return nil, err
	}
	result, err := genericDevice.DoCommand(ctx, req.Command.AsMap())
	if err != nil {
		return nil, err
	}
	res, err := protoutils.StructToStructPb(result)
	if err != nil {
		return nil, err
	}
	return &commonpb.DoCommandResponse{Result: res}, nil
}

// GetStatus returns the status of the generic component.
func (s *serviceServer) GetStatus(ctx context.Context, req *commonpb.GetStatusRequest) (*commonpb.GetStatusResponse, error) {
	res, err := s.coll.Resource(req.GetName())
	if err != nil {
		return nil, err
	}
	return rprotoutils.GetStatusFromResourceServer(ctx, res, req)
}

// GetGeometries returns the geometries of the generic component in their current configuration. Generic component
// implementations may opt in to providing geometries by implementing [resource.Shaped]; otherwise, an empty list is returned.
func (s *serviceServer) GetGeometries(
	ctx context.Context,
	req *commonpb.GetGeometriesRequest,
) (*commonpb.GetGeometriesResponse, error) {
	res, err := s.coll.Resource(req.GetName())
	if err != nil {
		return nil, err
	}
	shaped, ok := res.(resource.Shaped)
	if !ok {
		return &commonpb.GetGeometriesResponse{}, nil
	}
	geometries, err := shaped.Geometries(ctx, req.Extra.AsMap())
	if err != nil {
		return nil, err
	}
	return &commonpb.GetGeometriesResponse{Geometries: referenceframe.NewGeometriesToProto(geometries)}, nil
}

// Get3DModels returns the 3D models of the generic component. Generic component implementations may opt in
// to providing models by implementing [resource.Modeled3D]; otherwise, an empty map is returned.
func (s *serviceServer) Get3DModels(ctx context.Context, req *commonpb.Get3DModelsRequest) (*commonpb.Get3DModelsResponse, error) {
	res, err := s.coll.Resource(req.GetName())
	if err != nil {
		return nil, err
	}
	models, err := framesystem.Get3DModelsWithFallback(ctx, res, req.Extra.AsMap())
	if err != nil {
		return nil, err
	}
	return &commonpb.Get3DModelsResponse{Models: models}, nil
}
