//go:build !linux
// +build !linux

// Package gamepad implements a linux gamepad as an input controller.
package gamepad

import (
	"context"

	"github.com/pkg/errors"
	"go.aegonrobots.com/rdk/logging"

	"go.aegonrobots.com/rdk/components/input"
	"go.aegonrobots.com/rdk/resource"
)

var model = resource.DefaultModelFamily.WithModel("gamepad")

func init() {
	resource.RegisterComponent(input.API, model, resource.Registration[input.Controller, resource.NoNativeConfig]{
		Constructor: func(ctx context.Context, _ resource.Dependencies, conf resource.Config, logger logging.Logger) (input.Controller, error) {
			return nil, errors.New("gamepad input currently only supported on linux")
		},
	})
}
