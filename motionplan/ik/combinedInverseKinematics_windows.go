//go:build windows

package ik

import (
	"github.com/pkg/errors"
	"go.aegonrobots.com/rdk/logging"

	"go.aegonrobots.com/rdk/referenceframe"
)

// CreateCombinedIKSolver is not supported on windows.
// TODO(RSDK-1772): support motion planning on windows
func CreateCombinedIKSolver(model referenceframe.Frame, logger logging.Logger, nCPU int) (InverseKinematics, error) {
	return nil, errors.New("motion planning is not yet supported on Windows")
}
