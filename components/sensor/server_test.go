package sensor_test

import (
	"context"
	"errors"
	"testing"

	"go.aegonrobots.com/test"
	"google.golang.org/protobuf/types/known/structpb"

	"go.aegonrobots.com/rdk/components/sensor"
	pb "go.aegonrobots.com/rdk/proto/api/component/sensor/v1"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/subtype"
	"go.aegonrobots.com/rdk/testutils/inject"
)

func newServer() (pb.SensorServiceServer, *inject.Sensor, *inject.Sensor, error) {
	injectSensor := &inject.Sensor{}
	injectSensor2 := &inject.Sensor{}
	sensors := map[resource.Name]interface{}{
		sensor.Named(testSensorName): injectSensor,
		sensor.Named(failSensorName): injectSensor2,
		sensor.Named(fakeSensorName): "notSensor",
	}
	sensorSvc, err := subtype.New(sensors)
	if err != nil {
		return nil, nil, nil, err
	}
	return sensor.NewServer(sensorSvc), injectSensor, injectSensor2, nil
}

func TestServer(t *testing.T) {
	sensorServer, injectSensor, injectSensor2, err := newServer()
	test.That(t, err, test.ShouldBeNil)

	rs := map[string]interface{}{"a": 1.1, "b": 2.2}

	injectSensor.GetReadingsFunc = func(ctx context.Context) (map[string]interface{}, error) { return rs, nil }

	injectSensor2.GetReadingsFunc = func(ctx context.Context) (map[string]interface{}, error) {
		return nil, errors.New("can't get readings")
	}

	t.Run("GetReadings", func(t *testing.T) {
		expected := map[string]*structpb.Value{}
		for k, v := range rs {
			vv, err := structpb.NewValue(v)
			test.That(t, err, test.ShouldBeNil)
			expected[k] = vv
		}
		resp, err := sensorServer.GetReadings(context.Background(), &pb.GetReadingsRequest{Name: testSensorName})
		test.That(t, err, test.ShouldBeNil)
		test.That(t, resp.Readings, test.ShouldResemble, expected)

		_, err = sensorServer.GetReadings(context.Background(), &pb.GetReadingsRequest{Name: failSensorName})
		test.That(t, err, test.ShouldNotBeNil)
		test.That(t, err.Error(), test.ShouldContainSubstring, "can't get readings")

		_, err = sensorServer.GetReadings(context.Background(), &pb.GetReadingsRequest{Name: fakeSensorName})
		test.That(t, err, test.ShouldNotBeNil)
		test.That(t, err.Error(), test.ShouldContainSubstring, "not a generic sensor")

		_, err = sensorServer.GetReadings(context.Background(), &pb.GetReadingsRequest{Name: missingSensorName})
		test.That(t, err, test.ShouldNotBeNil)
		test.That(t, err.Error(), test.ShouldContainSubstring, "no generic sensor")
	})
}
