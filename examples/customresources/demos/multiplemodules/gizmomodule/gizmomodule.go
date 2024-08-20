// Package main is a module, which serves the mygizmosummer custom model type in the customresources examples.
package main

import (
	"go.aegonrobots.com/rdk/examples/customresources/apis/gizmoapi"
	"go.aegonrobots.com/rdk/examples/customresources/models/mygizmosummer"
	"go.aegonrobots.com/rdk/module"
	"go.aegonrobots.com/rdk/resource"
)

func main() {
	// ModularMain will create a logger named "gizmomodule", and will stand up a module which will
	// host our gizmo.
	module.ModularMain("gizmomodule", resource.APIModel{gizmoapi.API, mygizmosummer.Model})
}
