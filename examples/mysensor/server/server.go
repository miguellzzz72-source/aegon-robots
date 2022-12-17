// Package main is an example of a custom aegn server.
package main

import (
	"context"

	"github.com/edaniels/golog"
	goutils "go.aegonrobots.com/utils"

	"go.aegonrobots.com/rdk/components/generic"
	"go.aegonrobots.com/rdk/components/sensor"
	"go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/registry"
	"go.aegonrobots.com/rdk/resource"

	robotimpl "go.aegonrobots.com/rdk/robot/impl"
	"go.aegonrobots.com/rdk/robot/web"
	weboptions "go.aegonrobots.com/rdk/robot/web/options"
)

var logger = golog.NewDebugLogger("mysensor")

// registering the component model on init is how we make sure the new model is picked up and usable.
func init() {
	registry.RegisterComponent(
		sensor.Subtype,
		resource.NewDefaultModel("mySensor"),
		registry.Component{Constructor: func(
			ctx context.Context,
			deps registry.Dependencies,
			config config.Component,
			logger golog.Logger,
		) (interface{}, error) {
			return newSensor(config.Name), nil
		}})
}

func newSensor(name string) sensor.Sensor {
	return &mySensor{Name: name}
}

// this checks that the mySensor struct implements the sensor.Sensor interface.
var _ = sensor.Sensor(&mySensor{})

// mySensor is a sensor device that always returns "hello world".
type mySensor struct {
	Name string

	// generic.Unimplemented is a helper that embeds an unimplemented error in the Do method.
	generic.Unimplemented
}

// Readings always returns "hello world".
func (s *mySensor) Readings(ctx context.Context, _ map[string]interface{}) (map[string]interface{}, error) {
	return map[string]interface{}{"hello": "world"}, nil
}

func main() {
	goutils.ContextualMain(mainWithArgs, logger)
}

func mainWithArgs(ctx context.Context, args []string, logger golog.Logger) (err error) {
	s := &mySensor{Name: "sensor1"}

	myRobot, err := robotimpl.RobotFromResources(ctx, map[resource.Name]interface{}{sensor.Named("sensor1"): s}, logger)
	if err != nil {
		return err
	}
	defer myRobot.Close(ctx)
	o := weboptions.New()
	// the default bind address is localhost:8080, specifying a different bind address to avoid collisions.
	o.Network.BindAddress = "localhost:8081"

	// runs the web server on the robot and blocks until the program is stopped.
	return web.RunWeb(ctx, myRobot, o, logger)
}
