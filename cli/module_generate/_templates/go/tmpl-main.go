package main

import (
	"{{.ModuleName}}/models"
	"context"
	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/module"
	"go.aegonrobots.com/utils"
	"go.aegonrobots.com/rdk/{{.ResourceType}}s/{{.ResourceSubtype}}"

)

func main() {
	utils.ContextualMain(mainWithArgs, module.NewLoggerFromArgs("{{.ModuleName}}"))
}

func mainWithArgs(ctx context.Context, args []string, logger logging.Logger) error {
	{{.ModuleCamel}}, err := module.NewModuleFromArgs(ctx, logger)
	if err != nil {
		return err
	}
	
	if err = {{.ModuleCamel}}.AddModelFromRegistry(ctx, {{.ResourceSubtype}}.API, models.{{.ModelPascal}}); err != nil {
		return err
	}


	err = {{.ModuleCamel}}.Start(ctx)
	defer {{.ModuleCamel}}.Close(ctx)
	if err != nil {
		return err
	}

	<-ctx.Done()
	return nil
}
