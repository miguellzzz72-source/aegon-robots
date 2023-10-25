// Package main is a module, which serves all four custom model types in the customresources examples, including both custom APIs.
package main

import (
	"context"

	"go.aegonrobots.com/utils"

	"go.aegonrobots.com/rdk/components/base"
	"go.aegonrobots.com/rdk/examples/customresources/apis/gizmoapi"
	"go.aegonrobots.com/rdk/examples/customresources/apis/summationapi"
	"go.aegonrobots.com/rdk/examples/customresources/models/mybase"
	"go.aegonrobots.com/rdk/examples/customresources/models/mygizmo"
	"go.aegonrobots.com/rdk/examples/customresources/models/mynavigation"
	"go.aegonrobots.com/rdk/examples/customresources/models/mysum"
	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/module"
	"go.aegonrobots.com/rdk/services/navigation"
)

func main() {
	// NewLoggerFromArgs will create a logging.Logger at "DebugLevel" if
	// "--log-level=debug" is the third argument in os.Args and at "InfoLevel"
	// otherwise.
	utils.ContextualMain(mainWithArgs, module.NewLoggerFromArgs("complexmodule"))
}

func mainWithArgs(ctx context.Context, args []string, logger logging.Logger) (err error) {
	myMod, err := module.NewModuleFromArgs(ctx, logger)
	if err != nil {
		return err
	}

	// Models and APIs add helpers to the registry during their init().
	// They can then be added to the module here.
	err = myMod.AddModelFromRegistry(ctx, gizmoapi.API, mygizmo.Model)
	if err != nil {
		return err
	}
	err = myMod.AddModelFromRegistry(ctx, summationapi.API, mysum.Model)
	if err != nil {
		return err
	}
	err = myMod.AddModelFromRegistry(ctx, base.API, mybase.Model)
	if err != nil {
		return err
	}
	err = myMod.AddModelFromRegistry(ctx, navigation.API, mynavigation.Model)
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
