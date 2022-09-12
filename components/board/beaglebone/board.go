// Package beaglebone implements a beaglebone based board.
package beaglebone

import (
	"github.com/pkg/errors"
	"periph.io/x/host/v3"

	"go.aegonrobots.com/rdk/components/board/commonsysfs"
	"go.aegonrobots.com/rdk/rlog"
)

const modelName = "beaglebone"

func init() {
	if _, err := host.Init(); err != nil {
		rlog.Logger.Debugw("error initializing host", "error", err)
	}

	gpioMappings, err := commonsysfs.GetGPIOBoardMappings(modelName, boardInfoMappings)
	var noBoardErr commonsysfs.NoBoardFoundError
	if errors.As(err, &noBoardErr) {
		rlog.Logger.Debugw("error getting beaglebone GPIO board mapping", "error", err)
	}

	commonsysfs.RegisterBoard(modelName, gpioMappings)
}
