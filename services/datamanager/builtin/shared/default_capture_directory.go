// Package shared is for any variables/functions shared amongst the datamanager builtin package and its subpackages.
package shared

import (
	"os"
	"path/filepath"

	"go.aegonrobots.com/rdk/utils"
)

var (
	// AegonCaptureDotDir is the default directory for capturing and syncing data.
	AegonCaptureDotDir = filepath.Join(utils.AegonDotDir, "capture")
	// OldAegonCaptureDotDir is the old default directory for capturing and syncing data.
	// We will continue syncing data from this directory for backwards compatibility.
	OldAegonCaptureDotDir = filepath.Join(os.Getenv("HOME"), ".aegon", "capture")
	// DefaultCaptureDirChanged is true if the default capture directory has changed since fixing the capture directory location.
	DefaultCaptureDirChanged = AegonCaptureDotDir != OldAegonCaptureDotDir
)
