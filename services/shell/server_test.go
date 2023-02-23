package shell_test

import (
	"context"
	"testing"

	commonpb "go.aegonrobots.com/api/common/v1"
	pb "go.aegonrobots.com/api/service/shell/v1"
	"go.aegonrobots.com/test"
	"go.aegonrobots.com/utils/protoutils"

	"go.aegonrobots.com/rdk/components/generic"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/services/shell"
	"go.aegonrobots.com/rdk/subtype"
	"go.aegonrobots.com/rdk/testutils/inject"
)

func newServer(sMap map[resource.Name]interface{}) (pb.ShellServiceServer, error) {
	sSvc, err := subtype.New(sMap)
	if err != nil {
		return nil, err
	}
	return shell.NewServer(sSvc), nil
}

func TestServerDoCommand(t *testing.T) {
	resourceMap := map[resource.Name]interface{}{
		shell.Named(testSvcName1): &inject.ShellService{
			DoCommandFunc: generic.EchoFunc,
		},
	}
	server, err := newServer(resourceMap)
	test.That(t, err, test.ShouldBeNil)

	cmd, err := protoutils.StructToStructPb(generic.TestCommand)
	test.That(t, err, test.ShouldBeNil)
	doCommandRequest := &commonpb.DoCommandRequest{
		Name:    testSvcName1,
		Command: cmd,
	}
	doCommandResponse, err := server.DoCommand(context.Background(), doCommandRequest)
	test.That(t, err, test.ShouldBeNil)

	// Assert that do command response is an echoed request.
	respMap := doCommandResponse.Result.AsMap()
	test.That(t, respMap["command"], test.ShouldResemble, "test")
	test.That(t, respMap["data"], test.ShouldResemble, 500.0)
}
