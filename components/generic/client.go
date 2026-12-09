// Package generic contains a gRPC based generic client.
package generic

import (
	"context"

	commonpb "go.aegonrobots.com/api/common/v1"
	genericpb "go.aegonrobots.com/api/component/generic/v1"
	"go.aegonrobots.com/utils/protoutils"
	"go.aegonrobots.com/utils/rpc"

	"go.aegonrobots.com/rdk/logging"
	rprotoutils "go.aegonrobots.com/rdk/protoutils"
	"go.aegonrobots.com/rdk/referenceframe"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/spatialmath"
)

// client implements GenericServiceClient.
type client struct {
	resource.Named
	resource.TriviallyReconfigurable
	resource.TriviallyCloseable
	name   string
	client genericpb.GenericServiceClient
	logger logging.Logger
}

// NewClientFromConn constructs a new Client from connection passed in.
func NewClientFromConn(
	ctx context.Context,
	conn rpc.ClientConn,
	remoteName string,
	name resource.Name,
	logger logging.Logger,
) (resource.Resource, error) {
	c := genericpb.NewGenericServiceClient(conn)
	return &client{
		Named:  name.PrependRemote(remoteName).AsNamed(),
		name:   name.Name,
		client: c,
		logger: logger,
	}, nil
}

func (c *client) DoCommand(ctx context.Context, cmd map[string]interface{}) (map[string]interface{}, error) {
	command, err := protoutils.StructToStructPb(cmd)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.DoCommand(ctx, &commonpb.DoCommandRequest{
		Name:    c.name,
		Command: command,
	})
	if err != nil {
		return nil, err
	}
	return resp.Result.AsMap(), nil
}

func (c *client) Status(ctx context.Context) (map[string]interface{}, error) {
	return rprotoutils.GetStatusFromResourceClient(ctx, c.client, c.name)
}

// Geometries returns the geometries of the generic component in their current configuration. Generic component implementations
// may opt in to providing geometries by implementing [resource.Shaped]; otherwise, an empty slice is returned.
func (c *client) Geometries(ctx context.Context, extra map[string]interface{}) ([]spatialmath.Geometry, error) {
	ext, err := protoutils.StructToStructPb(extra)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.GetGeometries(ctx, &commonpb.GetGeometriesRequest{
		Name:  c.name,
		Extra: ext,
	})
	if err != nil {
		return nil, err
	}
	return referenceframe.NewGeometriesFromProto(resp.GetGeometries())
}

// Get3DModels returns the 3D models of the generic component.
func (c *client) Get3DModels(ctx context.Context, extra map[string]interface{}) (map[string]*commonpb.Mesh, error) {
	ext, err := protoutils.StructToStructPb(extra)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Get3DModels(ctx, &commonpb.Get3DModelsRequest{
		Name:  c.name,
		Extra: ext,
	})
	if err != nil {
		return nil, err
	}
	return resp.GetModels(), nil
}
