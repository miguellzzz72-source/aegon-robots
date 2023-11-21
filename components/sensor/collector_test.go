package sensor_test

import (
	"context"
	"testing"
	"time"

	clk "github.com/benbjohnson/clock"
	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/components/sensor"
	"go.aegonrobots.com/rdk/data"
	du "go.aegonrobots.com/rdk/data/testutils"
	"go.aegonrobots.com/rdk/logging"
	tu "go.aegonrobots.com/rdk/testutils"
	"go.aegonrobots.com/rdk/testutils/inject"
)

const (
	captureInterval = time.Second
	numRetries      = 5
)

var readingMap = map[string]any{"reading1": false, "reading2": "test"}

func TestSensorCollector(t *testing.T) {
	mockClock := clk.NewMock()
	buf := tu.MockBuffer{}
	params := data.CollectorParams{
		ComponentName: "sensor",
		Interval:      captureInterval,
		Logger:        logging.NewTestLogger(t),
		Target:        &buf,
		Clock:         mockClock,
	}

	sens := newSensor()
	col, err := sensor.NewReadingsCollector(sens, params)
	test.That(t, err, test.ShouldBeNil)

	defer col.Close()
	col.Collect()
	mockClock.Add(captureInterval)

	tu.Retry(func() bool {
		return buf.Length() != 0
	}, numRetries)
	test.That(t, buf.Length(), test.ShouldBeGreaterThan, 0)
	test.That(t, buf.Writes[0].GetStruct().AsMap(), test.ShouldResemble, du.GetExpectedReadingsStruct(readingMap).AsMap())
}

func newSensor() sensor.Sensor {
	s := &inject.Sensor{}
	s.ReadingsFunc = func(ctx context.Context, extra map[string]interface{}) (map[string]interface{}, error) {
		return readingMap, nil
	}
	return s
}
