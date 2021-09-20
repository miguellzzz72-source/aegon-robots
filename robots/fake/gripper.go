package fake

import (
	"context"

	"github.com/edaniels/golog"

	"go.aegonrobots.com/core/config"
	"go.aegonrobots.com/core/gripper"
	"go.aegonrobots.com/core/referenceframe"
	"go.aegonrobots.com/core/registry"
	"go.aegonrobots.com/core/robot"

	"github.com/golang/geo/r3"
)

func init() {
	registry.RegisterGripper(ModelName, registry.Gripper{
		Constructor: func(ctx context.Context, r robot.Robot, config config.Component, logger golog.Logger) (gripper.Gripper, error) {
			return &Gripper{Name: config.Name}, nil
		},
		Frame: func(name string) (referenceframe.Frame, error) {
			return referenceframe.FrameFromPoint(name, r3.Vector{0, 0, 200})
		},
	})
}

// Gripper is a fake gripper that can simply read and set properties.
type Gripper struct {
	Name string
}

// Open does nothing.
func (g *Gripper) Open(ctx context.Context) error {
	return nil
}

// Close does nothing.
func (g *Gripper) Close() error {
	return nil
}

// Grab does nothing.
func (g *Gripper) Grab(ctx context.Context) (bool, error) {
	return false, nil
}
