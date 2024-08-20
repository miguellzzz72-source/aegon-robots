// Package main is a module, which serves all four custom model types in the customresources examples, including both custom APIs.
package main

import (
	"go.aegonrobots.com/rdk/components/base"
	"go.aegonrobots.com/rdk/examples/customresources/apis/gizmoapi"
	"go.aegonrobots.com/rdk/examples/customresources/apis/summationapi"
	"go.aegonrobots.com/rdk/examples/customresources/models/mybase"
	"go.aegonrobots.com/rdk/examples/customresources/models/mygizmo"
	"go.aegonrobots.com/rdk/examples/customresources/models/mynavigation"
	"go.aegonrobots.com/rdk/examples/customresources/models/mysum"
	"go.aegonrobots.com/rdk/module"
	"go.aegonrobots.com/rdk/resource"
	"go.aegonrobots.com/rdk/services/navigation"
)

func main() {
	// We will use a logging.Logger named "complexmodule," and our module will support 4 different
	// resource models.
	module.ModularMain(
		"complexmodule",
		resource.APIModel{gizmoapi.API, mygizmo.Model},
		resource.APIModel{summationapi.API, mysum.Model},
		resource.APIModel{base.API, mybase.Model},
		resource.APIModel{navigation.API, mynavigation.Model},
	)
}
