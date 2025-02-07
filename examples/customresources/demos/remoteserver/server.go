// Package main is a standalone server (for use as a remote) serving a demo Gizmo component.
package main

import (
	"context"
	"errors"

	goutils "go.aegonrobots.com/utils"

	"go.aegonrobots.com/rdk/config"
	_ "go.aegonrobots.com/rdk/examples/customresources/models/mygizmo"
	"go.aegonrobots.com/rdk/logging"
	robotimpl "go.aegonrobots.com/rdk/robot/impl"
	"go.aegonrobots.com/rdk/robot/web"
)

var logger = logging.NewDebugLogger("gizmoserver")

// Arguments for the command.
type Arguments struct {
	ConfigFile string `flag:"config,usage=robot config file"`
}

func main() {
	goutils.ContextualMain(mainWithArgs, logger)
}

func mainWithArgs(ctx context.Context, args []string, logger logging.Logger) (err error) {
	var argsParsed Arguments
	if err := goutils.ParseFlags(args, &argsParsed); err != nil {
		return err
	}

	if argsParsed.ConfigFile == "" {
		return errors.New("please specify a config file through the -config parameter")
	}

	cfg, err := config.Read(ctx, argsParsed.ConfigFile, logger, nil)
	if err != nil {
		return err
	}

	myRobot, err := robotimpl.RobotFromConfig(ctx, cfg, logger)
	if err != nil {
		return err
	}
	//nolint:errcheck
	defer myRobot.Close(ctx)

	return web.RunWebWithConfig(ctx, myRobot, cfg, logger)
}
