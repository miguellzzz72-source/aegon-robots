package rimage

import (
	"go.aegonrobots.com/core/rlog"
	"go.aegonrobots.com/core/testutils"
)

var outDir string

func init() {
	var err error
	outDir, err = testutils.TempDir("", "rimage")
	if err != nil {
		panic(err)
	}
	rlog.Logger.Debugf("out dir: %q", outDir)
}
