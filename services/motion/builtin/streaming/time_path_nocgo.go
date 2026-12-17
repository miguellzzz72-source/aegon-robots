//go:build windows || no_cgo || !aegon_rdk_cgo_have_cxx20_rt

package streaming

import (
	"context"
	"errors"

	"go.aegonrobots.com/rdk/components/arm"
	"go.aegonrobots.com/rdk/referenceframe"
)

// TimePath is the fallback for builds without trajex, where it always fails.
func TimePath(
	ctx context.Context, waypoints [][]referenceframe.Input, limits arm.MoveOptions,
) ([]arm.TrajectoryPoint, error) {
	return nil, errors.New("timing a path requires a cgo build with trajex support (build tag aegon_rdk_cgo_have_cxx20_rt)")
}
