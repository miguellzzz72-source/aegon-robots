package server_test

import (
	"context"
	"testing"

	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/component/arm"
	"go.aegonrobots.com/rdk/grpc/metadata/server"
	commonpb "go.aegonrobots.com/rdk/proto/api/common/v1"
	pb "go.aegonrobots.com/rdk/proto/api/service/metadata/v1"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/testutils/inject"
)

func newServer() (pb.MetadataServiceServer, *inject.Metadata) {
	injectMetadata := &inject.Metadata{}
	return server.New(injectMetadata), injectMetadata
}

var emptyResources = &pb.ResourcesResponse{
	Resources: []*commonpb.ResourceName{},
}

var newResource = resource.NewName(
	resource.ResourceNamespaceRDK,
	resource.ResourceTypeComponent,
	arm.SubtypeName,
	"",
)

var oneResourceResponse = []*commonpb.ResourceName{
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
		injectMetadata.AllFunc = func() []resource.Name {
			return []resource.Name{}
		}
		resourceResp, err := server.Resources(context.Background(), &pb.ResourcesRequest{})
		test.That(t, err, test.ShouldBeNil)
		test.That(t, resourceResp, test.ShouldResemble, emptyResources)

		injectMetadata.AllFunc = func() []resource.Name {
			return []resource.Name{newResource}
		}
		resourceResp, err = server.Resources(context.Background(), &pb.ResourcesRequest{})
		test.That(t, err, test.ShouldBeNil)
		test.That(t, resourceResp.Resources, test.ShouldResemble, oneResourceResponse)
	})
}
