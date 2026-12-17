package baseremotecontrol_test

import (
	"context"
	"testing"
	"time"

	datatu "go.aegonrobots.com/rdk/data/testutils"
	baseremotecontrol "go.aegonrobots.com/rdk/services/baseremotecontrol"
	"go.aegonrobots.com/rdk/testutils/inject"
)

const (
	componentName   = "base_remote_control"
	captureInterval = time.Millisecond
)

var doCommandMap = map[string]any{"readings": "random-test"}

func TestDoCommandCollector(t *testing.T) {
	datatu.TestDoCommandCollector(t, datatu.DoCommandTestConfig{
		ComponentName:   componentName,
		CaptureInterval: captureInterval,
		DoCommandMap:    doCommandMap,
		Collector:       baseremotecontrol.NewDoCommandCollector,
		ResourceFactory: func() interface{} { return newBaseRemoteControl() },
	})
}

func newBaseRemoteControl() baseremotecontrol.Service {
	b := &inject.BaseRemoteControlService{}
	b.DoCommandFunc = func(ctx context.Context, cmd map[string]interface{}) (map[string]interface{}, error) {
		return doCommandMap, nil
	}
	return b
}
