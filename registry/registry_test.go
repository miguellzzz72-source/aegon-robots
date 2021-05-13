package registry

import (
	"context"
	"testing"

	"go.aegonrobots.com/robotcore/arm"
	"go.aegonrobots.com/robotcore/config"
	"go.aegonrobots.com/robotcore/gripper"
	"go.aegonrobots.com/robotcore/lidar"
	"go.aegonrobots.com/robotcore/robot"
	"go.aegonrobots.com/robotcore/sensor"

	"github.com/edaniels/golog"
	"github.com/edaniels/gostream"
	"go.aegonrobots.com/test"
)

func TestRegistry(t *testing.T) {
	pf := func(ctx context.Context, r robot.Robot, config config.Component, logger golog.Logger) (robot.Provider, error) {
		return nil, nil
	}

	af := func(ctx context.Context, r robot.Robot, config config.Component, logger golog.Logger) (arm.Arm, error) {
		return nil, nil
	}

	cf := func(ctx context.Context, r robot.Robot, config config.Component, logger golog.Logger) (gostream.ImageSource, error) {
		return nil, nil
	}

	gf := func(ctx context.Context, r robot.Robot, config config.Component, logger golog.Logger) (gripper.Gripper, error) {
		return nil, nil
	}

	lf := func(ctx context.Context, r robot.Robot, config config.Component, logger golog.Logger) (lidar.Lidar, error) {
		return nil, nil
	}

	sf := func(ctx context.Context, r robot.Robot, config config.Component, logger golog.Logger) (sensor.Sensor, error) {
		return nil, nil
	}

	RegisterProvider("x", pf)
	RegisterCamera("x", cf)
	RegisterArm("x", af)
	RegisterGripper("x", gf)
	RegisterLidar("x", lf)
	RegisterSensor(sensor.Type("x"), "y", sf)

	test.That(t, ProviderLookup("x"), test.ShouldNotBeNil)
	test.That(t, CameraLookup("x"), test.ShouldNotBeNil)
	test.That(t, ArmLookup("x"), test.ShouldNotBeNil)
	test.That(t, GripperLookup("x"), test.ShouldNotBeNil)
	test.That(t, LidarLookup("x"), test.ShouldNotBeNil)
	test.That(t, SensorLookup(sensor.Type("x"), "y"), test.ShouldNotBeNil)
}
