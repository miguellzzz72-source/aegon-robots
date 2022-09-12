package generic_test

import (
	"context"
	"errors"
	"testing"

	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/components/generic"
	pb "go.aegonrobots.com/rdk/proto/api/component/generic/v1"
	"go.aegonrobots.com/rdk/protoutils"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/subtype"
	"go.aegonrobots.com/rdk/testutils/inject"
)

func newServer() (pb.GenericServiceServer, *inject.Generic, *inject.Generic, error) {
	injectGeneric := &inject.Generic{}
	injectGeneric2 := &inject.Generic{}
	resourceMap := map[resource.Name]interface{}{
		generic.Named(testGenericName):   injectGeneric,
		generic.Named(failGenericName):   injectGeneric2,
		generic.Named((fakeGenericName)): "not a generic",
	}
	injectSvc, err := subtype.New(resourceMap)
	if err != nil {
		return nil, nil, nil, err
	}
	return generic.NewServer(injectSvc), injectGeneric, injectGeneric2, nil
}

func TestGenericDo(t *testing.T) {
	genericServer, workingGeneric, failingGeneric, err := newServer()
	test.That(t, err, test.ShouldBeNil)

	workingGeneric.DoFunc = func(
		ctx context.Context,
		cmd map[string]interface{},
	) (
		map[string]interface{},
		error,
	) {
		return cmd, nil
	}
	failingGeneric.DoFunc = func(
		ctx context.Context,
		cmd map[string]interface{},
	) (
		map[string]interface{},
		error,
	) {
		return nil, errors.New("do failed")
	}

	commandStruct, err := protoutils.StructToStructPb(generic.TestCommand)
	test.That(t, err, test.ShouldBeNil)

	req := pb.DoCommandRequest{Name: testGenericName, Command: commandStruct}
	resp, err := genericServer.DoCommand(context.Background(), &req)
	test.That(t, err, test.ShouldBeNil)
	test.That(t, resp, test.ShouldNotBeNil)
	test.That(t, resp.Result.AsMap()["cmd"], test.ShouldEqual, generic.TestCommand["cmd"])
	test.That(t, resp.Result.AsMap()["data"], test.ShouldEqual, generic.TestCommand["data"])

	req = pb.DoCommandRequest{Name: failGenericName, Command: commandStruct}
	resp, err = genericServer.DoCommand(context.Background(), &req)
	test.That(t, err, test.ShouldNotBeNil)
	test.That(t, resp, test.ShouldBeNil)

	req = pb.DoCommandRequest{Name: fakeGenericName, Command: commandStruct}
	resp, err = genericServer.DoCommand(context.Background(), &req)
	test.That(t, err, test.ShouldNotBeNil)
	test.That(t, resp, test.ShouldBeNil)
}
