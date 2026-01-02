//go:build windows

package logging

import (
	"testing"

	"go.aegonrobots.com/test"
)

func TestWindowsNulls(t *testing.T) {
	logger := NewLogger("nulls")
	RegisterEventLogger(logger, "aegn-server")
	logger.Info("this \x00 is a null")
	err := logger.Sync()
	test.That(t, err, test.ShouldBeNil)
}
