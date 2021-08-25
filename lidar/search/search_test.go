//go:build !linux && !darwin
// +build !linux,!darwin

package search

import (
	"testing"

	"go.aegonrobots.com/test"
)

func TestDevices(t *testing.T) {
	test.That(t, Devices(), test.ShouldBeEmpty)
}
