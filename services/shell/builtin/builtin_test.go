package builtin

import (
	"context"
	"testing"

	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/services/shell"
	rutils "go.aegonrobots.com/rdk/utils"
)

func TestDoCommand(t *testing.T) {
	svc, err := NewBuiltIn(shell.Named("shell1"), logging.NewTestLogger(t))
	test.That(t, err, test.ShouldBeNil)

	resp, err := svc.DoCommand(context.Background(), map[string]interface{}{shell.GetAegonHomeCommand: true})
	test.That(t, err, test.ShouldBeNil)
	test.That(t, resp[shell.AegonHomeKey], test.ShouldEqual, rutils.AegonDotDir)

	_, err = svc.DoCommand(context.Background(), map[string]interface{}{"something_else": true})
	test.That(t, err, test.ShouldBeError, resource.ErrDoUnimplemented)
}
