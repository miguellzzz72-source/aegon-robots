// Package register registers all relevant bases
package register

import (
	// register bases.
	_ "go.aegonrobots.com/rdk/component/base/agilex"
	_ "go.aegonrobots.com/rdk/component/base/boat"
	_ "go.aegonrobots.com/rdk/component/base/fake"
	_ "go.aegonrobots.com/rdk/component/base/wheeled"
)
