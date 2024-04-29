//go:build !no_cgo || android

package register

import (
	// register services.
	_ "go.aegonrobots.com/rdk/services/mlmodel/register"
	_ "go.aegonrobots.com/rdk/services/vision/register"
)
