package button_test

import (
	"context"
	"testing"
	"time"

	button "go.aegonrobots.com/rdk/components/button"
	datatu "go.aegonrobots.com/rdk/data/testutils"
	"go.aegonrobots.com/rdk/testutils/inject"
)

const (
	componentName   = "button"
	captureInterval = time.Millisecond
)

var doCommandMap = map[string]any{"readings": "random-test"}

func TestDoCommandCollector(t *testing.T) {
	datatu.TestDoCommandCollector(t, datatu.DoCommandTestConfig{
		ComponentName:   componentName,
		CaptureInterval: captureInterval,
		DoCommandMap:    doCommandMap,
		Collector:       button.NewDoCommandCollector,
		ResourceFactory: func() interface{} { return newButton() },
	})
}

func newButton() button.Button {
	b := &inject.Button{}
	b.DoFunc = func(ctx context.Context, cmd map[string]interface{}) (map[string]interface{}, error) {
		return doCommandMap, nil
	}
	return b
}

func TestGetWorldPoseCollector(t *testing.T) {
	datatu.TestGetWorldPoseCollector(t, datatu.GetWorldPoseTestConfig{
		ComponentName:   componentName,
		CaptureInterval: captureInterval,
		Collector:       button.NewGetWorldPoseCollector,
		ResourceFactory: func() interface{} { return newButton() },
	})
}
