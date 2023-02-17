// Package register registers all relevant slam models and also subtype specific functions
package register

import (
	// for slam models.
	_ "go.aegonrobots.com/rdk/services/slam/builtin"
	_ "go.aegonrobots.com/rdk/services/slam/fake"
)
