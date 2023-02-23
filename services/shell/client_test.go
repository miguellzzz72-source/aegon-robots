package shell_test

import (
	"context"
	"net"
	"testing"

	"github.com/edaniels/golog"
	"go.aegonrobots.com/test"
	"go.aegonrobots.com/utils"
	"go.aegonrobots.com/utils/rpc"

	"go.aegonrobots.com/rdk/components/generic"
	aegngrpc "go.aegonrobots.com/rdk/grpc"
	"go.aegonrobots.com/rdk/registry"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/services/sensors"
	"go.aegonrobots.com/rdk/services/shell"
	"go.aegonrobots.com/rdk/subtype"
	"go.aegonrobots.com/rdk/testutils/inject"
)

func TestClient(t *testing.T) {
	logger := golog.NewTestLogger(t)
	listener1, err := net.Listen("tcp", "localhost:0")
	test.That(t, err, test.ShouldBeNil)
	rpcServer, err := rpc.NewServer(logger, rpc.WithUnauthenticated())
	test.That(t, err, test.ShouldBeNil)

	injectShell := &inject.ShellService{}
	ssMap := map[resource.Name]interface{}{
		sensors.Named(testSvcName1): injectShell,
	}
	svc, err := subtype.New(ssMap)
	test.That(t, err, test.ShouldBeNil)
	resourceSubtype := registry.ResourceSubtypeLookup(shell.Subtype)
	resourceSubtype.RegisterRPCService(context.Background(), rpcServer, svc)

	go rpcServer.Serve(listener1)
	defer rpcServer.Stop()

	// working client
	t.Run("shell client", func(t *testing.T) {
		conn, err := aegngrpc.Dial(context.Background(), listener1.Addr().String(), logger)
		test.That(t, err, test.ShouldBeNil)

		client := shell.NewClientFromConn(context.Background(), conn, testSvcName1, logger)

		// DoCommand
		injectShell.DoCommandFunc = generic.EchoFunc
		resp, err := client.DoCommand(context.Background(), generic.TestCommand)
		test.That(t, err, test.ShouldBeNil)
		test.That(t, resp["command"], test.ShouldEqual, generic.TestCommand["command"])
		test.That(t, resp["data"], test.ShouldEqual, generic.TestCommand["data"])

		test.That(t, utils.TryClose(context.Background(), client), test.ShouldBeNil)
		test.That(t, conn.Close(), test.ShouldBeNil)
	})
}
