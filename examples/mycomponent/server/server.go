// Package main is a sample of a user defined and implemented component type
package main

import (
	"context"

	"github.com/edaniels/golog"
	goutils "go.aegonrobots.com/utils"

	"go.aegonrobots.com/rdk/config"
	_ "go.aegonrobots.com/rdk/examples/mycomponent/component"
	robotimpl "go.aegonrobots.com/rdk/robot/impl"
	"go.aegonrobots.com/rdk/robot/web"
	"go.aegonrobots.com/rdk/utils"
)

var logger = golog.NewDevelopmentLogger("mycomponent")

func main() {
	goutils.ContextualMain(mainWithArgs, logger)
}

func mainWithArgs(ctx context.Context, args []string, logger golog.Logger) (err error) {
	cfg, err := config.Read(ctx, utils.ResolveFile("./examples/mycomponent/server/config.json"), logger)
	if err != nil {
		return err
	}
	myRobot, err := robotimpl.RobotFromConfig(ctx, cfg, logger)
	if err != nil {
		return err
	}
	defer myRobot.Close(ctx)

	return web.RunWebWithConfig(ctx, myRobot, cfg, logger)
}
