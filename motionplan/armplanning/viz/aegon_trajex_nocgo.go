//go:build windows || no_cgo || !aegon_rdk_cgo_have_cxx20_rt

package viz

import (
	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/motionplan"
	"go.aegonrobots.com/rdk/referenceframe"
)

// timeTrajectory times trajectory for playback. Without cgo there is no trajex, so it always paces
// by opts.FramePeriod.
func timeTrajectory(
	fs *referenceframe.FrameSystem, trajectory motionplan.Trajectory, opts Options, _ logging.Logger,
) ([]pvat, error) {
	return periodTimeTrajectory(fs, trajectory, opts.FramePeriod)
}
