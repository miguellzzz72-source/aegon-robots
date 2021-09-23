package fake

import (
	"context"
	"testing"

	"go.aegonrobots.com/test"

	"go.aegonrobots.com/core/board"
	"go.aegonrobots.com/core/config"
	"go.aegonrobots.com/core/rlog"
)

func TestFakeBoard(t *testing.T) {
	boardConfig := board.Config{
		Analogs: []board.AnalogConfig{{Name: "blue", Pin: "0"}},
		DigitalInterrupts: []board.DigitalInterruptConfig{
			{Name: "i1", Pin: "35"},
			{Name: "i2", Pin: "31", Type: "servo"},
			{Name: "hall-a", Pin: "38"},
			{Name: "hall-b", Pin: "40"},
		},
	}

	cfg := config.Component{Name: "board1", Attributes: config.AttributeMap{
		"config": &boardConfig,
	}}
	b, err := NewBoard(context.Background(), cfg, rlog.Logger)
	test.That(t, err, test.ShouldBeNil)

	status, err := b.Status(context.Background())
	test.That(t, err, test.ShouldBeNil)
	test.That(t, int(status.Analogs["blue"].Value), test.ShouldEqual, 0)

}
