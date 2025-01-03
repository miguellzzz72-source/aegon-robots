package main

import (
	"{{.ModuleName}}/models"
	"go.aegonrobots.com/rdk/module"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/{{.ResourceType}}s/{{.ResourceSubtype}}"
)

func main() {
	// ModularMain can take multiple APIModel arguments, if your module implements multiple models.
	module.ModularMain(resource.APIModel{ {{.ResourceSubtype}}.API, models.{{.ModelPascal}}})
}
