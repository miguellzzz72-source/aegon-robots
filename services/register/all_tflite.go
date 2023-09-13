//go:build !no_tflite

// Package register registers all services
package register

import (
	// register services.
	_ "go.aegonrobots.com/rdk/services/mlmodel/register"
)
