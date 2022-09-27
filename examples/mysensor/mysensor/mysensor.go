// Package mysensor implements a custom sensor.
package mysensor

import (
	"context"

	"github.com/edaniels/golog"

	"go.aegonrobots.com/rdk/components/generic"
	"go.aegonrobots.com/rdk/components/sensor"
	"go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/registry"
)

// registering the component model on init is how we make sure the new model is picked up and usable.
func init() {
	registry.RegisterComponent(
		sensor.Subtype,
		"mySensor",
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
func (s *mySensor) Readings(ctx context.Context) (map[string]interface{}, error) {
	return map[string]interface{}{"hello": "world"}, nil
}
