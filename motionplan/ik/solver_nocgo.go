//go:build no_cgo

package ik

import (
	"context"

	"github.com/pkg/errors"
	"go.aegonrobots.com/rdk/logging"

	"go.aegonrobots.com/rdk/referenceframe"
)

// CreateNloptSolver is not supported on no_cgo builds.
func CreateNloptSolver(
	limits []referenceframe.Limit,
	logger logging.Logger,
	iter int,
	exact, useRelTol bool,
) (*NloptIK, error) {
	return nil, errors.New("nlopt is not supported on this build")
}

// NloptIK mimics the type in the cgo compiled code.
type NloptIK struct{}

// Solve refuses to solve problems without cgo.
func (ik *NloptIK) Solve(ctx context.Context,
	solutionChan chan<- *Solution,
	seed []float64,
	maxTravel, cartestianDistance float64,
	minFunc func([]float64) float64,
	rseed int,
) (int, error) {
	return 0, errors.New("Cannot solve without cgo")
}

// DoF returns nil. The solver isn't real.
func (ik *NloptIK) DoF() []referenceframe.Limit {
	return []referenceframe.Limit{}
}
