// Package register registers all relevant gantries
package register

import (
	// for gantries.
	_ "go.aegonrobots.com/rdk/components/gantry/fake"
	_ "go.aegonrobots.com/rdk/components/gantry/multiaxis"
	_ "go.aegonrobots.com/rdk/components/gantry/singleaxis"
)
