package posetracker_test

import (
	"context"
	"testing"
	"time"

	posetracker "go.aegonrobots.com/rdk/components/posetracker"
	datatu "go.aegonrobots.com/rdk/data/testutils"
	"go.aegonrobots.com/rdk/testutils/inject"
)

const (
	componentName   = "posetracker"
	captureInterval = time.Millisecond
)

var doCommandMap = map[string]any{"readings": "random-test"}

func TestDoCommandCollector(t *testing.T) {
	datatu.TestDoCommandCollector(t, datatu.DoCommandTestConfig{
		ComponentName:   componentName,
		CaptureInterval: captureInterval,
		DoCommandMap:    doCommandMap,
		Collector:       posetracker.NewDoCommandCollector,
		ResourceFactory: func() interface{} { return newPoseTracker() },
	})
}

func newPoseTracker() posetracker.PoseTracker {
	p := &inject.PoseTracker{}
	p.DoFunc = func(ctx context.Context, cmd map[string]interface{}) (map[string]interface{}, error) {
		return doCommandMap, nil
	}
	return p
}

func TestGetWorldPoseCollector(t *testing.T) {
	datatu.TestGetWorldPoseCollector(t, datatu.GetWorldPoseTestConfig{
		ComponentName:   componentName,
		CaptureInterval: captureInterval,
		Collector:       posetracker.NewGetWorldPoseCollector,
		ResourceFactory: func() interface{} { return newPoseTracker() },
	})
}
