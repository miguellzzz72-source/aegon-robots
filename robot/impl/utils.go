package robotimpl

import (
	"context"
	"testing"

	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/robot"
	"go.aegonrobots.com/rdk/testutils"
)

func setupLocalRobot(
	t *testing.T,
	ctx context.Context,
	cfg *config.Config,
	logger logging.Logger,
	opts ...Option,
) robot.LocalRobot {
	t.Helper()

	// use a temporary home directory so that it doesn't collide with
	// the user's/other tests' aegn home directory
	var rOpts []Option
	rOpts = append(rOpts, opts...)
	rOpts = append(rOpts, WithAegonHomeDir(t.TempDir()))
	r, err := New(ctx, cfg, logger, rOpts...)
	test.That(t, err, test.ShouldBeNil)
	t.Cleanup(func() {
		test.That(t, r.Close(ctx), test.ShouldBeNil)
		// Wait for reconfigureWorkers here because localRobot.Close does not.
		lRobot, ok := r.(*localRobot)
		test.That(t, ok, test.ShouldBeTrue)
		lRobot.reconfigureWorkers.Wait()
	})
	return r
}

func verifyReachableResourceNames(tb testing.TB, r robot.LocalRobot, expected []resource.Name) {
	tb.Helper()

	lRobot, ok := r.(*localRobot)
	test.That(tb, ok, test.ShouldBeTrue)

	reachable := lRobot.manager.reachableResourceNames()
	testutils.VerifySameResourceNames(tb, reachable, expected)
}
