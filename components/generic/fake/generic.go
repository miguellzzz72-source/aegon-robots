// Package fake implements a fake Generic component.
package fake

import (
	"context"

	"github.com/edaniels/golog"

	"go.aegonrobots.com/rdk/components/generic"
	"go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/registry"
	"go.aegonrobots.com/rdk/resource"
)

func init() {
	registry.RegisterComponent(
		generic.Subtype,
		resource.NewDefaultModel("fake"),
		registry.Component{Constructor: func(
			ctx context.Context,
			deps registry.Dependencies,
			config config.Component,
			logger golog.Logger,
		) (interface{}, error) {
			return newGeneric(config.Name), nil
		}})
}

func newGeneric(name string) generic.Generic {
	return &Generic{Name: name}
}

// Generic is a fake Generic device that always echos inputs back to the caller.
type Generic struct {
	Name string
	generic.Echo
}
