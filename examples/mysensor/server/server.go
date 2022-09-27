// Package main is an example of a custom aegn server.
package main

import (
	"context"

	"github.com/edaniels/golog"
	goutils "go.aegonrobots.com/utils"

	"go.aegonrobots.com/rdk/config"
	// import the custom sensor package to register it properly
	_ "go.aegonrobots.com/rdk/examples/mysensor/mysensor"
	robotimpl "go.aegonrobots.com/rdk/robot/impl"
	"go.aegonrobots.com/rdk/robot/web"
	"go.aegonrobots.com/rdk/utils"
)

var logger = golog.NewDevelopmentLogger("mysensor")

func main() {
	goutils.ContextualMain(mainWithArgs, logger)
}

func mainWithArgs(ctx context.Context, args []string, logger golog.Logger) (err error) {
	// we set the config here, but it can also be a commandline argument if so desired.
	cfg, err := config.Read(ctx, utils.ResolveFile("./examples/mysensor/server/config.json"), logger)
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
