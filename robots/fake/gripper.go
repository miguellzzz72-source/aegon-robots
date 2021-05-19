package fake

import (
	"context"
	"fmt"

	"github.com/edaniels/golog"

	"go.aegonrobots.com/core/config"
	"go.aegonrobots.com/core/gripper"
	"go.aegonrobots.com/core/registry"
	"go.aegonrobots.com/core/rlog"
	"go.aegonrobots.com/core/robot"
)

func init() {
	registry.RegisterGripper(ModelName, func(ctx context.Context, r robot.Robot, config config.Component, logger golog.Logger) (gripper.Gripper, error) {
		return &Gripper{Name: config.Name}, nil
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

// Reconfigure replaces this gripper with the given gripper.
func (g *Gripper) Reconfigure(newGripper gripper.Gripper) {
	actual, ok := newGripper.(*Gripper)
	if !ok {
		panic(fmt.Errorf("expected new gripper to be %T but got %T", actual, newGripper))
	}
	if err := g.Close(); err != nil {
		rlog.Logger.Errorw("error closing old", "error", err)
	}
	*g = *actual
}
