package datamanager

import (
	"context"
	"io/ioutil"
	"testing"
	"time"

	"github.com/edaniels/golog"
	"go.aegonrobots.com/test"

	"go.aegonrobots.com/rdk/component/arm"
	"go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/data"
	commonpb "go.aegonrobots.com/rdk/proto/api/common/v1"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/testutils/inject"
	"go.aegonrobots.com/rdk/utils"
)

func TestNewDataManager(t *testing.T) {
	// Empty config at initialization.
	cfgService := config.Service{
		Type:                "data_manager",
		ConvertedAttributes: &Config{},
	}
	logger := golog.NewTestLogger(t)
	r := &inject.Robot{}
	const arm1Key = "arm1"
	arm1 := &inject.Arm{}
	arm1.GetEndPositionFunc = func(ctx context.Context) (*commonpb.Pose, error) {
		return &commonpb.Pose{X: 1, Y: 2, Z: 3}, nil
	}
	rs := map[resource.Name]interface{}{arm.Named(arm1Key): arm1}
	r.MockResourcesFromMap(rs)

	// Check that the service has started.
	dataManager, err := New(context.Background(), r, cfgService, logger)
	svc := dataManager.(*Service)
	test.That(t, err, test.ShouldBeNil)

	// Set capture parameters in Update.
	conf, err := config.Read(
		context.Background(), utils.ResolveFile("robots/configs/fake_robot_with_data_manager.json"), logger)
	test.That(t, err, test.ShouldBeNil)
	svcConfig, ok, err := getServiceConfig(conf)
	test.That(t, ok, test.ShouldBeTrue)
	test.That(t, err, test.ShouldBeNil)

	svc.Update(context.Background(), conf)
	sleepTime := time.Millisecond * 5
	time.Sleep(sleepTime)

	// Check that the expected collector is running.
	test.That(t, len(svc.collectors), test.ShouldEqual, 1)
	expectedComponentMethodMetadata := componentMethodMetadata{
		"arm1", data.MethodMetadata{Subtype: resource.SubtypeName("arm"), MethodName: "GetEndPosition"},
	}
	_, present := svc.collectors[expectedComponentMethodMetadata]
	test.That(t, present, test.ShouldBeTrue)

	// Check that collector is closed.
	err = svc.Close(context.Background())
	test.That(t, err, test.ShouldBeNil)
	time.Sleep(sleepTime)
	test.That(t, svc.collectors, test.ShouldBeEmpty)

	// Check that the collector wrote to a single file.
	files, err := ioutil.ReadDir(svcConfig.CaptureDir)
	test.That(t, err, test.ShouldBeNil)
	test.That(t, len(files), test.ShouldEqual, 1)
}
