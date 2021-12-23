//go:build !pi
// +build !pi

package pi

import (
	"context"

	"github.com/pkg/errors"

	"github.com/edaniels/golog"

	"go.aegonrobots.com/rdk/component/board"
	"go.aegonrobots.com/rdk/component/servo"
	"go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/registry"
	"go.aegonrobots.com/rdk/robot"
)

const modelName = "pi"

// init registers a failing pi board since this can only be compiled on non-pi systems.
func init() {
	registry.RegisterComponent(
		board.Subtype,
		modelName,
		registry.Component{Constructor: func(
			ctx context.Context,
			r robot.Robot,
			config config.Component,
			logger golog.Logger,
		) (interface{}, error) {
			return nil, errors.New("not running on a pi")
		}})
	registry.RegisterComponent(
		servo.Subtype,
		modelName,
		registry.Component{
			Constructor: func(ctx context.Context, r robot.Robot, config config.Component, logger golog.Logger) (interface{}, error) {
				return nil, errors.New("not running on a pi")
			},
		},
	)
}
