// Package register registers all relevant vision models and also API specific functions
package register

import (
	// for vision models.
	_ "go.aegonrobots.com/rdk/services/vision/colordetector"
	_ "go.aegonrobots.com/rdk/services/vision/detectionstosegments"
	_ "go.aegonrobots.com/rdk/services/vision/mlvision"
	_ "go.aegonrobots.com/rdk/services/vision/obstaclesdepth"
	_ "go.aegonrobots.com/rdk/services/vision/obstaclesdistance"
	_ "go.aegonrobots.com/rdk/services/vision/obstaclespointcloud"
)
