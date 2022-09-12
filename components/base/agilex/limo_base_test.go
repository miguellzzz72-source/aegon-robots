package limo

import (
	"context"
	"testing"

	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/components/motor/fake"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/rlog"
	"go.aegonrobots.com/rdk/testutils/inject"
)

func TestLimoBaseConstructor(t *testing.T) {
	ctx := context.Background()

	fakeRobot := &inject.Robot{}
	fakeRobot.ResourceByNameFunc = func(name resource.Name) (interface{}, error) {
		return &fake.Motor{}, nil
	}

	c := make(chan []uint8, 100)

	_, err := CreateLimoBase(context.Background(), &Config{}, rlog.Logger)
	test.That(t, err, test.ShouldNotBeNil)

	cfg := &Config{
		DriveMode: "ackermann",
		TestChan:  c,
	}

	baseBase, err := CreateLimoBase(context.Background(), cfg, rlog.Logger)
	test.That(t, err, test.ShouldBeNil)
	base, ok := baseBase.(*limoBase)
	test.That(t, ok, test.ShouldBeTrue)
	width, _ := base.GetWidth(ctx)
	test.That(t, width, test.ShouldEqual, 172)
	base.Close(ctx)
}
