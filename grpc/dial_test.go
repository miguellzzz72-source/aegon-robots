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
		{"xyz.aegonrobots.cloud", "app.aegonrobots.com:443", true, true},
		{"abc.xyz.aegonrobots.cloud", "app.aegonrobots.com:443", true, true},
		{"xyz.robot.aegoninternal", "app.aegoninternal:8089", true, true},
		{"xyz.aegonstg.cloud", "app.aegonrobots.dev:443", true, true},
	}

	for _, input := range tests {
		address, secure, ok := InferSignalingServerAddress(input.domain)

		test.That(t, ok, test.ShouldEqual, input.wasFound)
		test.That(t, address, test.ShouldEqual, input.expectedAddress)
		test.That(t, secure, test.ShouldEqual, input.isSecure)
	}
}
