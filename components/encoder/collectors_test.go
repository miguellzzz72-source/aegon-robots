package encoder_test

import (
	"context"
	"testing"
	"time"

	clk "github.com/benbjohnson/clock"
	pb "go.aegonrobots.com/api/component/encoder/v1"
	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/components/encoder"
	"go.aegonrobots.com/rdk/data"
	"go.aegonrobots.com/rdk/logging"
	tu "go.aegonrobots.com/rdk/testutils"
	"go.aegonrobots.com/rdk/testutils/inject"
)

const (
	captureInterval = time.Second
	numRetries      = 5
)

func TestEncoderCollector(t *testing.T) {
	mockClock := clk.NewMock()
	buf := tu.MockBuffer{}
	params := data.CollectorParams{
		ComponentName: "encoder",
		Interval:      captureInterval,
		Logger:        logging.NewTestLogger(t),
		Target:        &buf,
		Clock:         mockClock,
	}

	enc := newEncoder()
	col, err := encoder.NewTicksCountCollector(enc, params)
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
			Value:        1.0,
			PositionType: pb.PositionType_POSITION_TYPE_TICKS_COUNT,
		}))
}

func newEncoder() encoder.Encoder {
	e := &inject.Encoder{}
	e.PositionFunc = func(ctx context.Context,
		positionType encoder.PositionType,
		extra map[string]interface{},
	) (float64, encoder.PositionType, error) {
		return 1.0, encoder.PositionTypeTicks, nil
	}
	return e
}
