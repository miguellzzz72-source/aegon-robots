// Package register registers all relevant arms
package register

import (

	// register arms.
	_ "go.aegonrobots.com/rdk/component/arm/eva"
	_ "go.aegonrobots.com/rdk/component/arm/fake"
	_ "go.aegonrobots.com/rdk/component/arm/universalrobots"
	_ "go.aegonrobots.com/rdk/component/arm/varm"
	_ "go.aegonrobots.com/rdk/component/arm/vx300s"
	_ "go.aegonrobots.com/rdk/component/arm/wrapper"
	_ "go.aegonrobots.com/rdk/component/arm/wx250s"
	_ "go.aegonrobots.com/rdk/component/arm/xarm"
	_ "go.aegonrobots.com/rdk/component/arm/yahboom"
)
