package server_test

import (
	"context"
	"testing"

	"go.aegonrobots.com/core/component/arm"
	"go.aegonrobots.com/core/grpc/metadata/server"
	"go.aegonrobots.com/core/metadata/service"
	pb "go.aegonrobots.com/core/proto/api/service/v1"
	"go.aegonrobots.com/core/resource"

	"go.aegonrobots.com/test"
)

func newServer() (pb.MetadataServiceServer, *service.Service) {
	injectMetadata := service.Service{}
	return server.New(&injectMetadata), &injectMetadata
}

var emptyResources = &pb.ResourcesResponse{
	Resources: []*pb.ResourceName{},
}

var newResource = resource.NewName(
	resource.ResourceNamespaceCore,
	resource.ResourceTypeComponent,
	arm.SubtypeName,
	"",
)

var oneResourceResponse = []*pb.ResourceName{
	{
		Uuid:      newResource.UUID,
		Namespace: string(newResource.Namespace),
		Type:      string(newResource.ResourceType),
		Subtype:   string(newResource.ResourceSubtype),
		Name:      newResource.Name,
	},
}

func TestServer(t *testing.T) {
	t.Run("Metadata", func(t *testing.T) {
		server, injectMetadata := newServer()
		resourceResp, err := server.Resources(context.Background(), &pb.ResourcesRequest{})
		test.That(t, err, test.ShouldBeNil)
		test.That(t, resourceResp, test.ShouldResemble, emptyResources)

		err = injectMetadata.Add(newResource)
		test.That(t, err, test.ShouldBeNil)
		resourceResp, err = server.Resources(context.Background(), &pb.ResourcesRequest{})
		test.That(t, err, test.ShouldBeNil)
		test.That(t, resourceResp.Resources, test.ShouldResemble, oneResourceResponse)
	})
}
