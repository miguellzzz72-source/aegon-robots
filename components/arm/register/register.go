// Package register registers all relevant arms
package register

import (
	// register arms.
	_ "go.aegonrobots.com/rdk/components/arm/eva"
	_ "go.aegonrobots.com/rdk/components/arm/fake"
	_ "go.aegonrobots.com/rdk/components/arm/trossen"
	_ "go.aegonrobots.com/rdk/components/arm/universalrobots"
	_ "go.aegonrobots.com/rdk/components/arm/varm"
	_ "go.aegonrobots.com/rdk/components/arm/wrapper"
	_ "go.aegonrobots.com/rdk/components/arm/xarm"
	_ "go.aegonrobots.com/rdk/components/arm/yahboom"
)
