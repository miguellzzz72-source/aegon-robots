// Package main provides a server offering gRPC/REST/GUI APIs to control and monitor
// a robot.
package main

import (
	"go.aegonrobots.com/utils"

	// registers all components.
	_ "go.aegonrobots.com/rdk/components/arm/wrapper" // this is special
	_ "go.aegonrobots.com/rdk/components/register"
	"go.aegonrobots.com/rdk/logging"
	// registers all services.
	_ "go.aegonrobots.com/rdk/services/motion/builtin" // this is special
	_ "go.aegonrobots.com/rdk/services/register"
	"go.aegonrobots.com/rdk/web/server"
)

var logger = logging.NewDebugLogger("entrypoint")

func main() {
	utils.ContextualMain(server.RunServer, logger)
}
