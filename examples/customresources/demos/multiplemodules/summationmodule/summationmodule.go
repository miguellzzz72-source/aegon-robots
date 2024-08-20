// Package main is a module, which serves the mysum custom model type in the customresources examples.
package main

import (
	"go.aegonrobots.com/rdk/examples/customresources/apis/summationapi"
	"go.aegonrobots.com/rdk/examples/customresources/models/mysum"
	"go.aegonrobots.com/rdk/module"
	"go.aegonrobots.com/rdk/resource"
)

func main() {
	// ModularMain will create a logger named "summationmodule" and will then host a module with
	// our mysum model in it.
	module.ModularMain("summationmodule", resource.APIModel{summationapi.API, mysum.Model})
}
