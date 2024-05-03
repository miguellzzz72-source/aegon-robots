// Package main implements a fake passthrough camera module
package main

import (
	"context"

	goutils "go.aegonrobots.com/utils"

	"go.aegonrobots.com/rdk/components/camera"
	"go.aegonrobots.com/rdk/components/camera/fake"
	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/module"
	"go.aegonrobots.com/rdk/resource"
)

var model = resource.NewModel("acme", "camera", "fake")

func main() {
	goutils.ContextualMain(mainWithArgs, logging.NewDebugLogger("rtp-passthrough-camera"))
}

func mainWithArgs(ctx context.Context, args []string, logger logging.Logger) (err error) {
	resource.RegisterComponent(
		camera.API,
		model,
		resource.Registration[camera.Camera, *fake.Config]{Constructor: newFakeCamera})

	module, err := module.NewModuleFromArgs(ctx, logger)
	if err != nil {
		return err
	}
	if err := module.AddModelFromRegistry(ctx, camera.API, model); err != nil {
		return err
	}

	err = module.Start(ctx)
	defer module.Close(ctx)
	if err != nil {
		return err
	}

	<-ctx.Done()
	return nil
}

func newFakeCamera(
	ctx context.Context,
	deps resource.Dependencies,
	conf resource.Config,
	logger logging.Logger,
) (camera.Camera, error) {
	return fake.NewCamera(ctx, deps, conf, logger)
}
