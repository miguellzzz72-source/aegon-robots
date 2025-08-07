package main

import (
	"context"
	"{{.ModuleLowercase}}"
	"go.aegonrobots.com/rdk/logging"
	"go.aegonrobots.com/rdk/resource"
	{{.ResourceSubtypeAlias}} "go.aegonrobots.com/rdk/{{.ResourceType}}s/{{.ResourceSubtype}}"
)

func main() {
	err := realMain()
	if err != nil {
		panic(err)
	}
}

func realMain() error {
	ctx := context.Background()
	logger := logging.NewLogger("cli")

	deps := resource.Dependencies{}
	// can load these from a remote machine if you need

	cfg := {{.ModuleLowercase}}.Config{}

	thing, err := {{.ModuleLowercase}}.New{{.ModelPascal}}(ctx, deps, {{.ResourceSubtypeAlias}}.Named("foo"), &cfg, logger)
	if err != nil {
		return err
	}
	defer thing.Close(ctx)

	return nil
}
