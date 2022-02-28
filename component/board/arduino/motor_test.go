package arduino

import (
	"context"
	"testing"

	"github.com/edaniels/golog"
	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/component/motor"
	"go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/registry"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/testutils/inject"
	"go.aegonrobots.com/rdk/utils"
)

func TestArduinoMotorInit(t *testing.T) {
	logger := golog.NewTestLogger(t)
	motorReg := registry.ComponentLookup(motor.Subtype, "arduino")
	test.That(t, motorReg, test.ShouldNotBeNil)

	t.Run("initialization failure on config without board name", func(t *testing.T) {
		emptyConfig := config.Component{
			Model:               "arduino",
			SubType:             motor.Subtype.String(),
			ConvertedAttributes: &motor.Config{},
		}
		_robot := &inject.Robot{}
		_motor, err := motorReg.Constructor(
			context.Background(), _robot, emptyConfig, logger)
		test.That(t, err, test.ShouldNotBeNil)
		test.That(t, _motor, test.ShouldBeNil)
	})

	t.Run("initialization failure when unable to retrieve board", func(t *testing.T) {
		badBoardConfig := config.Component{
			Model:   "arduino",
			SubType: motor.Subtype.String(),
			ConvertedAttributes: &motor.Config{
				BoardName: "oops no board",
			},
		}
		_robot := &inject.Robot{}
		_robot.ResourceByNameFunc = func(name resource.Name) (interface{}, error) {
			return nil, utils.NewResourceNotFoundError(name)
		}
		_motor, err := motorReg.Constructor(
			context.Background(), _robot, badBoardConfig, logger)
		test.That(t, err, test.ShouldNotBeNil)
		test.That(t, _motor, test.ShouldBeNil)
	})

	t.Run("initialization failure when board is not an arduino", func(t *testing.T) {
		badBoardConfig := config.Component{
			Model:   "arduino",
			SubType: motor.Subtype.String(),
			ConvertedAttributes: &motor.Config{
				BoardName: "non-arduino",
			},
		}
		_robot := &inject.Robot{}
		_robot.ResourceByNameFunc = func(name resource.Name) (interface{}, error) {
			return &inject.Board{}, nil
		}
		_motor, err := motorReg.Constructor(
			context.Background(), _robot, badBoardConfig, logger)
		test.That(t, err, test.ShouldNotBeNil)
		test.That(t, _motor, test.ShouldBeNil)
	})
}
