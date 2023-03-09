// Package main shows a simple server with a fake arm.
package main

import (
	"context"

	"github.com/edaniels/golog"
	"github.com/edaniels/gostream/codec/x264"
	"go.aegonrobots.com/utils"

	"go.aegonrobots.com/rdk/components/arm"
	"go.aegonrobots.com/rdk/components/arm/fake"
	"go.aegonrobots.com/rdk/config"
	"go.aegonrobots.com/rdk/resource"
	robotimpl "go.aegonrobots.com/rdk/robot/impl"
	"go.aegonrobots.com/rdk/robot/web"
	"go.aegonrobots.com/rdk/testutils/inject"
)

var logger = golog.NewDebugLogger("simpleserver")

func main() {
	utils.ContextualMain(mainWithArgs, logger)
}

func mainWithArgs(ctx context.Context, args []string, logger golog.Logger) error {
	arm1Name := arm.Named("arm1")
	cfg := config.Component{
		Name:  arm1Name.Name,
		Model: resource.NewDefaultModel("ur5e"),
		ConvertedAttributes: &fake.AttrConfig{
			ArmModel: "ur5e",
		},
	}
	arm1, err := fake.NewArm(&inject.Robot{}, cfg, logger)
	if err != nil {
		return err
	}
	myRobot, err := robotimpl.RobotFromResources(
		ctx,
		map[resource.Name]interface{}{
			arm1Name: arm1,
		},
		logger,
		robotimpl.WithWebOptions(web.WithStreamConfig(x264.DefaultStreamConfig)),
	)
	if err != nil {
		return err
	}
	defer myRobot.Close(ctx)

	<-ctx.Done()
	return nil
}
