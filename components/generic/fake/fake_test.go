package fake

import (
	"context"
	"testing"

	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/components/generic"
	"go.aegonrobots.com/rdk/logging"
)

func TestDoCommand(t *testing.T) {
	ctx := context.Background()
	logger := logging.NewTestLogger(t)

	gen := newGeneric(generic.Named("foo"), logger)
	cmd := map[string]interface{}{"bar": "baz"}
	resp, err := gen.DoCommand(ctx, cmd)
	test.That(t, err, test.ShouldBeNil)
	test.That(t, resp, test.ShouldResemble, cmd)
}
