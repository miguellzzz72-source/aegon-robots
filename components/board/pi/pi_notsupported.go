//go:build !(linux && (arm64 || arm) && !no_pigpio)

package pi

import (
	"context"

	"github.com/pkg/errors"

	"go.aegonrobots.com/rdk/components/board"
	"go.aegonrobots.com/rdk/components/board/genericlinux"
	picommon "go.aegonrobots.com/rdk/components/board/pi/common"
	"go.aegonrobots.com/rdk/components/servo"
	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/resource"
)

// init registers a failing pi board since this can only be compiled on non-pi systems.
func init() {
	resource.RegisterComponent(
		board.API,
		picommon.Model,
		resource.Registration[board.Board, *genericlinux.Config]{Constructor: func(
			ctx context.Context,
			deps resource.Dependencies,
			conf resource.Config,
			logger logging.Logger,
		) (board.Board, error) {
			return nil, errors.New("not running on a pi")
		}})
	resource.RegisterComponent(
		servo.API,
		picommon.Model,
		resource.Registration[servo.Servo, *picommon.ServoConfig]{
			Constructor: func(
				ctx context.Context,
				deps resource.Dependencies,
				conf resource.Config,
				logger logging.Logger,
			) (servo.Servo, error) {
				return nil, errors.New("not running on a pi")
			},
		},
	)
}
