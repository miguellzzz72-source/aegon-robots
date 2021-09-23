//go:build !pi
// +build !pi

package detector

import (
	"context"

	"github.com/go-errors/errors"

	"github.com/edaniels/golog"

	"go.aegonrobots.com/core/board"
	"go.aegonrobots.com/core/config"
	"go.aegonrobots.com/core/registry"
	"go.aegonrobots.com/core/robot"
)

const modelName = "pi"

// init registers a failing pi board since this can only be compiled on non-pi systems.
func init() {
	registry.RegisterBoard(modelName, registry.Board{Constructor: func(ctx context.Context, r robot.Robot, config config.Component, logger golog.Logger) (board.Board, error) {
		return nil, errors.New("not running on a pi")
	}})
}
