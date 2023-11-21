package servo_test

import (
	"context"
	"testing"
	"time"

	clk "github.com/benbjohnson/clock"
	pb "go.aegonrobots.com/api/component/servo/v1"
	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/components/servo"
	"go.aegonrobots.com/rdk/data"
	"go.aegonrobots.com/rdk/logging"
	tu "go.aegonrobots.com/rdk/testutils"
	"go.aegonrobots.com/rdk/testutils/inject"
)

const (
	captureInterval = time.Second
	numRetries      = 5
)

func TestServoCollector(t *testing.T) {
	mockClock := clk.NewMock()
	buf := tu.MockBuffer{}
	params := data.CollectorParams{
		ComponentName: "servo",
		Interval:      captureInterval,
		Logger:        logging.NewTestLogger(t),
		Target:        &buf,
		Clock:         mockClock,
	}

	serv := newServo()
	col, err := servo.NewPositionCollector(serv, params)
	test.That(t, err, test.ShouldBeNil)

	defer col.Close()
	col.Collect()
	mockClock.Add(captureInterval)

	tu.Retry(func() bool {
		return buf.Length() != 0
	}, numRetries)
	test.That(t, buf.Length(), test.ShouldBeGreaterThan, 0)
	test.That(t, buf.Writes[0].GetStruct().AsMap(), test.ShouldResemble,
		tu.ToProtoMapIgnoreOmitEmpty(pb.GetPositionResponse{
			PositionDeg: 1.0,
		}))
}

func newServo() servo.Servo {
	s := &inject.Servo{}
	s.PositionFunc = func(ctx context.Context, extra map[string]interface{}) (uint32, error) {
		return 1.0, nil
	}
	return s
}
