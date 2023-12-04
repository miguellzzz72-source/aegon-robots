// Package pi5 implements a raspberry pi 5 board.
package pi5

import (
	"github.com/pkg/errors"
	"periph.io/x/host/v3"

	"go.aegonrobots.com/rdk/components/board/genericlinux"
	"go.aegonrobots.com/rdk/logging"
)

const modelName = "pi5"

func init() {
	if _, err := host.Init(); err != nil {
		logging.Global().Debugw("error initializing host", "error", err)
	}

	gpioMappings, err := genericlinux.GetGPIOBoardMappings(modelName, boardInfoMappings)
	var noBoardErr genericlinux.NoBoardFoundError
	if errors.As(err, &noBoardErr) {
		logging.Global().Debugw("error getting pi5 GPIO board mapping", "error", err)
	}

	genericlinux.RegisterBoard(modelName, gpioMappings)
}
