package main

import (
	"{{ .ModuleLowercase }}"
	"go.aegonrobots.com/rdk/components/generic"
	"go.aegonrobots.com/rdk/module"
	"go.aegonrobots.com/rdk/resource"
)

func main() {
	module.ModularMain(resource.APIModel{API: generic.API, Model: {{ .ModuleLowercase }}.Model})
}
