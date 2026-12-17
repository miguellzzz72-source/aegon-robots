// Package register registers all relevant vision models and also API specific functions
package register

import (
	// for vision models.
	_ "go.aegonrobots.com/rdk/services/vision"
	_ "go.aegonrobots.com/rdk/services/vision/colordetector"
	_ "go.aegonrobots.com/rdk/services/vision/fake"
	_ "go.aegonrobots.com/rdk/services/vision/mlvision"
)
