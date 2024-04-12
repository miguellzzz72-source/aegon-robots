// Package robotimpltest contains utilities for testing robotimpl functionality
package robotimpltest

import (
	"context"
	"testing"

	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/robot"
	robotimpl "go.aegonrobots.com/rdk/robot/impl"
)

// LocalRobot returns a new robot with parts sourced from the given config, or fails the
// test if it cannot. It automatically closes itself after the test and all subtests
// complete.
func LocalRobot(
	t *testing.T,
	ctx context.Context,
	cfg *config.Config,
	logger logging.Logger,
) robot.LocalRobot {
	t.Helper()

	r, err := robotimpl.New(ctx, cfg, logger)
	test.That(t, err, test.ShouldBeNil)
	test.That(t, r, test.ShouldNotBeNil)
	t.Cleanup(func() {
		test.That(t, r.Close(ctx), test.ShouldBeNil)
	})
	return r
}
