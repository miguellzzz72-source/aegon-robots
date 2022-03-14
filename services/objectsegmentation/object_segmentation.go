// Package objectsegmentation implements an object segmentation service for getting 3D objects.
package objectsegmentation

import (
	"context"

	"github.com/edaniels/golog"
	"go.aegonrobots.com/utils/rpc"

	"go.aegonrobots.com/rdk/component/camera"
	"go.aegonrobots.com/rdk/config"
	servicepb "go.aegonrobots.com/rdk/proto/api/service/objectsegmentation/v1"
	"go.aegonrobots.com/rdk/registry"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/robot"
	"go.aegonrobots.com/rdk/subtype"
	"go.aegonrobots.com/rdk/utils"
	"go.aegonrobots.com/rdk/vision"
	"go.aegonrobots.com/rdk/vision/segmentation"
)

func init() {
	registry.RegisterResourceSubtype(Subtype, registry.ResourceSubtype{
		RegisterRPCService: func(ctx context.Context, rpcServer rpc.Server, subtypeSvc subtype.Service) error {
			return rpcServer.RegisterServiceServer(
				ctx,
				&servicepb.ObjectSegmentationService_ServiceDesc,
				NewServer(subtypeSvc),
				servicepb.RegisterObjectSegmentationServiceHandlerFromEndpoint,
			)
		},
		RPCClient: func(ctx context.Context, conn rpc.ClientConn, name string, logger golog.Logger) interface{} {
			return NewClientFromConn(ctx, conn, name, logger)
		},
	})
	registry.RegisterService(Subtype, registry.Service{
		Constructor: func(ctx context.Context, r robot.Robot, c config.Service, logger golog.Logger) (interface{}, error) {
			return New(ctx, r, c, logger)
		},
	})
}

// A Service that defines how to segment 2D and/or 3D images from a given camera into objects.
type Service interface {
	GetSegmenters(ctx context.Context) ([]string, error)
	GetSegmenterParameters(ctx context.Context, segmenterName string) ([]utils.TypedName, error)
	GetObjectPointClouds(ctx context.Context, cameraName, segmenterName string, params config.AttributeMap) ([]*vision.Object, error)
}

// SubtypeName is the name of the type of service.
const SubtypeName = resource.SubtypeName("object_segmentation")

// Subtype is a constant that identifies the object segmentation service resource subtype.
var Subtype = resource.NewSubtype(
	resource.ResourceNamespaceRDK,
	resource.ResourceTypeService,
	SubtypeName,
)

// Name is the ObjectSegmentationService's typed resource name.
var Name = resource.NameFromSubtype(Subtype, "")

// FromRobot retrieves the object segmentation service of a robot.
func FromRobot(r robot.Robot) (Service, error) {
	resource, err := r.ResourceByName(Name)
	if err != nil {
		return nil, utils.NewResourceNotFoundError(Name)
	}
	svc, ok := resource.(Service)
	if !ok {
		return nil, utils.NewUnimplementedInterfaceError("objectsegmentation.Service", resource)
	}
	return svc, nil
}

// New returns a new object segmentation service for the given robot.
func New(ctx context.Context, r robot.Robot, config config.Service, logger golog.Logger) (Service, error) {
	return &objectSegService{
		r:      r,
		logger: logger,
	}, nil
}

type objectSegService struct {
	r      robot.Robot
	logger golog.Logger
}

func (seg *objectSegService) GetObjectPointClouds(
	ctx context.Context,
	cameraName, segmenterName string,
	params config.AttributeMap) ([]*vision.Object, error) {
	cam, err := camera.FromRobot(seg.r, cameraName)
	if err != nil {
		return nil, err
	}
	segmenter, err := segmentation.SegmenterLookup(segmenterName)
	if err != nil {
		return nil, err
	}
	return segmenter.Segmenter(ctx, cam, params)
}

func (seg *objectSegService) GetSegmenters(ctx context.Context) ([]string, error) {
	return segmentation.SegmenterNames(), nil
}

func (seg *objectSegService) GetSegmenterParameters(ctx context.Context, segmenterName string) ([]utils.TypedName, error) {
	segmenter, err := segmentation.SegmenterLookup(segmenterName)
	if err != nil {
		return nil, err
	}
	return segmenter.Parameters, nil
}
