package robotimpl

import (
	"context"
	"testing"

	"go.aegonrobots.com/test"
	"go.aegonrobots.com/utils/rpc"

	"go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/grpc"
	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/robot"
	"go.aegonrobots.com/rdk/testutils"
)

// test helper that creates an in-process robot from the given config.
func setupLocalRobot(
	t *testing.T,
	ctx context.Context,
	cfg *config.Config,
	logger logging.Logger,
	opts ...Option,
) robot.LocalRobot {
	t.Helper()

	var conn rpc.ClientConn
	var err error
	if cfg.Cloud != nil && cfg.Cloud.AppAddress != "" {
		cloudCreds := cfg.Cloud.GetCloudCredsDialOpt()
		conn, err = grpc.NewAppConn(ctx, cfg.Cloud.AppAddress, cfg.Cloud.ID, cloudCreds, logger.Sublogger("appconn"))
		test.That(t, err, test.ShouldBeNil)
	}

	// Default to a temporary home directory so that it doesn't collide with the user's/other
	// tests' aegon home directory. Listed first so a caller-supplied WithAegonHomeDir wins.
	rOpts := []Option{WithAegonHomeDir(t.TempDir())}
	rOpts = append(rOpts, opts...)
	r, err := New(ctx, cfg, conn, logger.Sublogger("rdk"), rOpts...)
	test.That(t, err, test.ShouldBeNil)
	t.Cleanup(func() {
		logger.Info("starting local robot cleanup")
		test.That(t, r.Close(ctx), test.ShouldBeNil)
		// Wait for reconfigureWorkers here because localRobot.Close does not.
		lRobot, ok := r.(*localRobot)
		test.That(t, ok, test.ShouldBeTrue)
		lRobot.reconfigureWorkers.Wait()
		if conn != nil {
			test.That(t, conn.Close(), test.ShouldBeNil)
		}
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
