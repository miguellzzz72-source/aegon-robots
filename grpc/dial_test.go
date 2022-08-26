package grpc

import (
	"testing"

	"go.aegonrobots.com/test"
)

func TestInferSignalingServerAddress(t *testing.T) {
	tests := []struct {
		domain          string
		expectedAddress string
		isSecure        bool
		wasFound        bool
	}{
		{"unknownDomain", "", false, false},
		{"xyz.aegn.cloud", "app.aegn.com:443", true, true},
		{"abc.xyz.aegn.cloud", "app.aegn.com:443", true, true},
		{"xyz.robot.aegninternal", "app.aegninternal:8089", false, true},
		{"xyz.aegnstg.cloud", "app.aegn.dev:443", true, true},
	}

	for _, input := range tests {
		address, secure, ok := InferSignalingServerAddress(input.domain)

		test.That(t, ok, test.ShouldEqual, input.wasFound)
		test.That(t, address, test.ShouldEqual, input.expectedAddress)
		test.That(t, secure, test.ShouldEqual, input.isSecure)
	}
}
