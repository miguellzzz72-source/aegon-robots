// Package main is a module which serves the colorfilter custom module.
package main

import (
	"context"

	"github.com/edaniels/golog"
	"go.aegonrobots.com/utils"

	"go.aegonrobots.com/rdk/components/camera"
	"go.aegonrobots.com/rdk/examples/filters/colorfilter"
	"go.aegonrobots.com/rdk/module"
)

func main() {
	utils.ContextualMain(mainWithArgs, module.NewLoggerFromArgs("colorfilter_module"))
}

func mainWithArgs(ctx context.Context, args []string, logger golog.Logger) (err error) {
	myMod, err := module.NewModuleFromArgs(ctx, logger)
	if err != nil {
		return err
	}

	err = myMod.AddModelFromRegistry(ctx, camera.API, colorfilter.Model)
	if err != nil {
		return err
	}

	err = myMod.Start(ctx)
	defer myMod.Close(ctx)
	if err != nil {
		return err
	}
	<-ctx.Done()
	return nil
}
