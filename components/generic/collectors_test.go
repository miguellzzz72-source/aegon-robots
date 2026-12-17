package generic_test

import (
	"context"
	"testing"
	"time"

	generic "go.aegonrobots.com/rdk/components/generic"
	datatu "go.aegonrobots.com/rdk/data/testutils"
	"go.aegonrobots.com/rdk/testutils/inject"
)

const (
	componentName   = "generic"
	captureInterval = time.Millisecond
)

var doCommandMap = map[string]any{"readings": "random-test"}

func TestDoCommandCollector(t *testing.T) {
	datatu.TestDoCommandCollector(t, datatu.DoCommandTestConfig{
		ComponentName:   componentName,
		CaptureInterval: captureInterval,
		DoCommandMap:    doCommandMap,
		Collector:       generic.NewDoCommandCollector,
		ResourceFactory: func() interface{} { return newResource() },
	})
}

func newResource() generic.Resource {
	g := &inject.GenericComponent{}
	g.DoFunc = func(ctx context.Context, cmd map[string]interface{}) (map[string]interface{}, error) {
		return doCommandMap, nil
	}
	return g
}

func TestGetWorldPoseCollector(t *testing.T) {
	datatu.TestGetWorldPoseCollector(t, datatu.GetWorldPoseTestConfig{
		ComponentName:   componentName,
		CaptureInterval: captureInterval,
		Collector:       generic.NewGetWorldPoseCollector,
		ResourceFactory: func() interface{} { return newResource() },
	})
}
