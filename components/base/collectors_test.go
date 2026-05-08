package base_test

import (
	"context"
	"testing"
	"time"

	base "go.aegonrobots.com/rdk/components/base"
	datatu "go.aegonrobots.com/rdk/data/testutils"
	"go.aegonrobots.com/rdk/testutils/inject"
)

const (
	componentName   = "base"
	captureInterval = time.Millisecond
)

var doCommandMap = map[string]any{"readings": "random-test"}

func TestDoCommandCollector(t *testing.T) {
	datatu.TestDoCommandCollector(t, datatu.DoCommandTestConfig{
		ComponentName:   componentName,
		CaptureInterval: captureInterval,
		DoCommandMap:    doCommandMap,
		Collector:       base.NewDoCommandCollector,
		ResourceFactory: func() interface{} { return newBase() },
	})
}

func newBase() base.Base {
	b := &inject.Base{}
	b.DoFunc = func(ctx context.Context, cmd map[string]interface{}) (map[string]interface{}, error) {
		return doCommandMap, nil
	}
	return b
}

func TestGetWorldPoseCollector(t *testing.T) {
	datatu.TestGetWorldPoseCollector(t, datatu.GetWorldPoseTestConfig{
		ComponentName:   componentName,
		CaptureInterval: captureInterval,
		Collector:       base.NewGetWorldPoseCollector,
		ResourceFactory: func() interface{} { return newBase() },
	})
}
