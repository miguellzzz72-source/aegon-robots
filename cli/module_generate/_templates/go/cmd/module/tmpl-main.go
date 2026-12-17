package main

import (
	"go.aegonrobots.com/rdk/module"
	"go.aegonrobots.com/rdk/resource"
	{{.ResourceSubtypeAlias}} "go.aegonrobots.com/rdk/{{.ResourceType}}s/{{.ResourceSubtype}}"

	"{{.ModuleLowercase}}"
)

func main() {
	// ModularMain can take multiple APIModel arguments, if your module implements multiple models.
	module.ModularMain(resource.APIModel{API: {{.ResourceSubtypeAlias}}.API, Model: {{.ModuleLowercase}}.{{.ModelPascal}}})
}
