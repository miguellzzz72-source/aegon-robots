//go:build !linux
// +build !linux

package gamepad

import (
	"context"

	"github.com/go-errors/errors"

	"github.com/edaniels/golog"

	"go.aegonrobots.com/core/component/input"
	"go.aegonrobots.com/core/config"
	"go.aegonrobots.com/core/registry"
	"go.aegonrobots.com/core/robot"
)

const modelname = "gamepad"

func init() {
	registry.RegisterComponent(input.Subtype, modelname, registry.Component{
		Constructor: func(ctx context.Context, r robot.Robot, config config.Component, logger golog.Logger) (interface{}, error) {
			return nil, errors.New("gamepad input currently only supported on linux")
		}})
}
