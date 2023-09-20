//go:build !no_tflite && !no_cgo

// Package register registers all services
package register

import (
	// register services.
	_ "go.aegonrobots.com/rdk/services/mlmodel/register"
)
