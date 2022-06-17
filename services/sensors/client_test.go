package sensors_test

import (
	"context"
	"net"
	"testing"

	"github.com/edaniels/golog"
	"github.com/pkg/errors"
	"go.aegonrobots.com/test"
	"go.aegonrobots.com/utils"
	"go.aegonrobots.com/utils/rpc"
	"google.golang.org/grpc"

	"go.aegonrobots.com/rdk/component/gps"
	"go.aegonrobots.com/rdk/component/imu"
	aegngrpc "go.aegonrobots.com/rdk/grpc"
	pb "go.aegonrobots.com/rdk/proto/api/service/sensors/v1"
	"go.aegonrobots.com/rdk/registry"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/services/sensors"
	"go.aegonrobots.com/rdk/subtype"
	"go.aegonrobots.com/rdk/testutils"
	"go.aegonrobots.com/rdk/testutils/inject"
)

func TestClient(t *testing.T) {
	logger := golog.NewTestLogger(t)
	listener1, err := net.Listen("tcp", "localhost:0")
	test.That(t, err, test.ShouldBeNil)
	rpcServer, err := rpc.NewServer(logger, rpc.WithUnauthenticated())
	test.That(t, err, test.ShouldBeNil)

	injectSensors := &inject.SensorsService{}
	omMap := map[resource.Name]interface{}{
		sensors.Name: injectSensors,
	}
	svc, err := subtype.New(omMap)
	test.That(t, err, test.ShouldBeNil)
	resourceSubtype := registry.ResourceSubtypeLookup(sensors.Subtype)
	resourceSubtype.RegisterRPCService(context.Background(), rpcServer, svc)

	go rpcServer.Serve(listener1)
	defer rpcServer.Stop()

	t.Run("failing client", func(t *testing.T) {
		cancelCtx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err = aegngrpc.Dial(cancelCtx, listener1.Addr().String(), logger)
		test.That(t, err, test.ShouldNotBeNil)
		test.That(t, err.Error(), test.ShouldContainSubstring, "canceled")
	})

	// working client
	t.Run("sensors client 1", func(t *testing.T) {
		conn, err := aegngrpc.Dial(context.Background(), listener1.Addr().String(), logger)
		test.That(t, err, test.ShouldBeNil)

		client := sensors.NewClientFromConn(context.Background(), conn, "", logger)

		names := []resource.Name{gps.Named("gps"), imu.Named("imu")}
		injectSensors.GetSensorsFunc = func(ctx context.Context) ([]resource.Name, error) {
			return names, nil
		}
		sensorNames, err := client.GetSensors(context.Background())
		test.That(t, err, test.ShouldBeNil)
		test.That(t, sensorNames, test.ShouldResemble, names)

		iReading := sensors.Readings{Name: imu.Named("imu"), Readings: []interface{}{1.2, 2.3, 3.4}}
		gReading := sensors.Readings{Name: gps.Named("gps"), Readings: []interface{}{4.5, 5.6, 6.7}}
		readings := []sensors.Readings{iReading, gReading}
		expected := map[resource.Name]interface{}{
			iReading.Name: iReading.Readings,
			gReading.Name: gReading.Readings,
		}

		injectSensors.GetReadingsFunc = func(ctx context.Context, sensors []resource.Name) ([]sensors.Readings, error) {
			return readings, nil
		}

		readings, err = client.GetReadings(context.Background(), []resource.Name{})
		test.That(t, err, test.ShouldBeNil)
		test.That(t, len(readings), test.ShouldEqual, 2)
		observed := map[resource.Name]interface{}{
			readings[0].Name: readings[0].Readings,
			readings[1].Name: readings[1].Readings,
		}
		test.That(t, observed, test.ShouldResemble, expected)

		test.That(t, utils.TryClose(context.Background(), client), test.ShouldBeNil)
		test.That(t, conn.Close(), test.ShouldBeNil)
	})

	// broken client
	t.Run("sensors client 2", func(t *testing.T) {
		conn, err := aegngrpc.Dial(context.Background(), listener1.Addr().String(), logger)
		test.That(t, err, test.ShouldBeNil)
		client := resourceSubtype.RPCClient(context.Background(), conn, "", logger)
		client2, ok := client.(sensors.Service)
		test.That(t, ok, test.ShouldBeTrue)

		passedErr := errors.New("can't get sensors")
		injectSensors.GetSensorsFunc = func(ctx context.Context) ([]resource.Name, error) {
			return nil, passedErr
		}

		_, err = client2.GetSensors(context.Background())
		test.That(t, err.Error(), test.ShouldContainSubstring, passedErr.Error())

		passedErr = errors.New("can't get readings")
		injectSensors.GetReadingsFunc = func(ctx context.Context, sensors []resource.Name) ([]sensors.Readings, error) {
			return nil, passedErr
		}
		_, err = client2.GetReadings(context.Background(), []resource.Name{})
		test.That(t, err.Error(), test.ShouldContainSubstring, passedErr.Error())

		test.That(t, utils.TryClose(context.Background(), client2), test.ShouldBeNil)
		test.That(t, conn.Close(), test.ShouldBeNil)
	})
}

func TestClientDialerOption(t *testing.T) {
	logger := golog.NewTestLogger(t)
	listener, err := net.Listen("tcp", "localhost:0")
	test.That(t, err, test.ShouldBeNil)
	gServer := grpc.NewServer()

	injectSensors := &inject.SensorsService{}
	omMap := map[resource.Name]interface{}{
		sensors.Name: injectSensors,
	}
	server, err := newServer(omMap)
	test.That(t, err, test.ShouldBeNil)
	pb.RegisterSensorsServiceServer(gServer, server)

	go gServer.Serve(listener)
	defer gServer.Stop()

	td := &testutils.TrackingDialer{Dialer: rpc.NewCachedDialer()}
	ctx := rpc.ContextWithDialer(context.Background(), td)
	conn1, err := aegngrpc.Dial(ctx, listener.Addr().String(), logger)
	test.That(t, err, test.ShouldBeNil)
	client1 := sensors.NewClientFromConn(ctx, conn1, "", logger)
	test.That(t, td.NewConnections, test.ShouldEqual, 3)
	conn2, err := aegngrpc.Dial(ctx, listener.Addr().String(), logger)
	test.That(t, err, test.ShouldBeNil)
	client2 := sensors.NewClientFromConn(ctx, conn2, "", logger)
	test.That(t, td.NewConnections, test.ShouldEqual, 3)

	err = utils.TryClose(context.Background(), client1)
	test.That(t, err, test.ShouldBeNil)
	err = utils.TryClose(context.Background(), client2)
	test.That(t, err, test.ShouldBeNil)
	test.That(t, conn1.Close(), test.ShouldBeNil)
	test.That(t, conn2.Close(), test.ShouldBeNil)
}
