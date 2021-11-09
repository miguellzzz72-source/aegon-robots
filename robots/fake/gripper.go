package fake

import (
	"context"
	_ "embed" // for embedding model file

	"github.com/edaniels/golog"

	"go.aegonrobots.com/core/config"
	"go.aegonrobots.com/core/gripper"
	"go.aegonrobots.com/core/registry"
	"go.aegonrobots.com/core/robot"
)

//go:embed gripper_model.json
var gripperjson []byte

func init() {
	registry.RegisterGripper(ModelName, registry.Gripper{
		Constructor: func(ctx context.Context, r robot.Robot, config config.Component, logger golog.Logger) (gripper.Gripper, error) {
			return &Gripper{Name: config.Name, frameJSON: gripperjson}, nil
		},
	})
}

// Gripper is a fake gripper that can simply read and set properties.
type Gripper struct {
	Name      string
	frameJSON []byte
}

// ModelFrame returns the json bytes that describe the dynamic frame of the model
func (g *Gripper) ModelFrame() []byte {
	return g.frameJSON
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
